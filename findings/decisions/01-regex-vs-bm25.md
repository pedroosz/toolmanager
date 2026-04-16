# Search Variant: Regex vs. BM25

The tool search tool comes in two variants. The choice affects how Claude queries the catalog.

## Regex (`tool_search_tool_regex`)

Claude generates a pattern like `contact|email|send`. Precise when tool names are well-structured. Our CRM tools follow a `verb_noun` convention (`search_contacts`, `send_email`, `get_deals`), so Claude can infer patterns reliably.

## BM25 (`tool_search_tool_bm25`)

Natural language ranking over tool names, descriptions, and argument metadata. Better when tool names alone aren't enough to disambiguate. For example, "reach out to the owner" doesn't contain the word "email," but BM25 can match it against a description like "Send an email to a contact."

## Decision

Default to **BM25**.

**Why BM25:** User prompts are natural language, and matching against rich descriptions is more aligned than relying on Claude to synthesize regex patterns from ambiguous intent. BM25 searches across tool names, descriptions, and argument metadata — so well-written descriptions directly improve tool discovery accuracy.

**Why not Regex:** Regex requires Claude to translate a natural language prompt into a pattern. For straightforward requests ("find contacts") this works, but for indirect phrasing ("reach out to the owner") the model would need to infer that "reach out" maps to `email|send` — an extra reasoning step that BM25 handles implicitly through description matching.

**Mitigation:** The management layer makes the variant **configurable** via `assembler.SearchVariant`. The tool registry produces the same `tools` array regardless, and the only difference is which `tool_search_tool_*` type is included. This allows switching or A/B testing without changing any other code.
