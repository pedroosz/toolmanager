---
name: explore
description: Research phase — brainstorm approaches, investigate APIs/docs, surface trade-offs, and produce raw findings before committing to a direction.
allowed-tools: Read, Glob, Grep, Agent, Bash, WebFetch, WebSearch, mcp__plugin_context-mode_context-mode__ctx_fetch_and_index, mcp__plugin_context-mode_context-mode__ctx_search, mcp__plugin_context7_context7__resolve-library-id, mcp__plugin_context7_context7__query-docs
argument-hint: <problem statement or file path>
---

# Explore

Research a problem space before committing to a solution. This is the divergent phase — cast a wide net.

## Arguments

- `$ARGUMENTS` - Required. Either:
  - A problem description in plain text
  - A file path containing the problem definition (spec, brief, issue)

## Process

### 1. Understand the Problem

- Read and internalize the full problem statement
- Identify the core constraint or challenge (not just the surface ask)
- Note what success looks like and what the deliverables are

### 2. Brainstorm Approaches

- Generate at least 2-3 distinct approaches to the problem
- For each approach, identify:
  - How it works (mechanism)
  - Strengths (what it handles well)
  - Weaknesses (where it breaks down)
  - Complexity (how much you're building vs. leveraging)

### 3. Research

- **Search the web** for existing solutions, blog posts, discussions, and best practices related to the problem. Use WebSearch to find relevant results, then fetch and index the most promising ones.
- **Fetch documentation** for any APIs, SDKs, or platform features mentioned in the problem or discovered during search. Use Context7 for library docs and ctx_fetch_and_index for URLs the user provides or that web search surfaces.
- **Look for prior art** — how have others solved this? Check official docs, GitHub discussions, and technical blogs.
- **Check platform primitives** — does the platform/framework already have built-in features for this? A native solution beats a custom one.

### 4. Surface Trade-offs

- Compare approaches on concrete axes: latency, complexity, accuracy, maintainability
- Identify which weaknesses are shared across approaches vs. unique to one
- Note any assumptions each approach makes

## Output

Write findings to `findings/` directory:

1. Create `findings/` directory if it doesn't exist
2. Create `findings/README.md` as an index
3. Write each finding as a separate file organized by category:
   - `findings/problem/` — Problem statement and constraints
   - `findings/approaches/` — Each approach considered with strengths/weaknesses
4. Number files to indicate reading order (e.g., `01-intent-decomposition.md`)

Do NOT pick a winner yet. Present the landscape to the user for discussion.

## Anti-patterns

- Do not jump to implementation
- Do not dismiss approaches without explaining why
- Do not research endlessly — timebox to what's needed to compare approaches
- Do not write code in this phase
