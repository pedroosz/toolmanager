---
name: build
description: Build phase — architect the solution, split into phased tasks, implement code and tests. Requires prior findings from /explore, /evaluate, and /document.
allowed-tools: Read, Glob, Grep, Write, Edit, Bash, Agent, TaskCreate, TaskUpdate, TaskList, TaskGet, mcp__plugin_context7_context7__resolve-library-id, mcp__plugin_context7_context7__query-docs
argument-hint: [plan | phase <N> | all]
---

# Build

Architect and implement the solution based on documented findings and decisions.

## Arguments

- `$ARGUMENTS` - Optional. One of:
  - `plan` — Create the architecture and task breakdown without writing code
  - `phase <N>` — Implement a specific phase (e.g., `phase 1`)
  - `all` — Plan and implement all phases sequentially
  - If omitted, defaults to `plan`

## Prerequisites

- `findings/` directory with decisions and architecture docs from prior phases
- User has reviewed and approved the approach

## Process

### 0. Gather Documentation

Before writing any code, fetch up-to-date documentation for the libraries, frameworks, and APIs you're about to use.

- Identify the key technologies from the findings (language, frameworks, APIs, SDKs)
- Use `mcp__plugin_context7_context7__resolve-library-id` to resolve each to a Context7 library ID
- Use `mcp__plugin_context7_context7__query-docs` to fetch relevant docs:
  - Module/package layout conventions for the language
  - API reference for any SDKs being integrated
  - Testing patterns and conventions
  - Any specific features referenced in the findings (e.g., tool use, streaming, etc.)
- This ensures code follows current API signatures and idioms, not stale training data

### 1. Plan — Architecture

- Read all findings, especially `findings/decisions/` and `findings/architecture/`
- Define the package/module structure following language conventions
  - For Go: follow https://go.dev/doc/modules/layout
  - For other languages: follow their equivalent community standards
- Define the dependency graph between packages
- Identify the public API surface vs. internal implementation
- Document the architecture in `findings/architecture/`

### 2. Plan — Phase Breakdown

Split work into phases where:

- Each phase produces testable, working code
- Phases have clear dependencies (what blocks what)
- Independent phases can run in parallel
- Each phase is small enough to complete and verify in one session

Create tasks using TaskCreate with:

- Clear subject in imperative form
- Description listing the files to create/modify
- Dependencies between phases via addBlockedBy

### 3. Implement — Per Phase

For each phase:

1. Mark the task as `in_progress`
2. Write the code following the architecture plan
3. Write tests alongside the code (not after)
4. Run tests and fix failures
5. Mark the task as `completed`
6. Move to the next unblocked phase

### 4. Implement — Final Verification

After all phases:

- Run the full test suite
- Verify test count matches expectations
- Write CLAUDE.md with build/test commands and architecture summary
- Write README.md with approach explanation, if required by the deliverables

## Conventions

- Tests live alongside their source files (`_test.go`, `*.test.ts`, etc.)
- Mock external dependencies via interfaces, not test doubles of concrete types
- Every package should be testable in isolation
- Run the full test suite after each phase, not just the phase's tests

## Output

- Working code with passing tests
- CLAUDE.md documenting the project
- Task list showing completed phases
- Architecture documented in findings

## Anti-patterns

- Do not write code before the plan is clear
- Do not skip tests to move faster
- Do not implement features not in the findings/decisions
- Do not batch all testing to the end — test each phase as you go
- Do not amend the architecture mid-build without updating the findings
