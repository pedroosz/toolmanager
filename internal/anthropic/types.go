package anthropic

// MessageRequest represents a request to the Anthropic Messages API.
type MessageRequest struct {
	Model      string      `json:"model"`
	MaxTokens  int         `json:"max_tokens"`
	System     string      `json:"system,omitempty"`
	Messages   []Message   `json:"messages"`
	Tools      []Tool      `json:"tools"`
	ToolChoice *ToolChoice `json:"tool_choice,omitempty"`
}

// ToolChoice controls whether and how the model calls tools.
// Type is one of "auto", "any", "tool", or "none". When Type == "tool",
// Name must be set to the tool the model is forced to call — this is how
// the classifier gets structured JSON output.
type ToolChoice struct {
	Type string `json:"type"`
	Name string `json:"name,omitempty"`
}

// Message represents a single message in the conversation.
type Message struct {
	Role    string         `json:"role"`
	Content []ContentBlock `json:"content"`
}

// ContentBlock is a polymorphic block within a message.
// Only one of Text, ToolUse, ToolResult, ServerToolUse, or ToolSearchResult will be set.
type ContentBlock struct {
	Type string `json:"type"`

	// type: "text"
	Text string `json:"text,omitempty"`

	// type: "tool_use"
	ToolUse *ToolUseBlock `json:"-"`

	// type: "tool_result"
	ToolResult *ToolResultBlock `json:"-"`

	// type: "server_tool_use" (tool search)
	ServerToolUse *ServerToolUseBlock `json:"-"`

	// type: "tool_search_tool_result"
	ToolSearchResult *ToolSearchResultBlock `json:"-"`

	// type: "tool_reference"
	ToolReference *ToolReferenceBlock `json:"-"`
}

// ToolUseBlock represents the model invoking a tool.
type ToolUseBlock struct {
	ID    string         `json:"id"`
	Name  string         `json:"name"`
	Input map[string]any `json:"input"`
}

// ToolResultBlock represents the result of a tool invocation.
type ToolResultBlock struct {
	ToolUseID string `json:"tool_use_id"`
	Content   string `json:"content"`
	IsError   bool   `json:"is_error,omitempty"`
}

// ServerToolUseBlock represents the model using a server-side tool (e.g., tool search).
type ServerToolUseBlock struct {
	ID    string         `json:"id"`
	Name  string         `json:"name"`
	Input map[string]any `json:"input"`
}

// ToolSearchResultBlock is returned by the API after a tool search.
type ToolSearchResultBlock struct {
	ToolUseID      string           `json:"tool_use_id"`
	ToolReferences []ToolReferenceBlock `json:"tool_references"`
}

// ToolReferenceBlock references a discovered tool that gets expanded into a full definition.
type ToolReferenceBlock struct {
	ToolName string `json:"tool_name"`
}

// Tool is a tool definition sent in the API request.
type Tool struct {
	// Type is set for built-in tools like tool_search_tool_bm25_20251119.
	// For custom tools, leave empty.
	Type string `json:"type,omitempty"`

	Name        string `json:"name"`
	Description string `json:"description,omitempty"`

	// InputSchema is the JSON Schema for the tool's parameters.
	// Nil for built-in tools (e.g., tool search).
	InputSchema *InputSchema `json:"input_schema,omitempty"`

	// DeferLoading marks the tool for lazy loading via tool search.
	DeferLoading bool `json:"defer_loading,omitempty"`
}

// InputSchema defines the JSON Schema for tool parameters.
type InputSchema struct {
	Type       string              `json:"type"`
	Properties map[string]Property `json:"properties,omitempty"`
	Required   []string            `json:"required,omitempty"`
}

// Property defines a single property within a tool's input schema.
type Property struct {
	Type        string     `json:"type"`
	Description string     `json:"description,omitempty"`
	Enum        []string   `json:"enum,omitempty"`
	Items       *Property  `json:"items,omitempty"`
	Properties  map[string]Property `json:"properties,omitempty"`
	Default     any        `json:"default,omitempty"`
}

// MessageResponse represents the API response.
type MessageResponse struct {
	ID        string         `json:"id"`
	Type      string         `json:"type"`
	Role      string         `json:"role"`
	Content   []ContentBlock `json:"content"`
	Model     string         `json:"model"`
	StopReason string        `json:"stop_reason"`
	Usage     Usage          `json:"usage"`
}

// Usage tracks token consumption for a request.
type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens,omitempty"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens,omitempty"`
}
