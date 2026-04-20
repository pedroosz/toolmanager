package toolmanager

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/pedroosz/toolmanager/internal/anthropic"
	"github.com/pedroosz/toolmanager/internal/assembler"
	"github.com/pedroosz/toolmanager/internal/classifier"
	"github.com/pedroosz/toolmanager/internal/registry"
	"github.com/pedroosz/toolmanager/internal/selector"
)

// Request represents a user's message along with CRM context.
type Request struct {
	// UserMessage is the text the user typed.
	UserMessage string

	// Page is the CRM page the user is currently on (e.g., "contacts", "deals").
	// Empty string means no page context is available.
	Page string

	// ConversationHistory holds prior turns for multi-turn conversations.
	ConversationHistory []anthropic.Message

	// PriorDomains are the domains inferred on earlier turns of the same
	// conversation. The manager unions these with the current turn's
	// classification so that, for example, a turn-2 follow-up like "now email
	// them" still has the contact tools it inherited from turn 1.
	PriorDomains []registry.Domain

	// SystemPrompt is an optional system prompt for the execution call.
	SystemPrompt string
}

// Response wraps the API response with tool management metadata.
type Response struct {
	// Message is the model's response from the second (execution) pass.
	Message *anthropic.MessageResponse

	// Intent is the classifier's first-pass output. Useful for callers to
	// persist across turns via Request.PriorDomains.
	Intent classifier.Intent

	// ToolStats reports what the management layer did.
	ToolStats ToolStats
}

// ToolStats captures metrics about tool selection and assembly for a request.
type ToolStats struct {
	// NonDeferredCount is the number of tools shipped to the execution call.
	NonDeferredCount  int
	// DroppedCount is the number of tools the registry holds that were not
	// shipped on this request — the intent-decomp equivalent of "deferred".
	DroppedCount      int
	TrimmedCount      int
	NonDeferredTokens int
	TokenCountExact   bool
	TokenBudget       int
	Page              string

	// Classifier diagnostics.
	ClassifierConfidence float64
	ClassifierAmbiguous  bool
	ClassifiedDomains    []registry.Domain
}

// Config controls the Manager's behavior.
type Config struct {
	// ContextWindowTokens is the model's context window size. Defaults to 200000.
	ContextWindowTokens int

	// MaxToolBudgetRatio is the max fraction of context for shipped tool
	// definitions. Defaults to 0.30.
	MaxToolBudgetRatio float64

	// UseExactTokenCount enables calling /v1/messages/count_tokens for
	// precise budget enforcement instead of the local heuristic.
	UseExactTokenCount bool

	// Model is the Anthropic model ID for the execution call. Defaults to
	// claude-sonnet-4-6-20250514.
	Model string

	// ClassifierModel is the model for the first-pass classification call.
	// Defaults to Haiku — classification is simple and benefits from a
	// cheap, fast model.
	ClassifierModel string

	// MinConfidence is the threshold below which the classifier's output is
	// treated as ambiguous, widening the selection. Defaults to 0.5.
	MinConfidence float64

	// MaxTokens is the max output tokens per request. Defaults to 4096.
	MaxTokens int

	// Logger for structured logging. If nil, a default is used.
	Logger *slog.Logger
}

func (c *Config) setDefaults() {
	if c.ContextWindowTokens == 0 {
		c.ContextWindowTokens = 200_000
	}
	if c.MaxToolBudgetRatio == 0 {
		c.MaxToolBudgetRatio = 0.30
	}
	if c.Model == "" {
		c.Model = "claude-sonnet-4-6-20250514"
	}
	if c.ClassifierModel == "" {
		c.ClassifierModel = "claude-haiku-4-5-20251001"
	}
	if c.MinConfidence == 0 {
		c.MinConfidence = 0.5
	}
	if c.MaxTokens == 0 {
		c.MaxTokens = 4096
	}
	if c.Logger == nil {
		c.Logger = slog.Default()
	}
}

// Manager orchestrates the two-pass intent-decomposition flow: classify the
// user prompt into CRM domains (pass 1), then run the execution call with
// only the tools from those domains (pass 2).
type Manager struct {
	client     anthropic.Client
	registry   *registry.Registry
	selector   *selector.Selector
	assembler  *assembler.Assembler
	classifier *classifier.Classifier
	config     Config
}

// NewManager creates a Manager pre-loaded with all CRM tool definitions.
func NewManager(client anthropic.Client, cfg Config) *Manager {
	cfg.setDefaults()

	reg := registry.NewWithDefaults()
	sel := selector.New(reg)
	asm := assembler.New(assembler.Config{
		ContextWindowTokens: cfg.ContextWindowTokens,
		MaxToolBudgetRatio:  cfg.MaxToolBudgetRatio,
		Logger:              cfg.Logger,
	})
	clf := classifier.New(client, reg, classifier.Config{
		Model:         cfg.ClassifierModel,
		MinConfidence: cfg.MinConfidence,
		Logger:        cfg.Logger,
	})

	return &Manager{
		client:     client,
		registry:   reg,
		selector:   sel,
		assembler:  asm,
		classifier: clf,
		config:     cfg,
	}
}

// HandleRequest runs the two-pass flow.
func (m *Manager) HandleRequest(ctx context.Context, req Request) (*Response, error) {
	// Pass 1: classify intent.
	intent, err := m.classifier.Classify(ctx, req.UserMessage, req.Page)
	if err != nil {
		return nil, fmt.Errorf("classify: %w", err)
	}

	// Multi-turn: union prior turns' domains so follow-ups like "now email
	// them" keep the contact tools from the earlier turn.
	if len(req.PriorDomains) > 0 {
		intent.Domains = unionDomains(intent.Domains, req.PriorDomains)
	}

	// Low confidence → widen. The user can trust a high-confidence classification
	// but shouldn't be silently narrowed on a bad one.
	if intent.Confidence < m.config.MinConfidence {
		intent.Ambiguous = true
	}

	// Narrow the registry to the intent domains + page + essentials.
	selResult := m.selector.SelectWithIntent(req.Page, intent)

	// Build the execution message list.
	messages := make([]anthropic.Message, 0, len(req.ConversationHistory)+1)
	messages = append(messages, req.ConversationHistory...)
	messages = append(messages, anthropic.Message{
		Role: "user",
		Content: []anthropic.ContentBlock{
			{Type: "text", Text: req.UserMessage},
		},
	})

	// Assemble the narrowed tools array (no search tool, no defer flags).
	var asmResult assembler.Result
	if m.config.UseExactTokenCount {
		countReq := anthropic.MessageRequest{
			Model:     m.config.Model,
			MaxTokens: m.config.MaxTokens,
			System:    req.SystemPrompt,
			Messages:  messages,
		}
		asmResult = m.assembler.AssembleNarrowWithTokenCount(ctx, m.client, selResult, countReq)
	} else {
		asmResult = m.assembler.AssembleNarrow(selResult)
	}

	// Pass 2: execution call.
	apiReq := anthropic.MessageRequest{
		Model:     m.config.Model,
		MaxTokens: m.config.MaxTokens,
		System:    req.SystemPrompt,
		Messages:  messages,
		Tools:     asmResult.Tools,
	}
	apiResp, err := m.client.CreateMessage(ctx, apiReq)
	if err != nil {
		return nil, err
	}

	budget := int(float64(m.config.ContextWindowTokens) * m.config.MaxToolBudgetRatio)

	return &Response{
		Message: apiResp,
		Intent:  intent,
		ToolStats: ToolStats{
			NonDeferredCount:     len(asmResult.Tools),
			DroppedCount:         len(selResult.Deferred) + asmResult.Trimmed,
			TrimmedCount:         asmResult.Trimmed,
			NonDeferredTokens:    asmResult.NonDeferredTokens,
			TokenCountExact:      asmResult.TokenCountExact,
			TokenBudget:          budget,
			Page:                 req.Page,
			ClassifierConfidence: intent.Confidence,
			ClassifierAmbiguous:  intent.Ambiguous,
			ClassifiedDomains:    intent.Domains,
		},
	}, nil
}

// Registry returns the underlying tool registry for inspection.
func (m *Manager) Registry() *registry.Registry {
	return m.registry
}

func unionDomains(a, b []registry.Domain) []registry.Domain {
	seen := make(map[registry.Domain]bool, len(a)+len(b))
	out := make([]registry.Domain, 0, len(a)+len(b))
	for _, d := range a {
		if !seen[d] {
			seen[d] = true
			out = append(out, d)
		}
	}
	for _, d := range b {
		if !seen[d] {
			seen[d] = true
			out = append(out, d)
		}
	}
	return out
}
