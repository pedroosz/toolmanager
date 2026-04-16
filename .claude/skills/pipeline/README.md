# Problem-to-Solution Pipeline

A set of Claude Code skills that structure how you go from a problem statement to working code.

## The Pipeline

```
/explore → /evaluate → /document → /build
```

Or run the full thing with checkpoints:

```
/pipeline <problem>
```

## Skills

### `/explore <problem>`

Research phase. Takes a problem statement (text or file path) and:

- Reads and internalizes the problem
- Brainstorms 2-3+ distinct approaches
- Researches APIs, platform features, and prior art
- Surfaces trade-offs between approaches

**Output:** `findings/` directory with problem statement and approaches documented.

Does NOT pick a winner — presents the landscape for discussion.

### `/evaluate`

Assessment phase. Reads the explore output and:

- Stress-tests each approach against the problem's scenarios
- Compares on concrete decision axes
- Makes and documents decisions with reasoning
- Identifies optimizations for later

**Output:** `findings/decisions/` and `findings/optimizations/` added.

### `/document [review | organize | verify]`

Documentation phase. Organizes and verifies all findings:

- Structures findings into categorized subdirectories
- Numbers files for reading order
- Checks for stale numbers, broken links, outdated claims
- Cross-references documentation against actual code (if code exists)

**Output:** Clean, consistent `findings/` directory.

### `/build [plan | phase N | all]`

Build phase. Fetches up-to-date docs via Context7, then:

- `plan` — Architects the solution, creates phased task breakdown
- `phase N` — Implements a specific phase with tests
- `all` — Plans and implements everything

**Output:** Working code with passing tests, CLAUDE.md, README.

### `/pipeline <problem>`

Orchestrator. Runs all four phases in sequence with user checkpoints between each. You can steer, add context, or skip ahead at each checkpoint.

## Usage Examples

**Full pipeline for a take-home challenge:**
```
/pipeline take-home-challenge.md
```

**Just research a problem:**
```
/explore "We need to manage 60+ tools for an AI agent without loading all of them into context"
```

**Already know your approach, just build:**
```
/build all
```

**Run phases individually with discussion between:**
```
/explore take-home-challenge.md
# discuss approaches...
/evaluate
# discuss decisions...
/document verify
# review findings...
/build plan
# review architecture...
/build all
```

## Directory Structure

The pipeline produces:

```
project/
├── findings/
│   ├── README.md           ← Master index
│   ├── problem/            ← Problem statement
│   ├── approaches/         ← Approaches considered
│   ├── decisions/          ← Design decisions with reasoning
│   ├── architecture/       ← System design docs
│   ├── testing/            ← Test strategy and scenarios
│   ├── optimizations/      ← Future improvements
│   └── scaling/            ← Growth considerations
├── CLAUDE.md               ← Project docs for Claude Code
├── README.md               ← Project README
└── <source code>           ← Implementation
```
