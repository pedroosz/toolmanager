# Token Counting: Heuristic vs. Exact API

## The Problem

Token budgeting requires knowing how many tokens the non-deferred tools will consume. Our initial approach used a local heuristic: serialize the tool to JSON and divide by 4 (approximate chars-per-token ratio). This is fast but imprecise.

## Discovery

Anthropic provides a dedicated **token counting endpoint** (`POST /v1/messages/count_tokens`) that accepts the same payload as `CreateMessage` — including the full `tools` array — and returns the exact input token count.

**Source:** https://platform.claude.com/docs/en/build-with-claude/token-counting

## Decision

Support **both modes**, configurable via `UseExactTokenCount`:

- **Heuristic (default):** Fast, no API call. Good enough when token budget has headroom. Uses JSON serialization size / 4 as approximation.
- **Exact:** Calls `count_tokens` endpoint during assembly. Precise, but adds an API call per trim iteration. Use when budget is tight or when accuracy matters for cost optimization.

The assembler exposes both `Assemble()` (heuristic) and `AssembleWithTokenCount()` (exact). The manager selects which to use based on config.

## Tradeoff

| Mode | Accuracy | Latency | API Calls |
|---|---|---|---|
| Heuristic | ~80-90% accurate | None | 0 |
| Exact | 100% accurate | +50-100ms per trim iteration | 1+ |

In practice, the heuristic is sufficient for most requests (non-deferred tools rarely approach the budget). Exact counting matters when:
- The page promotes many tools and the budget is tight
- You need precise cost tracking for billing
- You're debugging why trimming behaves differently than expected
