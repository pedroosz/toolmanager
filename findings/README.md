# Findings

Research and design decisions for the Tool Management System.

## Problem

- [01 — Problem Statement](./problem/01-statement.md) — Why loading all ~65 tools into context is wrong

## Approaches

- [01 — Intent Decomposition (Considered)](./approaches/01-intent-decomposition.md) — Two-pass decomposition approach and why we moved past it
- [02 — Tool Search Tool (Chosen)](./approaches/02-tool-search.md) — Anthropic's native deferred loading mechanism

## Design Decisions

- [01 — Regex vs. BM25](./decisions/01-regex-vs-bm25.md) — Search variant tradeoffs and default choice
- [02 — Responsibility Split](./decisions/02-responsibility-split.md) — What we build vs. what the API provides
- [03 — Token Counting](./decisions/03-token-counting.md) — Heuristic vs. exact API token counting

## Architecture

- [01 — Architecture Overview](./architecture/01-overview.md) — Registry, selection, context assembly, token awareness
- [02 — Go Module Layout](./architecture/02-go-module-layout.md) — Package structure following go.dev/doc/modules/layout

## Testing & Scenarios

- [01 — Testing Strategy](./testing/01-strategy.md) — Mock approach and what tests validate
- [02 — Example Scenarios](./testing/02-scenarios.md) — Narrow, cross-domain, ambiguous, and multi-turn cases

## Optimizations

- [01 — Page-Aware Pre-Selection](./optimizations/01-page-aware-preselection.md) — Using CRM page context to dynamically promote tools to non-deferred
- [02 — Dynamic Page Mapping](./optimizations/02-dynamic-page-mapping.md) — Inferring domains from page entities instead of static lookup

## Scaling

- [01 — Scaling to 200+ Tools](./scaling/01-200-plus-tools.md) — How the approach handles growth
