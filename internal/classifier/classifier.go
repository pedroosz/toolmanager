// Package classifier runs the first pass of intent decomposition: it asks
// the model which CRM domains a user prompt touches, so the second pass
// only needs to carry the tools from those domains.
//
// The call uses a forced tool_choice on a "classify_intent" tool, which
// guarantees structured JSON output instead of relying on text parsing.
package classifier

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"strings"

	"github.com/pedroosz/toolmanager/internal/anthropic"
	"github.com/pedroosz/toolmanager/internal/registry"
)

// ToolName is the name of the forced tool used for structured output.
const ToolName = "classify_intent"

// Intent is the classifier's structured output.
type Intent struct {
	Domains    []registry.Domain
	Confidence float64
	Ambiguous  bool
	Reasoning  string
}

// Config controls classifier behavior.
type Config struct {
	// Model is the Anthropic model used for the classifier call. Default is
	// Haiku — classification is simple and benefits from a cheap, fast model.
	Model string

	// MaxTokens bounds the classifier response. 512 is plenty for a
	// structured tool call of this size.
	MaxTokens int

	// MinConfidence is the threshold below which the caller should treat
	// the result as ambiguous (and widen its tool selection accordingly).
	// The classifier itself does not act on this; it only reports.
	MinConfidence float64

	// Logger for structured logging. If nil, slog.Default() is used.
	Logger *slog.Logger
}

func (c *Config) setDefaults() {
	if c.Model == "" {
		c.Model = "claude-haiku-4-5-20251001"
	}
	if c.MaxTokens == 0 {
		c.MaxTokens = 512
	}
	if c.MinConfidence == 0 {
		c.MinConfidence = 0.5
	}
	if c.Logger == nil {
		c.Logger = slog.Default()
	}
}

// Classifier runs the first pass of intent decomposition.
type Classifier struct {
	client   anthropic.Client
	registry *registry.Registry
	config   Config
	// catalog is the tool list sent to the model on every classify call.
	// Built once at construction since the registry is immutable after.
	catalog string
	// domainEnum is the enum list for the classify_intent tool's schema.
	domainEnum []string
}

// New builds a Classifier backed by the given client and registry.
func New(client anthropic.Client, reg *registry.Registry, cfg Config) *Classifier {
	cfg.setDefaults()

	domains := reg.Domains()
	enum := make([]string, 0, len(domains))
	for _, d := range domains {
		enum = append(enum, string(d))
	}
	sort.Strings(enum)

	return &Classifier{
		client:     client,
		registry:   reg,
		config:     cfg,
		catalog:    buildCatalog(reg),
		domainEnum: enum,
	}
}

// Classify runs the first-pass call.
func (c *Classifier) Classify(ctx context.Context, prompt, page string) (Intent, error) {
	if strings.TrimSpace(prompt) == "" {
		return Intent{}, fmt.Errorf("classifier: empty prompt")
	}

	tool := anthropic.Tool{
		Name:        ToolName,
		Description: "Classify a CRM user prompt into the domains whose tools are needed to answer it.",
		InputSchema: &anthropic.InputSchema{
			Type: "object",
			Properties: map[string]anthropic.Property{
				"domains": {
					Type:        "array",
					Description: "CRM domains needed to handle this prompt. Pick the smallest set that covers it.",
					Items:       &anthropic.Property{Type: "string", Enum: c.domainEnum},
				},
				"confidence": {
					Type:        "number",
					Description: "Confidence in the classification, 0.0 to 1.0.",
				},
				"ambiguous": {
					Type:        "boolean",
					Description: "True if the prompt is too vague to confidently pick domains.",
				},
				"reasoning": {
					Type:        "string",
					Description: "Short justification for the selected domains.",
				},
			},
			Required: []string{"domains", "confidence", "ambiguous"},
		},
	}

	req := anthropic.MessageRequest{
		Model:     c.config.Model,
		MaxTokens: c.config.MaxTokens,
		System:    c.systemPrompt(page),
		Messages: []anthropic.Message{
			{Role: "user", Content: []anthropic.ContentBlock{{Type: "text", Text: prompt}}},
		},
		Tools:      []anthropic.Tool{tool},
		ToolChoice: &anthropic.ToolChoice{Type: "tool", Name: ToolName},
	}

	resp, err := c.client.CreateMessage(ctx, req)
	if err != nil {
		return Intent{}, fmt.Errorf("classifier call failed: %w", err)
	}

	intent, err := parseIntent(resp)
	if err != nil {
		return Intent{}, err
	}

	c.config.Logger.Info("classified intent",
		"domains", intent.Domains,
		"confidence", intent.Confidence,
		"ambiguous", intent.Ambiguous,
		"page", page,
	)

	return intent, nil
}

// MinConfidence exposes the configured threshold so the caller can decide
// whether to widen selection on a low-confidence result.
func (c *Classifier) MinConfidence() float64 {
	return c.config.MinConfidence
}

func (c *Classifier) systemPrompt(page string) string {
	var sb strings.Builder
	sb.WriteString("You classify CRM user prompts into the domains whose tools are needed to answer them.\n\n")
	sb.WriteString("Available domains and their tools:\n\n")
	sb.WriteString(c.catalog)
	if page != "" {
		fmt.Fprintf(&sb, "\nCurrent CRM page: %s. Prefer that domain when the prompt is page-local.\n", page)
	}
	sb.WriteString("\nPick the smallest set of domains that covers the prompt. If the prompt is vague or could plausibly span many domains, set ambiguous=true and include every plausible domain. Always call classify_intent.")
	return sb.String()
}

func buildCatalog(reg *registry.Registry) string {
	byDomain := map[registry.Domain][]*registry.Tool{}
	for _, t := range reg.All() {
		byDomain[t.Domain] = append(byDomain[t.Domain], t)
	}

	domains := make([]string, 0, len(byDomain))
	for d := range byDomain {
		domains = append(domains, string(d))
	}
	sort.Strings(domains)

	var sb strings.Builder
	for _, d := range domains {
		tools := byDomain[registry.Domain(d)]
		sort.Slice(tools, func(i, j int) bool { return tools[i].Name < tools[j].Name })

		fmt.Fprintf(&sb, "- %s:\n", d)
		for _, t := range tools {
			fmt.Fprintf(&sb, "    %s — %s\n", t.Name, firstSentence(t.Description))
		}
	}
	return sb.String()
}

// firstSentence keeps the catalog compact: one sentence per tool is enough
// signal for classification, and saves a lot of tokens on the first pass.
func firstSentence(s string) string {
	if idx := strings.Index(s, ". "); idx > 0 && idx < 180 {
		return s[:idx+1]
	}
	if len(s) > 200 {
		return s[:197] + "..."
	}
	return s
}

func parseIntent(resp *anthropic.MessageResponse) (Intent, error) {
	if resp == nil {
		return Intent{}, fmt.Errorf("classifier: nil response")
	}
	for _, block := range resp.Content {
		if block.ToolUse == nil || block.ToolUse.Name != ToolName {
			continue
		}

		raw, err := json.Marshal(block.ToolUse.Input)
		if err != nil {
			return Intent{}, fmt.Errorf("classifier: marshal input: %w", err)
		}

		var out struct {
			Domains    []string `json:"domains"`
			Confidence float64  `json:"confidence"`
			Ambiguous  bool     `json:"ambiguous"`
			Reasoning  string   `json:"reasoning"`
		}
		if err := json.Unmarshal(raw, &out); err != nil {
			return Intent{}, fmt.Errorf("classifier: unmarshal input: %w", err)
		}

		doms := make([]registry.Domain, 0, len(out.Domains))
		for _, s := range out.Domains {
			doms = append(doms, registry.Domain(s))
		}
		return Intent{
			Domains:    doms,
			Confidence: out.Confidence,
			Ambiguous:  out.Ambiguous,
			Reasoning:  out.Reasoning,
		}, nil
	}
	return Intent{}, fmt.Errorf("classifier: no classify_intent tool_use in response")
}
