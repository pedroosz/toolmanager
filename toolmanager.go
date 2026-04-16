package toolmanager

import (
	"context"
	"log/slog"

	"github.com/pedroosz/toolmanager/internal/anthropic"
	"github.com/pedroosz/toolmanager/internal/assembler"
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

	// SystemPrompt is an optional system prompt to include.
	SystemPrompt string
}

// Response wraps the API response with tool management metadata.
type Response struct {
	// Message is the model's response.
	Message *anthropic.MessageResponse

	// ToolStats reports what the management layer did.
	ToolStats ToolStats
}

// ToolStats captures metrics about tool selection and assembly for a request.
type ToolStats struct {
	NonDeferredCount  int
	DeferredCount     int
	TrimmedCount      int
	NonDeferredTokens int
	TokenCountExact   bool
	TokenBudget       int
	SearchVariant     string
	Page              string
}

// Config controls the Manager's behavior.
type Config struct {
	// SearchVariant selects BM25 or regex for tool search. Defaults to BM25.
	SearchVariant assembler.SearchVariant

	// ContextWindowTokens is the model's context window size. Defaults to 200000.
	ContextWindowTokens int

	// MaxToolBudgetRatio is the max fraction of context for non-deferred tools. Defaults to 0.30.
	MaxToolBudgetRatio float64

	// UseExactTokenCount enables calling the /v1/messages/count_tokens endpoint
	// for precise token budgeting instead of the local heuristic. More accurate
	// but adds an API call during assembly.
	UseExactTokenCount bool

	// Model is the Anthropic model ID. Defaults to "claude-sonnet-4-6-20250514".
	Model string

	// MaxTokens is the max output tokens per request. Defaults to 4096.
	MaxTokens int

	// Logger for structured logging. If nil, a default is used.
	Logger *slog.Logger
}

func (c *Config) setDefaults() {
	if c.SearchVariant == "" {
		c.SearchVariant = assembler.SearchBM25
	}
	if c.ContextWindowTokens == 0 {
		c.ContextWindowTokens = 200_000
	}
	if c.MaxToolBudgetRatio == 0 {
		c.MaxToolBudgetRatio = 0.30
	}
	if c.Model == "" {
		c.Model = "claude-sonnet-4-6-20250514"
	}
	if c.MaxTokens == 0 {
		c.MaxTokens = 4096
	}
	if c.Logger == nil {
		c.Logger = slog.Default()
	}
}

// Manager is the top-level orchestrator that ties the registry, selector,
// assembler, and API client together.
type Manager struct {
	client    anthropic.Client
	registry  *registry.Registry
	selector  *selector.Selector
	assembler *assembler.Assembler
	config    Config
}

// NewManager creates a Manager pre-loaded with all CRM tool definitions.
func NewManager(client anthropic.Client, cfg Config) *Manager {
	cfg.setDefaults()

	reg := registry.NewWithDefaults()
	sel := selector.New(reg)
	asm := assembler.New(assembler.Config{
		SearchVariant:       cfg.SearchVariant,
		ContextWindowTokens: cfg.ContextWindowTokens,
		MaxToolBudgetRatio:  cfg.MaxToolBudgetRatio,
		Logger:              cfg.Logger,
	})

	return &Manager{
		client:    client,
		registry:  reg,
		selector:  sel,
		assembler: asm,
		config:    cfg,
	}
}

// HandleRequest processes a user request: selects tools, assembles the API payload,
// and sends it to the model.
func (m *Manager) HandleRequest(ctx context.Context, req Request) (*Response, error) {
	// 1. Select tools based on page context.
	selResult := m.selector.Select(req.Page)

	// 2. Build the conversation messages (needed for exact token counting).
	messages := make([]anthropic.Message, 0, len(req.ConversationHistory)+1)
	messages = append(messages, req.ConversationHistory...)
	messages = append(messages, anthropic.Message{
		Role: "user",
		Content: []anthropic.ContentBlock{
			{Type: "text", Text: req.UserMessage},
		},
	})

	// 3. Assemble the tools array with token budgeting.
	var asmResult assembler.Result
	if m.config.UseExactTokenCount {
		// Use the count_tokens API for precise budget enforcement.
		countReq := anthropic.MessageRequest{
			Model:     m.config.Model,
			MaxTokens: m.config.MaxTokens,
			System:    req.SystemPrompt,
			Messages:  messages,
		}
		asmResult = m.assembler.AssembleWithTokenCount(ctx, m.client, selResult, countReq)
	} else {
		asmResult = m.assembler.Assemble(selResult)
	}

	// 4. Send to the model.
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
		ToolStats: ToolStats{
			NonDeferredCount:  len(asmResult.Tools) - asmResult.DeferredCount - 1, // -1 for search tool
			DeferredCount:     asmResult.DeferredCount,
			TrimmedCount:      asmResult.Trimmed,
			NonDeferredTokens: asmResult.NonDeferredTokens,
			TokenCountExact:   asmResult.TokenCountExact,
			TokenBudget:       budget,
			SearchVariant:     string(m.config.SearchVariant),
			Page:              req.Page,
		},
	}, nil
}

// Registry returns the underlying tool registry for inspection.
func (m *Manager) Registry() *registry.Registry {
	return m.registry
}
