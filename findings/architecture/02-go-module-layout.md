# Go Module Layout

Following the official [Go module layout convention](https://go.dev/doc/modules/layout), specifically the **"package with supporting packages"** pattern.

## Why This Pattern

This is a library, not a CLI tool. The root package (`package toolmanager`) is the public API. All implementation details live in `internal/` — preventing external consumers from depending on internals we may refactor.

## Structure

```
toolmanager/
├── go.mod
├── toolmanager.go              # package toolmanager — public API (Manager struct, HandleRequest)
├── toolmanager_test.go
│
├── internal/
│   ├── registry/               # Tool catalog storage and querying
│   │   ├── registry.go
│   │   ├── registry_test.go
│   │   ├── tool.go             # Tool type definition
│   │   └── definitions.go     # All 65 tool definitions
│   │
│   ├── selector/               # Deferred vs. non-deferred split logic
│   │   ├── selector.go
│   │   ├── selector_test.go
│   │   └── page.go             # Page-aware pre-selection
│   │
│   ├── assembler/              # Builds API payload, token budgeting
│   │   ├── assembler.go
│   │   ├── assembler_test.go
│   │   └── token.go            # Token estimation and budget enforcement
│   │
│   └── anthropic/              # API client interface + types
│       ├── client.go           # AnthropicClient interface
│       ├── types.go            # Request/response types
│       └── mock.go             # Mock for tests
│
├── findings/                   # Research docs
├── CLAUDE.md
└── README.md
```

## Package Responsibilities

| Package | Role |
|---|---|
| `toolmanager` (root) | Public API. `Manager` struct ties everything together. Entry point for consumers. |
| `internal/registry` | Pure data. Stores tools, queries by domain/name. No API awareness. |
| `internal/selector` | Strategic decisions. Which tools are deferred vs. non-deferred. Page-aware logic. |
| `internal/assembler` | Serialization. Builds the `tools` array with `defer_loading` flags. Token budgeting. |
| `internal/anthropic` | Thin API layer. Interface + types + mock. No business logic. |

## Key Decisions

- **Root package is the public API** — follows Go convention, not buried in a subdirectory
- **`internal/` for all implementation** — free to refactor without breaking external consumers
- **No `cmd/`** — this is a library. A demo binary can be added later at `cmd/demo/main.go` if needed
- **Tool definitions in one file** (`definitions.go`) — 65 tools is manageable in a single file, easier to scan than per-domain files
