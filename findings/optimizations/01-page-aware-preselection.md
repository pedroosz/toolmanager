# Page-Aware Tool Pre-Selection

## The Idea

The CRM knows which page the user is on. Use that signal to dynamically promote domain-relevant tools to non-deferred. User is on the Deals page → `get_deals`, `create_deal`, `update_deal` are always loaded. User is on Contacts → `search_contacts`, `create_contact`, `add_contact_tag` are always loaded.

## Why It Works

Most user prompts are contextual to the page they're looking at. If someone is staring at a deal and says "add a note here," they mean a deal note — not a contact note, not a task. Pre-loading page-relevant tools means:

- Claude doesn't need to search at all for the most common case (page-relevant action)
- Lower latency for the happy path — one fewer search round-trip
- Better accuracy — the non-deferred tools act as a strong hint to the model about what's in scope
- Prompt caching benefits — non-deferred tools live in the prefix, cached across requests on the same page

The `get_page_context` tool already provides this signal at the content level ("here's what the user is looking at"). Page-aware pre-selection is the **tool-level equivalent** — telling the model what it can _do_ in addition to what it can _see_.

## Cross-Page Requests

"I'm on this deal, email the contact about it." User is on Deals but needs Email tools. Tool search catches what page-based preselection misses. Pre-selection is not a replacement for tool search — it's an optimization layer on top. It covers the 70-80% case where intent matches the page. Tool search handles the rest.

## Implementation

The mapping is a small lookup table — ~10 CRM pages to ~10 domains. Changes rarely (only when new pages or tools are added).

```mermaid
flowchart TD
    A[Page context signal from CRM] --> B[Page-aware tool split]
    B -->|Promotes page-relevant tools to non-deferred| C[Non-deferred]
    B --> D[Deferred]
    C --- E[Page tools + meta tools + tool search]
    D --- F[Everything else, discovered via tool search when needed]
```

## Token Cost

Pre-loading 5-8 page-relevant tools as non-deferred adds ~3-5k tokens to the prefix. Well under the 30% context budget. And since they're in the cached prefix, the cost is amortized across repeated requests on the same page.
