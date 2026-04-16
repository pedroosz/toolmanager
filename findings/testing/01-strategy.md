# Testing Strategy

Mock the Anthropic API via a Go interface:

```go
type Client interface {
    CreateMessage(ctx context.Context, req MessageRequest) (*MessageResponse, error)
    CountTokens(ctx context.Context, req MessageRequest) (*TokenCount, error)
}
```

## What Tests Validate

### Registry (`internal/registry/`)

- All 65 tools are registered and queryable
- Domain grouping is correct (e.g., 12 contact tools, 10 deal tools)
- Every tool has a description and at least one example
- Duplicate registration is rejected
→ Covered by scenarios: all (registry is the foundation)

### Selector (`internal/selector/`)

- No page context → only essential tools (`get_page_context`, `navigate_to`) are non-deferred
- Page-specific context → correct domain tools promoted (contacts page, deals page, properties page)
- Singular/plural page variants work identically (`deal` = `deals`)
- Total tool count is preserved regardless of page
→ Covered by scenarios: narrow (no page), page-aware (contacts page)

### Assembler (`internal/assembler/`)

- Tool search tool is always first and never deferred
- Non-deferred tools don't have `defer_loading` flag; deferred tools do
- BM25 and regex variants are selectable
- Token budget trimming demotes non-essential tools when over budget
- Essential tools are never trimmed, even under extreme budget pressure
- Exact token counting via `CountTokens` API works and falls back to heuristic on error
→ Covered by scenarios: token budget trimming, variant selection

### Manager (`toolmanager.go`)

- Narrow query: few tools non-deferred, model discovers via search
- Cross-domain: tools from multiple domains discovered in one turn
- Ambiguous: broad search discovers tools from many domains
- Multi-turn: conversation history carries tool references forward
- Page-aware: page context promotes domain tools to non-deferred
- Stats: `ToolStats` is populated with correct counts, budget, and variant
- Config: model ID, max tokens, and system prompt are passed through correctly
- Exact vs. heuristic token counting is toggled by config
→ Covered by scenarios: all four from the challenge spec, plus page-aware and config tests
