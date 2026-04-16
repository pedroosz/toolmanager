# Chosen Approach: Anthropic's Tool Search Tool

Anthropic provides a native solution for this exact problem — the **Tool Search Tool** (`tool_search_tool_bm25` / `tool_search_tool_regex`).

**Source:** https://platform.claude.com/docs/en/agents-and-tools/tool-use/tool-search-tool

## How It Works

```mermaid
sequenceDiagram
    participant App as CRM App
    participant API as Anthropic API
    participant Claude as Claude Sonnet 4.6

    App->>API: CreateMessage (tools with defer_loading: true)
    API->>Claude: Non-deferred tools + tool search tool
    Claude->>API: tool_search_tool_bm25 (query: "contacts count")
    API-->>Claude: tool_reference blocks (contacts_count)
    Note over Claude: Full schema expanded inline
    Claude->>API: contacts_count({})
    API-->>App: tool_use response
    Note over App: Next turn: tool_references auto-expand in history
```

1. Register all tools in the API call, marking most with `defer_loading: true`
2. Include a tool search tool (non-deferred) so Claude can search the catalog
3. Claude searches tool names, descriptions, and argument metadata when it needs tools
4. API returns `tool_reference` blocks that expand into full definitions inline
5. Deferred tools never touch the system-prompt prefix — **prompt caching is preserved**
6. Discovered tools auto-expand in conversation history — **multi-turn works without re-searching**

## Why This Beats Intent Decomposition

- **Single API call** — Claude searches and uses tools in the same turn, no two-pass overhead
- **No custom decomposition layer** — no intent classification code to maintain
- **Multi-turn is free** — `tool_reference` blocks are auto-expanded in history, so discovered tools persist across turns
- **Prompt caching stays intact** — deferred tools don't pollute the system-prompt prefix
