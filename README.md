# Tool Management System for a CRM AI Agent

> **Branch: `intent-decomposition`** — comparison artifact. The main branch uses Anthropic's native Tool Search Tool; this branch implements the two-pass **intent decomposition** approach that was considered and rejected there. Built on request to make the trade-offs concrete. See [`findings/approaches/01-intent-decomposition.md`](findings/approaches/01-intent-decomposition.md) and [the addendum below](#intent-decomposition-branch-notes).

A Go library that manages how tools are registered, selected, and presented to Claude. Instead of loading all ~65 CRM tools into every request, this system gives the model only what it needs, when it needs it.

## Approach (this branch)

This branch replaces the tool-search mechanism with an explicit two-pass flow:

1. **Pass 1 — Classify.** A cheap Haiku call with a forced `tool_choice` on a `classify_intent` tool. The tool schema enumerates every CRM domain and returns `{domains, confidence, ambiguous, reasoning}` as structured JSON.
2. **Narrow.** The selector unions essentials + page-domain tools + classified domains. On low confidence or `ambiguous=true`, it widens back to the full 65 — correctness over efficiency on vague prompts.
3. **Pass 2 — Execute.** The main Sonnet call is made with only the narrowed tool schemas. No `tool_search` server tool, no `defer_loading` flags.

### Why the main branch rejected this

The main branch uses Anthropic's native **[Tool Search Tool](https://platform.claude.com/docs/en/agents-and-tools/tool-use/tool-search-tool)** (BM25). That gives most of the same benefit in a single API call, with no custom classifier to maintain, and it keeps prompt caching intact because deferred tools never touch the system-prompt prefix. Intent decomposition adds a round-trip per request, a decomposition layer to maintain, and custom multi-turn state.

### How It Works

1. **All 65 tools are registered** in every API call, but most are marked with `defer_loading: true`
2. **A tool search tool** (BM25 variant) is included as a non-deferred tool
3. **Claude searches the tool catalog itself** when it needs tools — matching against names, descriptions, and parameter metadata
4. The API returns `tool_reference` blocks that expand into full definitions inline
5. **Prompt caching is preserved** because deferred tools never touch the system-prompt prefix
6. **Multi-turn is automatic** — discovered tools auto-expand in conversation history

### Page-Aware Pre-Selection

On top of tool search, the system uses CRM page context to dynamically promote relevant tools to non-deferred. If the user is on the Contacts page, contact tools are always loaded — no search needed for the 70-80% case where intent matches the page. Tool search handles cross-domain requests.

### Token Budgeting

Non-deferred tools are subject to a token budget (default: 30% of context window). If page-promoted tools exceed the budget, the system demotes the lowest-priority tools back to deferred. Essential tools (`get_page_context`, `navigate_to`) are never trimmed.

Token counting supports two modes: a fast local **heuristic** (JSON size / 4) for the common case, and **exact counting** via Anthropic's `/v1/messages/count_tokens` endpoint when precision matters. The exact mode accepts the same payload as `CreateMessage` — including tools — and returns precise token counts.

## Architecture

```mermaid
flowchart TD
    A[User Prompt + Page] --> CLS[Classifier<br/>Haiku + forced tool_choice]
    CLS -->|domains, confidence, ambiguous| SEL[Selector.SelectWithIntent]
    P[Prior turn domains] --> SEL
    A --> SEL
    SEL -->|narrowed tool set| ASM[Assembler.AssembleNarrow<br/>token budget, no search tool]
    ASM --> EXE[Execution call<br/>Sonnet with narrowed tools]
```

## Intent decomposition branch notes

- New package: `internal/classifier/` owns the first-pass call. Catalog of domain→tools is built once at construction and injected as the system prompt; the classifier tool schema's `domains` enum is built from the live registry.
- `selector.SelectWithIntent(page, intent)` unions essentials + page tools + intent domains, and widens to all 65 on ambiguous intent.
- `assembler.AssembleNarrow` emits only the selected tools — tools that weren't classified in are **dropped**, not deferred. There is no discovery fallback on this branch.
- `MessageRequest` gained a `ToolChoice` field. `MockClient` routes classifier calls (forced tool_choice on `classify_intent`) to a separate `ClassifyResponses` queue so tests can script both passes independently.
- Multi-turn is done via `Request.PriorDomains` — the caller persists `Response.Intent.Domains` between turns and passes it back in. The manager unions.

### What this branch gives up vs. main

- **Two round-trips per user turn** (one Haiku-cheap, one Sonnet).
- **No on-demand discovery.** If the classifier misses a domain, that domain's tools are not in the second call — there is no server-side search to pull them in.
- **Prompt caching gets harder.** The classifier catalog is stable and cacheable, but the execution call's tool set varies per request.
- **Custom state management across turns** — the caller must thread `PriorDomains`.

| Package | Responsibility |
|---|---|
| `toolmanager` (root) | Public API — `Manager.HandleRequest()` ties everything together |
| `internal/registry` | Tool catalog with 65 tools across 11 domains |
| `internal/selector` | Deferred/non-deferred split with page-aware promotion |
| `internal/assembler` | API payload assembly, token estimation, budget enforcement |
| `internal/anthropic` | Client interface, request/response types, mock |

## Running Tests

```bash
go test ./...
```

35 tests across all packages covering:
- Registry: tool count, domain grouping, lookup, description/example completeness
- Selector: page-aware promotion, singular/plural page variants, always-loaded essentials
- Assembler: BM25/regex variants, defer flags, token budget trimming, essential tool protection, exact token counting via API
- Manager: narrow queries, cross-domain, ambiguous, multi-turn, page-aware, stats, config, exact vs. heuristic token counting

## Scaling to 200+ Tools

The tool search approach scales naturally:
- **Deferred tools don't consume context** — only their names and descriptions are in the search index
- **Non-deferred set stays small** (3-8 tools) regardless of catalog size
- **BM25 search is designed for large catalogs** — relevance ranking works better with more tools, not worse
- **Domain grouping in descriptions** helps search precision (descriptions start with domain-relevant language)
- **Token budget enforcement** becomes more important — the system already handles it

## How I Used Claude Code

The entire project was built using Claude Code as a collaborative design and implementation tool, following a structured pipeline that I formalized into reusable Claude Code skills:

### Workflow Pipeline

```
/explore → /evaluate → /document → /build
```

| Phase | Skill | What it does |
|---|---|---|
| **Explore** | `/explore` | Research the problem, brainstorm approaches, search the web and docs, surface trade-offs |
| **Evaluate** | `/evaluate` | Assess approaches, stress-test against scenarios, make and document decisions |
| **Document** | `/document` | Organize findings, verify consistency, cross-reference against code |
| **Build** | `/build` | Fetch library docs via Context7, architect, split into phases, implement with tests |

Each phase produces artifacts in `findings/` and checkpoints with the user before proceeding. The skills are included in `.claude/skills/` — see [`.claude/skills/pipeline/README.md`](.claude/skills/pipeline/README.md) for full usage documentation.

### How the pipeline played out

1. **Explore** — Started by discussing the intent-decomposition approach, then searched Anthropic's docs and discovered the native Tool Search Tool
2. **Evaluate** — Compared intent decomposition vs. tool search on latency, maintenance, and multi-turn handling. Chose tool search. Made sub-decisions on BM25 vs. regex and page-aware pre-selection
3. **Document** — Organized all findings into categorized directories with an index. Ran consistency checks after implementation to fix stale numbers and outdated interface signatures
4. **Build** — Split into 5 phases with dependencies, tracked via Claude Code's task system. Tests written alongside code. Fetched Go module layout docs and Anthropic API docs during implementation

The `findings/` directory contains the full decision trail: problem statement, approaches considered, design decisions, and architecture documentation.

## What I'd Improve With More Time

- **BM25 local testing** — Implement a local BM25 index to unit test that tool descriptions actually match expected user prompts, rather than relying on the API's search
- **Dynamic page mapping** — Instead of a static page→domain lookup, infer domains from `get_page_context` response content
- **Conversation-aware selection** — Track which tools were discovered in recent turns and bias non-deferred selection toward tools likely needed next
- **Token estimation accuracy** — The exact token counting via `count_tokens` API is implemented but could be optimized to batch trim iterations instead of calling per-iteration
- **Observability** — Structured metrics (tool search hit rate, budget utilization, trimming frequency) for production monitoring
- **Tool description A/B testing** — Framework to test different description phrasings and measure search accuracy
