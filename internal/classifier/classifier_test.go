package classifier

import (
	"context"
	"testing"

	"github.com/pedroosz/toolmanager/internal/anthropic"
	"github.com/pedroosz/toolmanager/internal/registry"
)

func newTestClassifier() (*Classifier, *anthropic.MockClient) {
	mock := anthropic.NewMockClient()
	c := New(mock, registry.NewWithDefaults(), Config{})
	return c, mock
}

func TestClassifyForcesToolChoice(t *testing.T) {
	c, mock := newTestClassifier()

	mock.ClassifyResponses = []anthropic.MockResponse{
		{Response: anthropic.MockClassifyResponse([]string{"contacts"}, 0.95, false)},
	}

	_, err := c.Classify(context.Background(), "How many contacts do I have?", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.Requests) != 1 {
		t.Fatalf("expected 1 request, got %d", len(mock.Requests))
	}
	req := mock.Requests[0]

	if req.ToolChoice == nil {
		t.Fatal("expected tool_choice to be set")
	}
	if req.ToolChoice.Type != "tool" || req.ToolChoice.Name != ToolName {
		t.Errorf("expected forced tool_choice on %q, got %+v", ToolName, req.ToolChoice)
	}
	if len(req.Tools) != 1 || req.Tools[0].Name != ToolName {
		t.Errorf("expected classifier call to carry only the classify_intent tool, got %d tools", len(req.Tools))
	}
}

func TestClassifyParsesDomains(t *testing.T) {
	c, mock := newTestClassifier()

	mock.ClassifyResponses = []anthropic.MockResponse{
		{Response: anthropic.MockClassifyResponse(
			[]string{"properties", "lists", "tasks"}, 0.88, false,
		)},
	}

	intent, err := c.Classify(context.Background(),
		"Find properties in Miami, add them to a list, and create a task to review",
		"",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := map[registry.Domain]bool{}
	for _, d := range intent.Domains {
		got[d] = true
	}
	for _, want := range []registry.Domain{registry.DomainProperties, registry.DomainLists, registry.DomainTasks} {
		if !got[want] {
			t.Errorf("expected domain %q in intent, got %v", want, intent.Domains)
		}
	}
	if intent.Confidence != 0.88 {
		t.Errorf("expected confidence 0.88, got %v", intent.Confidence)
	}
	if intent.Ambiguous {
		t.Error("expected ambiguous=false")
	}
}

func TestClassifyAmbiguous(t *testing.T) {
	c, mock := newTestClassifier()

	mock.ClassifyResponses = []anthropic.MockResponse{
		{Response: anthropic.MockClassifyResponse(
			[]string{"properties", "contacts", "deals", "activities"}, 0.35, true,
		)},
	}

	intent, err := c.Classify(context.Background(),
		"Show me everything about 123 Main Street", "",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !intent.Ambiguous {
		t.Error("expected ambiguous=true for vague prompt")
	}
	if intent.Confidence >= c.MinConfidence() {
		t.Errorf("expected confidence %v to be below threshold %v", intent.Confidence, c.MinConfidence())
	}
	if len(intent.Domains) < 3 {
		t.Errorf("expected multiple plausible domains on ambiguous prompt, got %d", len(intent.Domains))
	}
}

func TestClassifyRejectsEmptyPrompt(t *testing.T) {
	c, _ := newTestClassifier()
	if _, err := c.Classify(context.Background(), "   ", ""); err == nil {
		t.Error("expected error for empty prompt")
	}
}

func TestClassifyErrorsWhenResponseMissingToolUse(t *testing.T) {
	c, mock := newTestClassifier()

	mock.ClassifyResponses = []anthropic.MockResponse{
		{Response: &anthropic.MessageResponse{
			Content: []anthropic.ContentBlock{{Type: "text", Text: "sorry, can't"}},
		}},
	}

	if _, err := c.Classify(context.Background(), "anything", ""); err == nil {
		t.Error("expected error when response has no classify_intent tool_use")
	}
}

func TestClassifyPassesPageInSystemPrompt(t *testing.T) {
	c, mock := newTestClassifier()

	mock.ClassifyResponses = []anthropic.MockResponse{
		{Response: anthropic.MockClassifyResponse([]string{"contacts"}, 0.9, false)},
	}

	_, err := c.Classify(context.Background(), "show me the investor ones", "contacts")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	sys := mock.Requests[0].System
	if sys == "" {
		t.Fatal("expected system prompt to be set")
	}
	if !contains(sys, "contacts") {
		t.Error("expected page to appear in system prompt")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && indexOf(s, sub) >= 0
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
