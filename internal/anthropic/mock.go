package anthropic

import "context"

// MockClient simulates the Anthropic Messages API for testing.
// It records requests and returns pre-configured responses.
type MockClient struct {
	// Requests records every request sent to CreateMessage.
	Requests []MessageRequest

	// TokenCountRequests records every request sent to CountTokens.
	TokenCountRequests []MessageRequest

	// Responses is a queue of responses to return. Each call to CreateMessage
	// pops the first response. If empty, a default response is returned.
	Responses []MockResponse

	// TokenCountOverride, if set, is returned by CountTokens instead of estimating.
	TokenCountOverride *TokenCount
}

// MockResponse pairs a response with an optional error.
type MockResponse struct {
	Response *MessageResponse
	Err      error
}

// NewMockClient creates a MockClient with no pre-configured responses.
func NewMockClient() *MockClient {
	return &MockClient{}
}

// CreateMessage records the request and returns the next queued response.
func (m *MockClient) CreateMessage(_ context.Context, req MessageRequest) (*MessageResponse, error) {
	m.Requests = append(m.Requests, req)

	if len(m.Responses) > 0 {
		resp := m.Responses[0]
		m.Responses = m.Responses[1:]
		return resp.Response, resp.Err
	}

	return m.defaultResponse(), nil
}

// CountTokens records the request and returns a token count.
// If TokenCountOverride is set, it returns that. Otherwise, it estimates
// based on the number of tools in the request (simulating realistic counts).
func (m *MockClient) CountTokens(_ context.Context, req MessageRequest) (*TokenCount, error) {
	m.TokenCountRequests = append(m.TokenCountRequests, req)

	if m.TokenCountOverride != nil {
		return m.TokenCountOverride, nil
	}

	// Simulate: ~100 tokens per non-deferred tool, ~0 for deferred.
	tokens := 0
	for _, tool := range req.Tools {
		if !tool.DeferLoading {
			tokens += 100
		}
	}
	// Add base tokens for messages and system prompt.
	tokens += 200

	return &TokenCount{InputTokens: tokens}, nil
}

func (m *MockClient) defaultResponse() *MessageResponse {
	return &MessageResponse{
		ID:         "msg_mock_001",
		Type:       "message",
		Role:       "assistant",
		Model:      "claude-sonnet-4-6-20250514",
		StopReason: "end_turn",
		Content: []ContentBlock{
			{Type: "text", Text: "I'll help you with that."},
		},
		Usage: Usage{
			InputTokens:  500,
			OutputTokens: 50,
		},
	}
}

// MockToolSearchResponse creates a response that simulates the model using
// tool search and then calling a discovered tool.
func MockToolSearchResponse(searchQuery string, discoveredTools []string, toolToCall string, toolInput map[string]any) *MessageResponse {
	content := []ContentBlock{
		{
			Type: "server_tool_use",
			ServerToolUse: &ServerToolUseBlock{
				ID:   "srvtoolu_mock_001",
				Name: "tool_search_tool_bm25",
				Input: map[string]any{
					"query": searchQuery,
				},
			},
		},
		{
			Type: "tool_search_tool_result",
			ToolSearchResult: &ToolSearchResultBlock{
				ToolUseID: "srvtoolu_mock_001",
			},
		},
	}

	// Add tool references for discovered tools.
	for _, name := range discoveredTools {
		content[1].ToolSearchResult.ToolReferences = append(
			content[1].ToolSearchResult.ToolReferences,
			ToolReferenceBlock{ToolName: name},
		)
	}

	// If the model calls a tool after discovery, add that block.
	if toolToCall != "" {
		content = append(content, ContentBlock{
			Type: "tool_use",
			ToolUse: &ToolUseBlock{
				ID:    "toolu_mock_001",
				Name:  toolToCall,
				Input: toolInput,
			},
		})
	}

	return &MessageResponse{
		ID:         "msg_mock_search",
		Type:       "message",
		Role:       "assistant",
		Model:      "claude-sonnet-4-6-20250514",
		StopReason: "tool_use",
		Content:    content,
		Usage: Usage{
			InputTokens:  800,
			OutputTokens: 100,
		},
	}
}

// MockDirectToolResponse creates a response where the model calls a
// non-deferred tool directly without needing tool search.
func MockDirectToolResponse(toolName string, toolInput map[string]any) *MessageResponse {
	return &MessageResponse{
		ID:         "msg_mock_direct",
		Type:       "message",
		Role:       "assistant",
		Model:      "claude-sonnet-4-6-20250514",
		StopReason: "tool_use",
		Content: []ContentBlock{
			{
				Type: "tool_use",
				ToolUse: &ToolUseBlock{
					ID:    "toolu_mock_001",
					Name:  toolName,
					Input: toolInput,
				},
			},
		},
		Usage: Usage{
			InputTokens:  600,
			OutputTokens: 80,
		},
	}
}
