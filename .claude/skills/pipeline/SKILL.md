---
name: pipeline
description: Orchestrator — runs the full explore > evaluate > document > build pipeline for a problem. Checkpoints with the user between phases.
allowed-tools: Read, Glob, Grep, Write, Edit, Bash, Agent, TaskCreate, TaskUpdate, TaskList, TaskGet, WebFetch, WebSearch, mcp__plugin_context-mode_context-mode__ctx_fetch_and_index, mcp__plugin_context-mode_context-mode__ctx_search, mcp__plugin_context7_context7__resolve-library-id, mcp__plugin_context7_context7__query-docs
argument-hint: <problem statement or file path>
---

# Pipeline

Full problem-to-solution pipeline: explore > evaluate > document > build.

Checkpoints with the user between each phase so they can steer, add context, or skip ahead.

## Arguments

- `$ARGUMENTS` - Required. Either:
  - A problem description in plain text
  - A file path containing the problem definition

## Phases

### Phase 1: Explore

Research the problem space. Brainstorm approaches, investigate APIs and docs, surface trade-offs.

**Output:** `findings/` with problem statement and approaches documented.

**Checkpoint:** Present the approaches to the user. Ask:
- Do any of these resonate?
- Is there an approach or constraint I missed?
- Should I research anything deeper before we evaluate?

### Phase 2: Evaluate

Assess and compare approaches. Stress-test against the problem's scenarios. Make decisions.

**Output:** `findings/decisions/` and `findings/optimizations/` added.

**Checkpoint:** Present the chosen approach and key decisions. Ask:
- Does this direction feel right?
- Any sub-decisions you want to weigh in on?
- Ready to move to implementation?

### Phase 3: Document

Organize all findings into a clean, consistent knowledge base. Verify cross-references and accuracy.

**Output:** Clean `findings/` with categorized, numbered, indexed files.

**Checkpoint:** Brief the user on the findings structure. This is a light checkpoint — skip if the user is eager to build.

### Phase 4: Build

Fetch documentation for the tech stack, architect the solution, split into phases, implement with tests.

**Output:** Working code with passing tests, CLAUDE.md, README.md.

**Checkpoint:** After planning (before coding), present the architecture and phase breakdown. Ask:
- Does this structure make sense?
- Any packages or patterns you'd prefer?
- Ready to start coding?

## Rules

- Never skip a checkpoint — the user must confirm before moving to the next phase
- If the user provides new information at a checkpoint, incorporate it before proceeding
- If the user wants to skip a phase (e.g., "just build it"), respect that but note what was skipped
- Each phase should be invocable independently via its own skill (`/explore`, `/evaluate`, `/document`, `/build`)
