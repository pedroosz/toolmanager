---
name: evaluate
description: Evaluation phase — assess approaches, test assumptions, hone the chosen direction, and explain the reasoning. Requires prior /explore output.
allowed-tools: Read, Glob, Grep, Agent, Bash, Write, Edit, mcp__plugin_context-mode_context-mode__ctx_fetch_and_index, mcp__plugin_context-mode_context-mode__ctx_search, mcp__plugin_context7_context7__resolve-library-id, mcp__plugin_context7_context7__query-docs
argument-hint: [<specific approach to evaluate> | <question to resolve>]
---

# Evaluate

Assess and refine approaches from the explore phase. This is the convergent phase — narrow down to a decision.

## Arguments

- `$ARGUMENTS` - Optional. Either:
  - A specific approach or question to evaluate deeper
  - If omitted, evaluates all approaches from `findings/approaches/`

## Prerequisites

- `findings/` directory must exist with explore phase output
- At least 2 approaches documented in `findings/approaches/`

## Process

### 1. Load Context

- Read `findings/README.md` and all approach files
- Understand the trade-offs already identified

### 2. Stress-Test Each Approach

- For each approach, ask:
  - Does it handle the edge cases from the problem statement?
  - What are the failure modes?
  - How does it scale?
  - What's the maintenance burden?
- Remove weaknesses that aren't actually unique to one approach (shared problems aren't differentiators)

### 3. Compare on Decision Axes

- Pick concrete criteria that matter for this problem (not generic ones)
- Score or rank approaches on each axis
- Identify if one approach clearly dominates or if it's a genuine trade-off

### 4. Make Sub-Decisions

- For the chosen approach, identify secondary decisions (e.g., which variant, what defaults)
- Research each sub-decision with the same rigor
- Document the reasoning, not just the choice

### 5. Assess Scenario Coverage

If the problem statement includes example scenarios or test cases:

- **Map each scenario** to the chosen approach — does it handle every one?
- **Identify gaps** — what classes of input are NOT covered by the given scenarios? Think about:
  - Edge cases (empty input, max limits, invalid data)
  - Boundary conditions between approaches/domains
  - Failure modes (what happens when the system gets it wrong?)
  - Scale scenarios (what changes at 2x, 10x, 100x?)
- **Propose missing scenarios** — write them in the same format as the originals
- **Flag over-tested areas** — are multiple scenarios testing the same thing?

Document scenario assessment in `findings/testing/`. This directly informs what tests to write in the build phase.

### 6. Identify Optimizations

- Now that the approach is chosen, what enhancements layer on top?
- Which are worth building now vs. documenting for later?

## Output

Update `findings/` with:

1. `findings/decisions/` — Each decision as a separate file with:
   - The decision made
   - Why (the reasoning, not just "it's better")
   - What was rejected and why
2. `findings/optimizations/` — Enhancements identified for later
3. Update `findings/README.md` index with new sections

## Anti-patterns

- Do not evaluate in the abstract — use the actual problem's scenarios
- Do not add decisions without explaining what was rejected
- Do not conflate "I like this" with "this is better for these reasons"
- Do not skip sub-decisions — they compound into the architecture
