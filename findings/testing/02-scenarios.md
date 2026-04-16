# Example Scenarios

| Scenario | Page | Non-deferred tools | Expected discovery |
|---|---|---|---|
| "How many contacts do I have?" | (none) | `get_page_context`, `navigate_to` | `contacts_count` via search |
| "Find properties in Miami, add to list, create review task" | (none) | `get_page_context`, `navigate_to` | `search_properties`, `create_list`, `add_properties_to_list`, `create_task` |
| "Show me everything about 123 Main Street" | (none) | `get_page_context`, `navigate_to` | `get_property`, `get_contact`, `get_deals`, `get_activities` |
| "Find contacts tagged investor" | contacts | Contact + Contact List tools (21 total) | Direct use, no search needed |
| Multi-turn: "Find contacts" → "Email them" | (none) | `get_page_context`, `navigate_to` | Turn 1: `search_contacts`. Turn 2: `send_email`, `get_email_templates` (auto-expanded from history) |

## Narrow (few tools)

> "How many contacts do I have?"

Only `contacts_count` is needed. The model should not see deal tools, email tools, property tools, etc. The tool search finds `contacts_count` from the deferred set and loads only that.

## Cross-domain (multiple domains)

> "Find all properties in Miami, add them to a new list, and create a task to review them"

Needs tools from Properties, Lists, and Tasks. Claude may issue multiple searches or one broad search. Either way, only relevant tools are loaded.

## Ambiguous

> "Show me everything about 123 Main Street"

Could need Properties, Contacts, Deals, Activities. Claude searches broadly and loads what it determines is relevant. The non-deferred `get_page_context` may provide initial context to guide further searches.

## Multi-turn (tool set changes)

> Turn 1: "Find contacts in Miami"
> Turn 2: "Now email all of them about the new listing"

Turn 1 discovers Contact tools. Turn 2 discovers Email tools. Previously discovered tools auto-expand in conversation history, so Contact tools remain available without re-searching.
