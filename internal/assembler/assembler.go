package assembler

import (
	"context"
	"log/slog"

	"github.com/pedroosz/toolmanager/internal/anthropic"
	"github.com/pedroosz/toolmanager/internal/registry"
	"github.com/pedroosz/toolmanager/internal/selector"
)

// SearchVariant identifies which tool search implementation to use.
type SearchVariant string

const (
	SearchBM25  SearchVariant = "tool_search_tool_bm25_20251119"
	SearchRegex SearchVariant = "tool_search_tool_regex_20251119"
)

// Config controls how the assembler builds the tools array.
type Config struct {
	// SearchVariant selects the tool search type. Defaults to BM25.
	SearchVariant SearchVariant

	// ContextWindowTokens is the total context window size.
	// Defaults to 200000 (Claude Sonnet 4.6).
	ContextWindowTokens int

	// MaxToolBudgetRatio is the maximum fraction of the context window
	// that non-deferred tool definitions may consume. Defaults to 0.30.
	MaxToolBudgetRatio float64

	// Logger for token usage reporting. If nil, a default logger is used.
	Logger *slog.Logger
}

func (c *Config) setDefaults() {
	if c.SearchVariant == "" {
		c.SearchVariant = SearchBM25
	}
	if c.ContextWindowTokens == 0 {
		c.ContextWindowTokens = 200_000
	}
	if c.MaxToolBudgetRatio == 0 {
		c.MaxToolBudgetRatio = 0.30
	}
	if c.Logger == nil {
		c.Logger = slog.Default()
	}
}

// Assembler builds the tools array for an Anthropic API request.
type Assembler struct {
	config Config
}

// New creates an Assembler with the given config.
func New(cfg Config) *Assembler {
	cfg.setDefaults()
	return &Assembler{config: cfg}
}

// Result holds the assembled tools and token usage metadata.
type Result struct {
	// Tools is the final array to include in the API request.
	Tools []anthropic.Tool

	// NonDeferredTokens is the token count for non-deferred tools.
	// Exact if CountTokens was used, estimated otherwise.
	NonDeferredTokens int

	// TokenCountExact is true if NonDeferredTokens came from the API's
	// count_tokens endpoint rather than the local heuristic.
	TokenCountExact bool

	// DeferredCount is how many tools are deferred.
	DeferredCount int

	// Trimmed is the number of tools demoted from non-deferred to deferred
	// due to token budget constraints.
	Trimmed int
}

// Assemble takes a selector result and produces the tools array for the API request.
// It uses the local heuristic for token estimation.
func (a *Assembler) Assemble(sel selector.Result) Result {
	return a.assemble(sel, func(tools []*registry.Tool) int {
		return EstimateToolSetTokens(tools)
	}, false)
}

// AssembleWithTokenCount takes a selector result and uses the Anthropic API's
// count_tokens endpoint for exact token counts. This is more accurate than the
// local heuristic but requires an API call per trim iteration.
func (a *Assembler) AssembleWithTokenCount(ctx context.Context, client anthropic.Client, sel selector.Result, req anthropic.MessageRequest) Result {
	countFn := func(tools []*registry.Tool) int {
		// Build a request with only these tools as non-deferred to count.
		countReq := req
		countReq.Tools = make([]anthropic.Tool, 0, len(tools)+1)
		countReq.Tools = append(countReq.Tools, anthropic.Tool{
			Type: string(a.config.SearchVariant),
			Name: searchToolName(a.config.SearchVariant),
		})
		for _, t := range tools {
			countReq.Tools = append(countReq.Tools, toAPITool(t, false))
		}

		count, err := client.CountTokens(ctx, countReq)
		if err != nil {
			a.config.Logger.Warn("count_tokens failed, falling back to estimate", "error", err)
			return EstimateToolSetTokens(tools)
		}
		return count.InputTokens
	}

	return a.assemble(sel, countFn, true)
}

func (a *Assembler) assemble(sel selector.Result, countTokens func([]*registry.Tool) int, exact bool) Result {
	budget := int(float64(a.config.ContextWindowTokens) * a.config.MaxToolBudgetRatio)

	// Start with all non-deferred tools and check budget.
	nonDeferred := make([]*registry.Tool, len(sel.NonDeferred))
	copy(nonDeferred, sel.NonDeferred)
	deferred := make([]*registry.Tool, len(sel.Deferred))
	copy(deferred, sel.Deferred)

	trimmed := 0
	tokens := countTokens(nonDeferred)

	// If over budget, demote non-deferred tools to deferred (least important first).
	// We never demote always-loaded tools (meta/navigation).
	for tokens > budget && len(nonDeferred) > 0 {
		// Find the last non-essential tool to demote.
		demoteIdx := -1
		for i := len(nonDeferred) - 1; i >= 0; i-- {
			if !isEssential(nonDeferred[i]) {
				demoteIdx = i
				break
			}
		}
		if demoteIdx == -1 {
			break // only essential tools left, can't trim further
		}

		demoted := nonDeferred[demoteIdx]
		nonDeferred = append(nonDeferred[:demoteIdx], nonDeferred[demoteIdx+1:]...)
		deferred = append(deferred, demoted)
		trimmed++
		tokens = countTokens(nonDeferred)
	}

	// Build the final tools array.
	tools := make([]anthropic.Tool, 0, len(nonDeferred)+len(deferred)+1)

	// 1. Tool search tool (always first, never deferred).
	tools = append(tools, anthropic.Tool{
		Type: string(a.config.SearchVariant),
		Name: searchToolName(a.config.SearchVariant),
	})

	// 2. Non-deferred tools.
	for _, t := range nonDeferred {
		tools = append(tools, toAPITool(t, false))
	}

	// 3. Deferred tools.
	for _, t := range deferred {
		tools = append(tools, toAPITool(t, true))
	}

	result := Result{
		Tools:             tools,
		NonDeferredTokens: tokens,
		TokenCountExact:   exact,
		DeferredCount:     len(deferred),
		Trimmed:           trimmed,
	}

	a.config.Logger.Info("tools assembled",
		"non_deferred", len(nonDeferred),
		"deferred", len(deferred),
		"trimmed", trimmed,
		"non_deferred_tokens", tokens,
		"token_count_exact", exact,
		"budget", budget,
	)

	return result
}

// AssembleNarrow produces the tools array for intent-decomposition mode:
// no tool_search tool, no defer_loading flags. Only the selector's
// NonDeferred list is shipped — anything not selected is dropped entirely,
// because the second-pass call has no discovery mechanism to recover it.
// Token budget trimming still applies; essentials are never trimmed.
func (a *Assembler) AssembleNarrow(sel selector.Result) Result {
	return a.assembleNarrow(sel, func(tools []*registry.Tool) int {
		return EstimateToolSetTokens(tools)
	}, false)
}

// AssembleNarrowWithTokenCount is AssembleNarrow using the count_tokens API
// for exact budget enforcement during trim iterations.
func (a *Assembler) AssembleNarrowWithTokenCount(ctx context.Context, client anthropic.Client, sel selector.Result, req anthropic.MessageRequest) Result {
	countFn := func(tools []*registry.Tool) int {
		countReq := req
		countReq.Tools = make([]anthropic.Tool, 0, len(tools))
		for _, t := range tools {
			countReq.Tools = append(countReq.Tools, toAPITool(t, false))
		}
		count, err := client.CountTokens(ctx, countReq)
		if err != nil {
			a.config.Logger.Warn("count_tokens failed, falling back to estimate", "error", err)
			return EstimateToolSetTokens(tools)
		}
		return count.InputTokens
	}
	return a.assembleNarrow(sel, countFn, true)
}

func (a *Assembler) assembleNarrow(sel selector.Result, countTokens func([]*registry.Tool) int, exact bool) Result {
	budget := int(float64(a.config.ContextWindowTokens) * a.config.MaxToolBudgetRatio)

	tools := make([]*registry.Tool, len(sel.NonDeferred))
	copy(tools, sel.NonDeferred)

	trimmed := 0
	tokens := countTokens(tools)

	for tokens > budget && len(tools) > 0 {
		demoteIdx := -1
		for i := len(tools) - 1; i >= 0; i-- {
			if !isEssential(tools[i]) {
				demoteIdx = i
				break
			}
		}
		if demoteIdx == -1 {
			break
		}
		tools = append(tools[:demoteIdx], tools[demoteIdx+1:]...)
		trimmed++
		tokens = countTokens(tools)
	}

	apiTools := make([]anthropic.Tool, 0, len(tools))
	for _, t := range tools {
		apiTools = append(apiTools, toAPITool(t, false))
	}

	result := Result{
		Tools:             apiTools,
		NonDeferredTokens: tokens,
		TokenCountExact:   exact,
		DeferredCount:     0,
		Trimmed:           trimmed,
	}

	a.config.Logger.Info("tools assembled (narrow)",
		"non_deferred", len(tools),
		"trimmed", trimmed,
		"non_deferred_tokens", tokens,
		"token_count_exact", exact,
		"budget", budget,
	)

	return result
}

func toAPITool(t *registry.Tool, deferred bool) anthropic.Tool {
	tool := anthropic.Tool{
		Name:        t.Name,
		Description: t.Description,
		InputSchema: t.InputSchema,
	}
	if deferred {
		tool.DeferLoading = true
	}
	return tool
}

func isEssential(t *registry.Tool) bool {
	return t.Domain == registry.DomainMeta || t.Domain == registry.DomainNavigation
}

func searchToolName(variant SearchVariant) string {
	switch variant {
	case SearchRegex:
		return "tool_search_tool_regex"
	default:
		return "tool_search_tool_bm25"
	}
}
