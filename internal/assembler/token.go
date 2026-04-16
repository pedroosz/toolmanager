package assembler

import (
	"encoding/json"

	"github.com/pedroosz/toolmanager/internal/anthropic"
	"github.com/pedroosz/toolmanager/internal/registry"
)

// Approximate ratio of characters to tokens for JSON schema content.
// Tool definitions are structured JSON — ~4 characters per token is a
// reasonable estimate for English text mixed with JSON keys.
const charsPerToken = 4

// EstimateToolTokens returns an approximate token count for a single tool
// when serialized as a tool definition in the API request.
func EstimateToolTokens(t *registry.Tool) int {
	apiTool := anthropic.Tool{
		Name:        t.Name,
		Description: t.Description,
		InputSchema: t.InputSchema,
	}
	data, err := json.Marshal(apiTool)
	if err != nil {
		// Fallback: name + description length as rough estimate.
		return (len(t.Name) + len(t.Description)) / charsPerToken
	}
	return len(data) / charsPerToken
}

// EstimateToolSetTokens returns the total approximate token count for a set of tools.
func EstimateToolSetTokens(tools []*registry.Tool) int {
	total := 0
	for _, t := range tools {
		total += EstimateToolTokens(t)
	}
	return total
}
