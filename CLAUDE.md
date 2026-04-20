# Tool Management System for CRM AI Agent

> **Branch: `intent-decomposition`** — this branch implements the two-pass classifier-then-execute flow. The main branch uses Anthropic's native Tool Search Tool. Design decisions below describe **this branch's** architecture.

## Build & Test

```bash
go test ./...           # run all tests
go test ./... -v        # verbose output
go test ./... -count=1  # skip cache
```

No external dependencies — stdlib only.

## Architecture

| Package | Role |
|---|---|
| `toolmanager.go` | Public API (Manager struct), two-pass orchestration |
| `internal/registry/` | Tool catalog (65 tools, 11 domains) |
| `internal/classifier/` | Pass 1: Haiku call with forced `tool_choice` on `classify_intent` |
| `internal/selector/` | `SelectWithIntent`: unions essentials + page tools + classified domains; widens on ambiguous |
| `internal/assembler/` | `AssembleNarrow`: emits only selected tools, no search tool, no defer flags, token budgeting |
| `internal/anthropic/` | Client interface, API types (incl. `ToolChoice`), mock with classifier queue |

```mermaid
flowchart LR
    A[User prompt + page] --> CLF[Classifier Pass 1]
    CLF -->|domains + confidence| SEL[Selector.SelectWithIntent]
    SEL --> ASM[Assembler.AssembleNarrow]
    ASM --> EXE[Execution Pass 2]
    EXE --> API[Anthropic API]
```

## Key Design Decisions

- **Two-pass intent decomposition**: pass 1 (Haiku, cheap) classifies the prompt into CRM domains via a forced `tool_choice` on `classify_intent`; pass 2 (Sonnet) runs with only those domains' tools
- **Structured output via forced tool use**: classifier returns typed `{domains, confidence, ambiguous, reasoning}` instead of text-parsing
- **Correctness-over-efficiency fallback**: low confidence (< `MinConfidence`) or `ambiguous=true` widens the selection to all 65 tools rather than risk missing the right one
- **Page context unions with intent**: CRM page tools are always added on top of classified domains
- **Multi-turn state is explicit**: caller persists `Response.Intent.Domains` and passes back as `Request.PriorDomains`; manager unions
- **Essential tools** (`get_page_context`, `navigate_to`) are always included and never trimmed
- **No on-demand discovery**: tools not classified in are dropped entirely — there is no server-side tool-search to recover them. That's the core trade-off vs. the main branch.
- Token budget defaults to 30% of context window; excess tools are trimmed (essentials preserved)
- Token counting supports heuristic and exact (`count_tokens` API) modes via `UseExactTokenCount` config

## Workflow Skills

Custom Claude Code skills used to build this project, located in `.claude/skills/`:

- `/explore` — Research phase (brainstorm, web search, fetch docs)
- `/evaluate` — Assessment phase (compare approaches, make decisions)
- `/document` — Documentation phase (organize findings, verify consistency)
- `/build` — Build phase (fetch library docs, architect, implement)
- `/pipeline` — Orchestrator (runs all phases with user checkpoints)

See `.claude/skills/pipeline/README.md` for full usage documentation.

## MCP Servers Used

| Server | Purpose |
|---|---|
| **Context7** (`context7`) | Fetched up-to-date library documentation (Go module layout, Mermaid syntax) during build phase |
| **context-mode** (`context-mode`) | Fetched and indexed web pages (Anthropic tool search docs, token counting docs) during explore phase. Kept raw content out of context window via sandbox indexing and search. |

## Conventions

- Go module layout per https://go.dev/doc/modules/layout
- Root package is the public API; all implementation in `internal/`
- Tests live alongside their packages (`_test.go`)
- Anthropic API is mocked via interface — no real API calls in tests
