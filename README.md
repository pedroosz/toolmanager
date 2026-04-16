# Tool Management System for a CRM AI Agent

A Go library that manages how tools are registered, selected, and presented to Claude. Instead of loading all ~65 CRM tools into every request, this system gives the model only what it needs, when it needs it.

## Approach

### Why Not Build Custom Tool Selection?

The first approach I considered was **intent decomposition**: parse the user's prompt into sub-actions, map each to a CRM domain, then load only tools from matched domains. This works but has real downsides — it requires two API calls per request (one to classify intent, one to execute), needs custom multi-turn state management, and creates a decomposition layer that must be maintained as tools evolve.

Instead, I discovered that Anthropic's API already solves this problem natively with the **[Tool Search Tool](https://platform.claude.com/docs/en/agents-and-tools/tool-use/tool-search-tool)**.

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
    A[User Prompt + Page Context] --> B[Selector]
    B -->|Decides non-deferred vs. deferred based on page context| C[Assembler]
    C -->|Builds tools array, enforces token budget, adds search tool| D[Client]
    D -->|Sends to Anthropic API| E[Claude Sonnet 4.6]
```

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
