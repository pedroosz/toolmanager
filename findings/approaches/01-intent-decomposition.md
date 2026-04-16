# Approach Considered: Intent Decomposition

An **intent-decomposition → domain mapping** pipeline:

1. **Decompose** the user prompt into discrete sub-actions (e.g., "List all properties and contact the owner" → `search_properties`, `get_contact`, `send_email`)
2. **Map** each sub-action to a tool domain (Properties, Contacts, Emails, etc.)
3. **Load** only tools from matched domains into the context

This could be implemented as a two-pass approach: a cheap first call to Claude with just tool names and one-line descriptions (~2k tokens) to classify intent and pick domains, then a second call with full schemas for the selected tools.

## Mechanism

Two-pass architecture: the first API call sends only tool names and one-line descriptions (~2k tokens total) and asks Claude to classify the user's intent into domains and sub-actions. The second call sends full JSON Schemas only for the tools in the selected domains, along with the actual user prompt.

## Complexity

Moderate. Requires building and maintaining:
- An intent classification prompt
- A domain mapping layer (sub-action → domain → tools)
- Multi-turn state tracking (which tools were loaded in previous turns)
- A fallback strategy for when classification is wrong

This is custom infrastructure — none of it is provided by the Anthropic API.

## Strengths

- Natural fit for multi-step requests — "find properties in Miami and create a task to review them" cleanly splits into Properties + Tasks
- Token efficient — loads ~10-15 tools instead of 60
- Leverages the model's classification ability

## Weaknesses

- **Two API calls per request** — adds latency and cost
- **Multi-turn requires state management** — you need custom logic to track which tools were loaded in previous turns, decide whether to keep or replace them, and avoid context bloat from accumulation
- **Maintenance burden** — a custom decomposition layer needs ongoing tuning as tools are added or descriptions change

## Verdict

This approach is viable for a small tool set, but it reinvents machinery that the Anthropic API now provides natively via the Tool Search Tool.
