# Dynamic Page Mapping

## Current Approach

Static lookup: `page="deal"` → `[DomainDeals]`. Simple, but misses context. A deal detail page might show associated contacts, linked properties, and pending tasks — all visible on screen. The static map doesn't know that.

## Proposed Approach

The CRM frontend already knows what's on screen when the user sends a message. Instead of sending just a page identifier, it sends the entities visible on the current page:

```json
{
  "page": "deal",
  "page_entities": [
    {"type": "deal", "id": "123"},
    {"type": "contact", "id": "456"},
    {"type": "contact", "id": "789"},
    {"type": "property", "id": "321"}
  ]
}
```

The selector infers domains from entity types: deal + contact + property → promote `DomainDeals`, `DomainContacts`, `DomainProperties` to non-deferred. No static mapping needed — the page content drives it.

The mapping from entity type to domain is trivial and stable:

```go
var entityToDomain = map[string]registry.Domain{
    "contact":  registry.DomainContacts,
    "deal":     registry.DomainDeals,
    "property": registry.DomainProperties,
    "task":     registry.DomainTasks,
    "list":     registry.DomainLists,
    "email":    registry.DomainEmails,
    "activity": registry.DomainActivities,
}
```

## Why Not Call `get_page_context` Instead?

Chicken-and-egg problem. `get_page_context` is a tool the **model** calls, not something we call directly. To use it for dynamic selection, we'd need two round trips before the model starts on the user's actual question:

1. Send a first request where the model calls `get_page_context`
2. Intercept the tool result
3. Re-assemble the tools array based on the response
4. Send a second request with the adjusted tools

The latency cost isn't worth it when the CRM frontend already has this information.

## Backwards Compatibility

The static page mapping becomes a **fallback** for when the CRM doesn't send entities, not the primary mechanism. If `PageEntities` is empty, fall back to the static `page → domains` lookup. This lets the system work with both old and new CRM frontends.
