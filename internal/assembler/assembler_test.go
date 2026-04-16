package assembler

import (
	"context"
	"testing"

	"github.com/pedroosz/toolmanager/internal/anthropic"
	"github.com/pedroosz/toolmanager/internal/registry"
	"github.com/pedroosz/toolmanager/internal/selector"
)

func defaultAssembler() *Assembler {
	return New(Config{})
}

func TestAssembleNoPage(t *testing.T) {
	reg := registry.NewWithDefaults()
	sel := selector.New(reg)
	asm := defaultAssembler()

	result := asm.Assemble(sel.Select(""))

	// First tool should always be the search tool.
	if result.Tools[0].Type != string(SearchBM25) {
		t.Errorf("expected first tool to be BM25 search, got type %q", result.Tools[0].Type)
	}

	// With no page: 2 non-deferred (meta) + 63 deferred + 1 search tool = 66.
	if len(result.Tools) != 66 {
		t.Errorf("expected 66 tools total, got %d", len(result.Tools))
	}

	if result.DeferredCount != 63 {
		t.Errorf("expected 63 deferred, got %d", result.DeferredCount)
	}
}

func TestAssembleWithPage(t *testing.T) {
	reg := registry.NewWithDefaults()
	sel := selector.New(reg)
	asm := defaultAssembler()

	result := asm.Assemble(sel.Select("contacts"))

	// Count non-deferred (not deferred, not the search tool).
	nonDeferredCount := 0
	for _, tool := range result.Tools {
		if tool.Type == "" && !tool.DeferLoading {
			nonDeferredCount++
		}
	}

	// Contacts page: 12 contacts + 7 contact_lists + 2 always-loaded = 21.
	if nonDeferredCount != 21 {
		t.Errorf("expected 21 non-deferred tools on contacts page, got %d", nonDeferredCount)
	}
}

func TestAssembleRegexVariant(t *testing.T) {
	asm := New(Config{SearchVariant: SearchRegex})
	reg := registry.NewWithDefaults()
	sel := selector.New(reg)

	result := asm.Assemble(sel.Select(""))

	if result.Tools[0].Type != string(SearchRegex) {
		t.Errorf("expected regex search tool, got %q", result.Tools[0].Type)
	}
	if result.Tools[0].Name != "tool_search_tool_regex" {
		t.Errorf("expected name tool_search_tool_regex, got %q", result.Tools[0].Name)
	}
}

func TestSearchToolNeverDeferred(t *testing.T) {
	asm := defaultAssembler()
	reg := registry.NewWithDefaults()
	sel := selector.New(reg)

	result := asm.Assemble(sel.Select("contacts"))

	searchTool := result.Tools[0]
	if searchTool.DeferLoading {
		t.Error("search tool must never be deferred")
	}
}

func TestDeferredToolsHaveFlag(t *testing.T) {
	asm := defaultAssembler()
	reg := registry.NewWithDefaults()
	sel := selector.New(reg)

	result := asm.Assemble(sel.Select(""))

	for _, tool := range result.Tools {
		if tool.Type != "" {
			continue // skip search tool
		}
		if tool.Name == "get_page_context" || tool.Name == "navigate_to" {
			if tool.DeferLoading {
				t.Errorf("always-loaded tool %q should not be deferred", tool.Name)
			}
		}
	}
}

func TestAllToolsPresent(t *testing.T) {
	asm := defaultAssembler()
	reg := registry.NewWithDefaults()
	sel := selector.New(reg)

	pages := []string{"", "contacts", "deals", "properties"}
	for _, page := range pages {
		result := asm.Assemble(sel.Select(page))
		// 65 CRM tools + 1 search tool = 66.
		if len(result.Tools) != 66 {
			t.Errorf("page %q: expected 66 total tools, got %d", page, len(result.Tools))
		}
	}
}

func TestTokenBudgetTrimming(t *testing.T) {
	// Use a context window that allows trimming but can still fit essential tools.
	asm := New(Config{
		ContextWindowTokens: 10_000,
		MaxToolBudgetRatio:  0.30, // 3000 token budget
	})

	reg := registry.NewWithDefaults()
	sel := selector.New(reg)

	// Contacts page would normally load ~21 non-deferred tools (~2100 tokens).
	// With a 3000 budget it fits. Use a tighter budget to force trimming.
	asmTight := New(Config{
		ContextWindowTokens: 5_000,
		MaxToolBudgetRatio:  0.30, // 1500 token budget
	})

	result := asmTight.Assemble(sel.Select("contacts"))

	if result.Trimmed == 0 {
		t.Error("expected some tools to be trimmed with a 1500 token budget")
	}

	// After trimming, non-deferred tokens should be at or under budget
	// (unless only essential tools remain, which may exceed budget).
	budget := int(5_000 * 0.30)
	essentialTokens := EstimateToolSetTokens(filterEssential(sel.Select("contacts").NonDeferred))
	if result.NonDeferredTokens > budget && result.NonDeferredTokens > essentialTokens {
		t.Errorf("non-deferred tokens %d exceeds budget %d and essential minimum %d",
			result.NonDeferredTokens, budget, essentialTokens)
	}

	// Total tools should still be 66 (65 CRM + 1 search).
	if len(result.Tools) != 66 {
		t.Errorf("trimming should not change total tool count, got %d", len(result.Tools))
	}

	// Verify the non-tight assembler doesn't trim.
	resultNoTrim := asm.Assemble(sel.Select("contacts"))
	if resultNoTrim.Trimmed != 0 {
		t.Errorf("expected no trimming with 3000 budget, got %d trimmed", resultNoTrim.Trimmed)
	}
}

func filterEssential(tools []*registry.Tool) []*registry.Tool {
	var out []*registry.Tool
	for _, t := range tools {
		if isEssential(t) {
			out = append(out, t)
		}
	}
	return out
}

func TestTokenEstimation(t *testing.T) {
	reg := registry.NewWithDefaults()
	tool := reg.Get("search_contacts")
	if tool == nil {
		t.Fatal("search_contacts not found")
	}

	tokens := EstimateToolTokens(tool)
	if tokens <= 0 {
		t.Error("expected positive token estimate")
	}

	// A tool with schema should be at least 20 tokens.
	if tokens < 20 {
		t.Errorf("expected at least 20 tokens for search_contacts, got %d", tokens)
	}
}

func TestEssentialToolsNeverTrimmed(t *testing.T) {
	// Extremely tight budget — even essential tools might barely fit.
	asm := New(Config{
		ContextWindowTokens: 100,
		MaxToolBudgetRatio:  0.30, // 30 token budget
	})

	reg := registry.NewWithDefaults()
	sel := selector.New(reg)

	result := asm.Assemble(sel.Select("contacts"))

	// Essential tools (meta/navigation) should still be non-deferred.
	names := make(map[string]bool)
	for _, tool := range result.Tools {
		if !tool.DeferLoading && tool.Type == "" {
			names[tool.Name] = true
		}
	}

	if !names["get_page_context"] {
		t.Error("get_page_context should never be trimmed")
	}
	if !names["navigate_to"] {
		t.Error("navigate_to should never be trimmed")
	}
}

func TestAssembleWithTokenCount(t *testing.T) {
	mock := anthropic.NewMockClient()

	// Override token count to return a high value that forces trimming.
	mock.TokenCountOverride = &anthropic.TokenCount{InputTokens: 5000}

	asm := New(Config{
		ContextWindowTokens: 10_000,
		MaxToolBudgetRatio:  0.30, // 3000 token budget
	})

	reg := registry.NewWithDefaults()
	sel := selector.New(reg)

	req := anthropic.MessageRequest{
		Model:     "claude-sonnet-4-6-20250514",
		MaxTokens: 4096,
		Messages: []anthropic.Message{
			{Role: "user", Content: []anthropic.ContentBlock{{Type: "text", Text: "test"}}},
		},
	}

	result := asm.AssembleWithTokenCount(context.Background(), mock, sel.Select("contacts"), req)

	// Should have used the API for token counting.
	if !result.TokenCountExact {
		t.Error("expected TokenCountExact to be true")
	}

	// With 5000 tokens per count and 3000 budget, trimming should happen.
	if result.Trimmed == 0 {
		t.Error("expected trimming with exact token count exceeding budget")
	}

	// Verify CountTokens was called.
	if len(mock.TokenCountRequests) == 0 {
		t.Error("expected CountTokens to be called")
	}
}

func TestAssembleWithTokenCountFallback(t *testing.T) {
	mock := anthropic.NewMockClient()
	// No override — mock returns estimated counts. This tests the normal path.

	asm := New(Config{
		ContextWindowTokens: 200_000,
		MaxToolBudgetRatio:  0.30,
	})

	reg := registry.NewWithDefaults()
	sel := selector.New(reg)

	req := anthropic.MessageRequest{
		Model:     "claude-sonnet-4-6-20250514",
		MaxTokens: 4096,
		Messages: []anthropic.Message{
			{Role: "user", Content: []anthropic.ContentBlock{{Type: "text", Text: "test"}}},
		},
	}

	result := asm.AssembleWithTokenCount(context.Background(), mock, sel.Select("contacts"), req)

	if !result.TokenCountExact {
		t.Error("expected TokenCountExact to be true even with mock")
	}

	// With a large budget and mock returning ~100 tokens per tool, no trimming.
	if result.Trimmed != 0 {
		t.Errorf("expected no trimming with large budget, got %d", result.Trimmed)
	}

	// All tools should be present.
	if len(result.Tools) != 66 {
		t.Errorf("expected 66 tools, got %d", len(result.Tools))
	}
}
