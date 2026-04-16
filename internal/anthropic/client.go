package anthropic

import "context"

// Client defines the interface for interacting with the Anthropic Messages API.
// Production implementations call the real API; tests use a mock.
type Client interface {
	CreateMessage(ctx context.Context, req MessageRequest) (*MessageResponse, error)

	// CountTokens returns the exact number of input tokens for a request
	// using the /v1/messages/count_tokens endpoint. This accepts the same
	// payload as CreateMessage (including tools) and returns precise counts.
	CountTokens(ctx context.Context, req MessageRequest) (*TokenCount, error)
}

// TokenCount is the response from the token counting endpoint.
type TokenCount struct {
	InputTokens int `json:"input_tokens"`
}
