package toolmanager

import (
	"context"
	"testing"

	"github.com/pedroosz/toolmanager/internal/anthropic"
)

func newTestManager() (*Manager, *anthropic.MockClient) {
	mock := anthropic.NewMockClient()
	mgr := NewManager(mock, Config{})
	return mgr, mock
}

// --- Scenario: Narrow (few tools) ---

func TestNarrowQuery(t *testing.T) {
	mgr, mock := newTestManager()

	// Simulate: model searches for "contacts_count" and calls it.
	mock.Responses = []anthropic.MockResponse{
		{Response: anthropic.MockToolSearchResponse(
			"contacts count",
			[]string{"contacts_count"},
			"contacts_count",
			map[string]any{},
		)},
	}

	resp, err := mgr.HandleRequest(context.Background(), Request{
		UserMessage: "How many contacts do I have?",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify the request was sent with all tools.
	req := mock.Requests[0]
	if len(req.Tools) != 66 { // 65 CRM + 1 search
		t.Errorf("expected 66 tools in request, got %d", len(req.Tools))
	}

	// With no page context, only 2 non-deferred tools.
	if resp.ToolStats.NonDeferredCount != 2 {
		t.Errorf("expected 2 non-deferred tools, got %d", resp.ToolStats.NonDeferredCount)
	}

	// Verify the model's response contains a tool use for contacts_count.
	foundToolUse := false
	for _, block := range resp.Message.Content {
		if block.ToolUse != nil && block.ToolUse.Name == "contacts_count" {
			foundToolUse = true
		}
	}
	if !foundToolUse {
		t.Error("expected model to call contacts_count")
	}
}

// --- Scenario: Cross-domain ---

func TestCrossDomainQuery(t *testing.T) {
	mgr, mock := newTestManager()

	mock.Responses = []anthropic.MockResponse{
		{Response: anthropic.MockToolSearchResponse(
			"properties list task",
			[]string{"search_properties", "create_list", "add_properties_to_list", "create_task"},
			"search_properties",
			map[string]any{"city": "Miami"},
		)},
	}

	resp, err := mgr.HandleRequest(context.Background(), Request{
		UserMessage: "Find all properties in Miami, add them to a new list, and create a task to review them",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify tool search discovered tools from multiple domains.
	searchResult := findToolSearchResult(resp.Message)
	if searchResult == nil {
		t.Fatal("expected tool search result in response")
	}

	discoveredNames := make(map[string]bool)
	for _, ref := range searchResult.ToolReferences {
		discoveredNames[ref.ToolName] = true
	}

	expected := []string{"search_properties", "create_list", "add_properties_to_list", "create_task"}
	for _, name := range expected {
		if !discoveredNames[name] {
			t.Errorf("expected %q in discovered tools", name)
		}
	}
}

// --- Scenario: Page-aware context ---

func TestPageAwareToolSelection(t *testing.T) {
	mgr, mock := newTestManager()

	// On the contacts page, model can directly use contact tools without search.
	mock.Responses = []anthropic.MockResponse{
		{Response: anthropic.MockDirectToolResponse(
			"search_contacts",
			map[string]any{"tag": "investor"},
		)},
	}

	resp, err := mgr.HandleRequest(context.Background(), Request{
		UserMessage: "Find contacts tagged investor",
		Page:        "contacts",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// On contacts page: 12 contacts + 7 contact_lists + 2 always = 21 non-deferred.
	if resp.ToolStats.NonDeferredCount != 21 {
		t.Errorf("expected 21 non-deferred on contacts page, got %d", resp.ToolStats.NonDeferredCount)
	}

	// Verify the request contains search_contacts as non-deferred.
	req := mock.Requests[0]
	for _, tool := range req.Tools {
		if tool.Name == "search_contacts" && tool.DeferLoading {
			t.Error("search_contacts should be non-deferred on contacts page")
		}
	}
}

// --- Scenario: Multi-turn ---

func TestMultiTurnConversation(t *testing.T) {
	mgr, mock := newTestManager()

	// Turn 1: Find contacts.
	mock.Responses = []anthropic.MockResponse{
		{Response: anthropic.MockToolSearchResponse(
			"contacts search",
			[]string{"search_contacts"},
			"search_contacts",
			map[string]any{"query": "Miami"},
		)},
	}

	resp1, err := mgr.HandleRequest(context.Background(), Request{
		UserMessage: "Find contacts in Miami",
	})
	if err != nil {
		t.Fatalf("turn 1 error: %v", err)
	}
	if resp1.Message.StopReason != "tool_use" {
		t.Errorf("turn 1: expected stop_reason tool_use, got %q", resp1.Message.StopReason)
	}

	// Turn 2: Email them — builds on conversation history.
	mock.Responses = []anthropic.MockResponse{
		{Response: anthropic.MockToolSearchResponse(
			"email send",
			[]string{"send_email", "get_email_templates"},
			"send_email",
			map[string]any{
				"to":      []any{"contact_1", "contact_2"},
				"subject": "New listing in Miami",
			},
		)},
	}

	resp2, err := mgr.HandleRequest(context.Background(), Request{
		UserMessage: "Now email all of them about the new listing",
		ConversationHistory: []anthropic.Message{
			{Role: "user", Content: []anthropic.ContentBlock{{Type: "text", Text: "Find contacts in Miami"}}},
			{Role: "assistant", Content: resp1.Message.Content},
		},
	})
	if err != nil {
		t.Fatalf("turn 2 error: %v", err)
	}

	// Turn 2 should discover email tools.
	searchResult := findToolSearchResult(resp2.Message)
	if searchResult == nil {
		t.Fatal("turn 2: expected tool search result")
	}

	discoveredNames := make(map[string]bool)
	for _, ref := range searchResult.ToolReferences {
		discoveredNames[ref.ToolName] = true
	}

	if !discoveredNames["send_email"] {
		t.Error("turn 2: expected send_email in discovered tools")
	}
}

// --- Scenario: Ambiguous query ---

func TestAmbiguousQuery(t *testing.T) {
	mgr, mock := newTestManager()

	mock.Responses = []anthropic.MockResponse{
		{Response: anthropic.MockToolSearchResponse(
			"property contact deals activities",
			[]string{"get_property", "get_contact", "get_deals", "get_activities"},
			"get_property",
			map[string]any{"property_id": "123_main_st"},
		)},
	}

	resp, err := mgr.HandleRequest(context.Background(), Request{
		UserMessage: "Show me everything about 123 Main Street",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	searchResult := findToolSearchResult(resp.Message)
	if searchResult == nil {
		t.Fatal("expected tool search result for ambiguous query")
	}

	// Ambiguous query should discover tools from multiple domains.
	if len(searchResult.ToolReferences) < 3 {
		t.Errorf("expected at least 3 discovered tools for ambiguous query, got %d",
			len(searchResult.ToolReferences))
	}
}

// --- Metadata and stats ---

func TestToolStatsPopulated(t *testing.T) {
	mgr, _ := newTestManager()

	resp, err := mgr.HandleRequest(context.Background(), Request{
		UserMessage: "Hello",
		Page:        "deals",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	stats := resp.ToolStats
	if stats.Page != "deals" {
		t.Errorf("expected page %q, got %q", "deals", stats.Page)
	}
	if stats.SearchVariant == "" {
		t.Error("expected search variant to be set")
	}
	if stats.TokenBudget <= 0 {
		t.Error("expected positive token budget")
	}
	if stats.NonDeferredCount+stats.DeferredCount != 65 {
		t.Errorf("expected 65 total tools, got %d", stats.NonDeferredCount+stats.DeferredCount)
	}
}

func TestRequestModelAndTokens(t *testing.T) {
	mock := anthropic.NewMockClient()
	mgr := NewManager(mock, Config{
		Model:     "claude-sonnet-4-6-20250514",
		MaxTokens: 8192,
	})

	_, err := mgr.HandleRequest(context.Background(), Request{
		UserMessage: "test",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	req := mock.Requests[0]
	if req.Model != "claude-sonnet-4-6-20250514" {
		t.Errorf("expected model claude-sonnet-4-6-20250514, got %q", req.Model)
	}
	if req.MaxTokens != 8192 {
		t.Errorf("expected max_tokens 8192, got %d", req.MaxTokens)
	}
}

func TestSystemPromptIncluded(t *testing.T) {
	mock := anthropic.NewMockClient()
	mgr := NewManager(mock, Config{})

	_, err := mgr.HandleRequest(context.Background(), Request{
		UserMessage:  "test",
		SystemPrompt: "You are a CRM assistant.",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.Requests[0].System != "You are a CRM assistant." {
		t.Error("expected system prompt to be included in request")
	}
}

// --- Exact token counting ---

func TestExactTokenCounting(t *testing.T) {
	mock := anthropic.NewMockClient()
	mgr := NewManager(mock, Config{
		UseExactTokenCount: true,
	})

	resp, err := mgr.HandleRequest(context.Background(), Request{
		UserMessage: "Hello",
		Page:        "contacts",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !resp.ToolStats.TokenCountExact {
		t.Error("expected TokenCountExact to be true")
	}

	// CountTokens should have been called at least once.
	if len(mock.TokenCountRequests) == 0 {
		t.Error("expected CountTokens to be called")
	}
}

func TestHeuristicTokenCounting(t *testing.T) {
	mock := anthropic.NewMockClient()
	mgr := NewManager(mock, Config{
		UseExactTokenCount: false,
	})

	resp, err := mgr.HandleRequest(context.Background(), Request{
		UserMessage: "Hello",
		Page:        "contacts",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.ToolStats.TokenCountExact {
		t.Error("expected TokenCountExact to be false with heuristic")
	}

	// CountTokens should NOT have been called.
	if len(mock.TokenCountRequests) != 0 {
		t.Error("CountTokens should not be called in heuristic mode")
	}
}

// --- Helpers ---

func findToolSearchResult(resp *anthropic.MessageResponse) *anthropic.ToolSearchResultBlock {
	for _, block := range resp.Content {
		if block.ToolSearchResult != nil {
			return block.ToolSearchResult
		}
	}
	return nil
}
