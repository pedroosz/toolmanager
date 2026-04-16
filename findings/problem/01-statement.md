# Problem Statement

CRM has ~60 tools (65 when fully enumerated from the spec). Loading all into Claude's context per request wastes tokens, degrades tool selection accuracy, increases latency/cost, and leaves less room for conversation history.

Tool definitions are verbose (JSON Schema). A typical multi-server setup can consume ~55k tokens in definitions alone before Claude does any actual work. Claude's ability to correctly pick the right tool degrades significantly once you exceed 30-50 available tools.

The goal: give the model only what it needs, when it needs it.

## Success Criteria

- Given a narrow prompt (e.g., "How many contacts do I have?"), the model sees only the relevant tools — not the full 65
- Cross-domain requests load tools from multiple domains without loading all of them
- Multi-turn conversations adapt the tool set between turns without manual intervention
- Token usage for tool definitions stays within a budget (30% of context window)
- The system is testable without hitting the real Anthropic API

## Constraints

- Language: Go, stdlib only
- Must mock Anthropic API calls
- 3-4 hours max implementation time
- Tests must cover tool selection logic and token budgeting
