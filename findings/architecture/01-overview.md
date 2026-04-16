# Architecture Overview

The management layer sits between the CRM and the Anthropic API.

```mermaid
flowchart TD
    subgraph Management Layer
        R[Registry - 65 tools, 11 domains] --> S[Selector - Deferred vs. non-deferred split]
        S --> A[Assembler - Token budgeting + tools array]
    end

    CRM[CRM Application - User prompt + page context] --> S
    R -.->|Tool metadata and descriptions| A
    A --> C[Anthropic Client]
    C --> API[Claude Sonnet 4.6 with Tool Search]
    API -.->|tool_reference blocks auto-expanded| C
```

## 1. Tool Registry

Stores all 65 tools with rich metadata: name, description, domain, JSON Schema parameters, example prompts, related tools. This is the source of truth that produces the `tools` array for API calls.

**Key insight:** The quality of tool descriptions IS the selection mechanism. BM25/regex search matches against names, descriptions, and argument metadata. Well-written descriptions = accurate tool discovery.

## 2. Tool Selection (Deferred vs. Non-Deferred Split)

- **Non-deferred (always loaded):** 3-5 high-frequency tools (e.g., `search_contacts`, `get_page_context`, `navigate_to`)
- **Deferred (loaded on-demand):** Everything else, discovered via tool search

The split can be static or dynamic based on conversation context (e.g., if the user is on a deals page, promote deal tools to non-deferred).

## 3. Context Assembly

Builds the `tools` array for each API call:

- Sets `defer_loading: true` on deferred tools
- Includes the tool search tool as non-deferred
- Orders non-deferred tools by relevance
- Handles `tool_reference` expansion across multi-turn conversations

## 4. Token Awareness

- Estimate token cost of non-deferred tool schemas
- Enforce a budget (e.g., 30% of context window for tools)
- If non-deferred set exceeds budget, demote lower-priority tools to deferred
- Log token usage per request for observability
