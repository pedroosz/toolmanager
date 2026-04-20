package toolmanager

import (
	"context"
	"testing"

	"github.com/pedroosz/toolmanager/internal/anthropic"
	"github.com/pedroosz/toolmanager/internal/registry"
)

func newTestManager() (*Manager, *anthropic.MockClient) {
	mock := anthropic.NewMockClient()
	mgr := NewManager(mock, Config{})
	return mgr, mock
}

// --- Scenario: Narrow (few tools) ---

func TestNarrowQuery(t *testing.T) {
	mgr, mock := newTestManager()

	mock.ClassifyResponses = []anthropic.MockResponse{
		{Response: anthropic.MockClassifyResponse([]string{"contacts"}, 0.95, false)},
	}
	mock.Responses = []anthropic.MockResponse{
		{Response: anthropic.MockDirectToolResponse("contacts_count", map[string]any{})},
	}

	resp, err := mgr.HandleRequest(context.Background(), Request{
		UserMessage: "How many contacts do I have?",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Two calls: classifier + execution.
	if len(mock.Requests) != 2 {
		t.Fatalf("expected 2 API calls (classify + execute), got %d", len(mock.Requests))
	}

	// The classifier call must use forced tool_choice.
	if mock.Requests[0].ToolChoice == nil || mock.Requests[0].ToolChoice.Name != "classify_intent" {
		t.Error("first call should be the forced classifier call")
	}

	// The execution call should carry only contact + essentials (~14 tools),
	// not all 65. No tool_search tool, no defer flags.
	execReq := mock.Requests[1]
	if execReq.ToolChoice != nil {
		t.Error("execution call should not force a tool_choice")
	}
	if len(execReq.Tools) >= 30 {
		t.Errorf("execution call should have narrowed tools, got %d", len(execReq.Tools))
	}
	for _, tl := range execReq.Tools {
		if tl.DeferLoading {
			t.Error("intent-decomp flow should never mark tools as deferred")
		}
		if tl.Type != "" {
			t.Errorf("execution call should not include server tools, got type=%q", tl.Type)
		}
	}

	// Registry tools not in the intent should be dropped entirely.
	names := toolNameSet(execReq.Tools)
	if !names["contacts_count"] {
		t.Error("expected contacts_count in execution call")
	}
	if names["get_deals"] || names["send_email"] {
		t.Error("tools from unrelated domains should be dropped")
	}

	if resp.ToolStats.DroppedCount == 0 {
		t.Error("expected some tools to be dropped for a narrow intent")
	}
}

// --- Scenario: Cross-domain ---

func TestCrossDomainQuery(t *testing.T) {
	mgr, mock := newTestManager()

	mock.ClassifyResponses = []anthropic.MockResponse{
		{Response: anthropic.MockClassifyResponse(
			[]string{"properties", "lists", "tasks"}, 0.9, false,
		)},
	}
	mock.Responses = []anthropic.MockResponse{
		{Response: anthropic.MockDirectToolResponse(
			"search_properties", map[string]any{"city": "Miami"},
		)},
	}

	resp, err := mgr.HandleRequest(context.Background(), Request{
		UserMessage: "Find all properties in Miami, add them to a new list, and create a task to review them",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	names := toolNameSet(mock.Requests[1].Tools)
	for _, want := range []string{"search_properties", "create_list", "add_properties_to_list", "create_task"} {
		if !names[want] {
			t.Errorf("expected %q in cross-domain execution call", want)
		}
	}
	if names["send_email"] || names["get_contact"] {
		t.Error("unrelated-domain tools should not be in execution call")
	}

	if len(resp.ToolStats.ClassifiedDomains) != 3 {
		t.Errorf("expected 3 classified domains, got %v", resp.ToolStats.ClassifiedDomains)
	}
}

// --- Scenario: Ambiguous ---

func TestAmbiguousQueryWidens(t *testing.T) {
	mgr, mock := newTestManager()

	mock.ClassifyResponses = []anthropic.MockResponse{
		{Response: anthropic.MockClassifyResponse(
			[]string{"properties", "contacts", "deals", "activities"}, 0.3, true,
		)},
	}
	mock.Responses = []anthropic.MockResponse{
		{Response: anthropic.MockDirectToolResponse(
			"get_property", map[string]any{"property_id": "123_main_st"},
		)},
	}

	resp, err := mgr.HandleRequest(context.Background(), Request{
		UserMessage: "Show me everything about 123 Main Street",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Ambiguous → the selector widens to all 65 tools. This is the
	// correctness-over-efficiency fallback: better to pay for a full payload
	// than to miss the right tool on a vague prompt.
	if len(mock.Requests[1].Tools) != 65 {
		t.Errorf("expected all 65 tools on ambiguous query, got %d", len(mock.Requests[1].Tools))
	}
	if !resp.ToolStats.ClassifierAmbiguous {
		t.Error("expected stats to report ambiguous classification")
	}
}

// --- Scenario: Low confidence triggers widening ---

func TestLowConfidenceWidens(t *testing.T) {
	mgr, mock := newTestManager()

	// Classifier reports a specific domain but with sub-threshold confidence.
	mock.ClassifyResponses = []anthropic.MockResponse{
		{Response: anthropic.MockClassifyResponse([]string{"contacts"}, 0.2, false)},
	}
	mock.Responses = []anthropic.MockResponse{
		{Response: anthropic.MockDirectToolResponse("contacts_count", map[string]any{})},
	}

	resp, err := mgr.HandleRequest(context.Background(), Request{
		UserMessage: "hm maybe contacts?",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !resp.ToolStats.ClassifierAmbiguous {
		t.Error("low-confidence classification should be flagged ambiguous")
	}
	if len(mock.Requests[1].Tools) != 65 {
		t.Errorf("expected widening to all 65 tools on low confidence, got %d", len(mock.Requests[1].Tools))
	}
}

// --- Scenario: Multi-turn with prior domains ---

func TestMultiTurnUnionsPriorDomains(t *testing.T) {
	mgr, mock := newTestManager()

	// Turn 1: contacts.
	mock.ClassifyResponses = []anthropic.MockResponse{
		{Response: anthropic.MockClassifyResponse([]string{"contacts"}, 0.95, false)},
	}
	mock.Responses = []anthropic.MockResponse{
		{Response: anthropic.MockDirectToolResponse(
			"search_contacts", map[string]any{"query": "Miami"},
		)},
	}

	resp1, err := mgr.HandleRequest(context.Background(), Request{
		UserMessage: "Find contacts in Miami",
	})
	if err != nil {
		t.Fatalf("turn 1 error: %v", err)
	}

	// Turn 2: emails, carrying the prior contact domain.
	mock.ClassifyResponses = []anthropic.MockResponse{
		{Response: anthropic.MockClassifyResponse([]string{"emails"}, 0.9, false)},
	}
	mock.Responses = []anthropic.MockResponse{
		{Response: anthropic.MockDirectToolResponse(
			"send_email", map[string]any{"subject": "New listing"},
		)},
	}

	resp2, err := mgr.HandleRequest(context.Background(), Request{
		UserMessage: "Now email all of them about the new listing",
		ConversationHistory: []anthropic.Message{
			{Role: "user", Content: []anthropic.ContentBlock{{Type: "text", Text: "Find contacts in Miami"}}},
			{Role: "assistant", Content: resp1.Message.Content},
		},
		PriorDomains: resp1.Intent.Domains,
	})
	if err != nil {
		t.Fatalf("turn 2 error: %v", err)
	}

	// Turn 2 must see both contact and email tools.
	// (mock.Requests is cumulative: [classify1, exec1, classify2, exec2])
	turn2Exec := mock.Requests[3]
	names := toolNameSet(turn2Exec.Tools)
	if !names["send_email"] {
		t.Error("turn 2 execution must include email tools from current classification")
	}
	if !names["search_contacts"] {
		t.Error("turn 2 execution must include contact tools carried over from PriorDomains")
	}

	// The stats should reflect the union.
	gotDomains := map[registry.Domain]bool{}
	for _, d := range resp2.ToolStats.ClassifiedDomains {
		gotDomains[d] = true
	}
	if !gotDomains[registry.DomainEmails] || !gotDomains[registry.DomainContacts] {
		t.Errorf("turn 2 domains should union emails + contacts, got %v", resp2.ToolStats.ClassifiedDomains)
	}
}

// --- Scenario: Page context unions with intent ---

func TestPageContextUnionsWithIntent(t *testing.T) {
	mgr, mock := newTestManager()

	mock.ClassifyResponses = []anthropic.MockResponse{
		{Response: anthropic.MockClassifyResponse([]string{"emails"}, 0.95, false)},
	}
	mock.Responses = []anthropic.MockResponse{
		{Response: anthropic.MockDirectToolResponse("send_email", map[string]any{})},
	}

	_, err := mgr.HandleRequest(context.Background(), Request{
		UserMessage: "email the tagged ones about the new listing",
		Page:        "contacts",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	names := toolNameSet(mock.Requests[1].Tools)
	if !names["send_email"] {
		t.Error("expected email tools from intent")
	}
	if !names["search_contacts"] {
		t.Error("expected contact tools from page")
	}
}

// --- Stats / config plumbing ---

func TestToolStatsPopulated(t *testing.T) {
	mgr, mock := newTestManager()

	mock.ClassifyResponses = []anthropic.MockResponse{
		{Response: anthropic.MockClassifyResponse([]string{"deals"}, 0.9, false)},
	}

	resp, err := mgr.HandleRequest(context.Background(), Request{
		UserMessage: "show me my deals",
		Page:        "deals",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	stats := resp.ToolStats
	if stats.Page != "deals" {
		t.Errorf("expected page %q, got %q", "deals", stats.Page)
	}
	if stats.TokenBudget <= 0 {
		t.Error("expected positive token budget")
	}
	if stats.NonDeferredCount == 0 {
		t.Error("expected at least some tools in non-deferred count")
	}
	if stats.ClassifierConfidence != 0.9 {
		t.Errorf("expected classifier confidence 0.9, got %v", stats.ClassifierConfidence)
	}
	if len(stats.ClassifiedDomains) == 0 {
		t.Error("expected classified domains in stats")
	}
}

func TestRequestModelAndTokens(t *testing.T) {
	mock := anthropic.NewMockClient()
	mgr := NewManager(mock, Config{
		Model:     "claude-sonnet-4-6-20250514",
		MaxTokens: 8192,
	})

	mock.ClassifyResponses = []anthropic.MockResponse{
		{Response: anthropic.MockClassifyResponse([]string{"contacts"}, 0.9, false)},
	}

	_, err := mgr.HandleRequest(context.Background(), Request{UserMessage: "test"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	execReq := mock.Requests[1]
	if execReq.Model != "claude-sonnet-4-6-20250514" {
		t.Errorf("expected model claude-sonnet-4-6-20250514 on execution call, got %q", execReq.Model)
	}
	if execReq.MaxTokens != 8192 {
		t.Errorf("expected max_tokens 8192 on execution call, got %d", execReq.MaxTokens)
	}
}

func TestSystemPromptOnlyOnExecutionCall(t *testing.T) {
	mock := anthropic.NewMockClient()
	mgr := NewManager(mock, Config{})

	mock.ClassifyResponses = []anthropic.MockResponse{
		{Response: anthropic.MockClassifyResponse([]string{"contacts"}, 0.9, false)},
	}

	_, err := mgr.HandleRequest(context.Background(), Request{
		UserMessage:  "test",
		SystemPrompt: "You are a CRM assistant.",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Classifier has its own domain-catalog system prompt; user's system
	// prompt must not leak there (different job) and must appear on exec.
	if mock.Requests[0].System == "You are a CRM assistant." {
		t.Error("user system prompt should not override the classifier's system prompt")
	}
	if mock.Requests[1].System != "You are a CRM assistant." {
		t.Error("user system prompt must be included on the execution call")
	}
}

// --- Exact token counting ---

func TestExactTokenCounting(t *testing.T) {
	mock := anthropic.NewMockClient()
	mgr := NewManager(mock, Config{UseExactTokenCount: true})

	mock.ClassifyResponses = []anthropic.MockResponse{
		{Response: anthropic.MockClassifyResponse([]string{"contacts"}, 0.9, false)},
	}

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
	if len(mock.TokenCountRequests) == 0 {
		t.Error("expected CountTokens to be called")
	}
}

// --- Helpers ---

func toolNameSet(tools []anthropic.Tool) map[string]bool {
	m := make(map[string]bool, len(tools))
	for _, t := range tools {
		m[t.Name] = true
	}
	return m
}
