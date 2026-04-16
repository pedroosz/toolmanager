---
name: document
description: Documentation phase — organize findings into a structured knowledge base, verify consistency, and prepare for implementation. Requires prior /explore and /evaluate output.
allowed-tools: Read, Glob, Grep, Write, Edit, Bash, Agent
argument-hint: [review | organize | verify]
---

# Document

Organize and verify all findings into a clean, consistent knowledge base that will guide implementation.

## Arguments

- `$ARGUMENTS` - Optional. One of:
  - `review` — Check existing findings for inconsistencies, stale references, wrong numbers
  - `organize` — Restructure findings into categorized folders with an index
  - `verify` — Do both: organize then review
  - If omitted, defaults to `verify`

## Prerequisites

- `findings/` directory must exist with explore and evaluate phase output

## Process

### 1. Inventory

- Read `findings/README.md` and all finding files
- List every claim, number, reference, and link
- Identify which findings are from explore (approaches) vs. evaluate (decisions)

### 2. Organize

- Ensure findings are in categorized subdirectories:
  - `problem/` — Problem statement and constraints
  - `approaches/` — Approaches considered (with verdicts)
  - `decisions/` — Design decisions with reasoning
  - `architecture/` — System design and structure
  - `testing/` — Test strategy and scenarios
  - `optimizations/` — Future improvements
  - `scaling/` — Growth considerations
- Number files within each category to indicate reading order
- Update `findings/README.md` as the master index with links to every file

### 3. Verify Consistency

Check every finding file for:

- **Stale numbers** — Tool counts, test counts, package counts that don't match the current state
- **Invalid references** — Links to files that don't exist, broken relative paths
- **Outdated claims** — Features listed as "future work" that were already implemented
- **Interface mismatches** — Code snippets in findings that don't match actual implementation
- **Terminology drift** — Same concept called different names across files

### 4. Cross-Reference with Code

If code already exists:

- Grep for type names, function names, and constants mentioned in findings
- Verify they exist and match the documented signatures
- Check that package descriptions match actual package responsibilities

### 5. Fix Issues

- Fix every inconsistency found
- Do not leave "TODO: fix this" — fix it now or remove the claim

## Output

- Clean `findings/` directory with categorized, numbered, indexed files
- All links verified
- All numbers accurate
- Report of what was found and fixed

## Anti-patterns

- Do not reorganize content that's already well-structured just for the sake of it
- Do not add new findings in this phase — only organize and verify existing ones
- Do not delete findings, only correct them
