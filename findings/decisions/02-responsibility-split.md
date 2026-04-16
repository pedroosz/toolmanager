# Responsibility Split: Us vs. API

| Concern | Who handles it |
|---|---|
| Searching the tool catalog | Anthropic API (tool search tool) |
| Expanding tool references | Anthropic API (auto-expansion) |
| Tool metadata & descriptions | **Us** (registry) |
| Deferred vs. non-deferred split | **Us** (selection logic) |
| Token budgeting & trimming | **Us** (context assembly) |
| Token counting | **Both** (local heuristic or API `count_tokens` endpoint) |
| Multi-turn tool persistence | Anthropic API (auto-expansion in history) |
| Logging & observability | **Us** (token tracking) |
| API transport | **Mocked** (interface + mock implementation) |

The management layer does NOT replace the tool search mechanism — it **feeds and governs** it. We control what goes into the catalog and how it's described. The API handles the runtime discovery and expansion.
