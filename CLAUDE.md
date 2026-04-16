# Tool Management System for CRM AI Agent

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
| `toolmanager.go` | Public API (Manager struct) |
| `internal/registry/` | Tool catalog (65 tools, 11 domains) |
| `internal/selector/` | Deferred vs. non-deferred split, page-aware promotion |
| `internal/assembler/` | Builds API payload, token budgeting, trimming |
| `internal/anthropic/` | Client interface, API types, mock |

```mermaid
flowchart LR
    A[User prompt + page context] --> B[Selector]
    B -->|Picks non-deferred tools| C[Assembler]
    C -->|Builds tools array with defer_loading flags + token budget enforcement| D[Client]
    D --> E[Anthropic API]
```

## Key Design Decisions

- Uses Anthropic's native **Tool Search Tool** (BM25) for on-demand tool discovery instead of custom intent decomposition
- **Page-aware pre-selection**: CRM page context promotes domain tools to non-deferred (e.g., contacts page → contact tools always loaded)
- **Essential tools** (`get_page_context`, `navigate_to`) are never deferred or trimmed
- Tool descriptions are written for BM25 search — they contain words users would naturally say
- Token budget defaults to 30% of context window; excess tools are demoted to deferred
- Token counting supports heuristic (fast, local) and exact (`count_tokens` API) modes via `UseExactTokenCount` config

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
