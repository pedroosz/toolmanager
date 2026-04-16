# Scaling to 200+ Tools

The tool search approach scales naturally — deferred tools don't consume context. At 200+ tools:

- **BM25 search still works** — it's designed for large catalogs
- **Non-deferred set stays small** — 3-5 tools regardless of catalog size
- **Domain grouping in descriptions helps search precision** — prefixing descriptions with domain context (e.g., "[Contacts] Search for contacts by name, tag, or custom field") improves BM25 ranking
- **Token budget enforcement becomes more important** — as more tools get discovered across turns, the management layer needs to track cumulative token cost and trim if needed
