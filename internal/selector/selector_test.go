package selector

import (
	"testing"

	"github.com/pedroosz/toolmanager/internal/registry"
)

func newSelector() *Selector {
	return New(registry.NewWithDefaults())
}

func TestNoPageContext(t *testing.T) {
	s := newSelector()
	result := s.Select("")

	// With no page context, only always-loaded tools are non-deferred.
	if len(result.NonDeferred) != 2 {
		t.Errorf("expected 2 non-deferred tools (meta), got %d", len(result.NonDeferred))
	}

	names := toolNames(result.NonDeferred)
	if !names["get_page_context"] || !names["navigate_to"] {
		t.Error("expected get_page_context and navigate_to in non-deferred")
	}

	if len(result.Deferred) != 63 {
		t.Errorf("expected 63 deferred tools, got %d", len(result.Deferred))
	}
}

func TestContactsPage(t *testing.T) {
	s := newSelector()
	result := s.Select("contacts")

	names := toolNames(result.NonDeferred)

	// Should include contacts domain tools.
	contactTools := []string{
		"search_contacts", "get_contact", "contacts_count",
		"create_contact", "update_contact", "delete_contacts",
	}
	for _, name := range contactTools {
		if !names[name] {
			t.Errorf("expected %q in non-deferred for contacts page", name)
		}
	}

	// Should include contact lists domain tools.
	if !names["get_contact_lists"] {
		t.Error("expected get_contact_lists in non-deferred for contacts page")
	}

	// Should still include always-loaded tools.
	if !names["get_page_context"] {
		t.Error("expected get_page_context in non-deferred")
	}

	// Should NOT include unrelated domain tools.
	if names["get_deals"] {
		t.Error("did not expect get_deals in non-deferred for contacts page")
	}
	if names["search_properties"] {
		t.Error("did not expect search_properties in non-deferred for contacts page")
	}
}

func TestDealsPage(t *testing.T) {
	s := newSelector()
	result := s.Select("deals")

	names := toolNames(result.NonDeferred)

	dealTools := []string{
		"get_deals", "get_deal", "deals_count", "create_deal",
		"update_deal", "delete_deals", "get_deal_pipelines",
	}
	for _, name := range dealTools {
		if !names[name] {
			t.Errorf("expected %q in non-deferred for deals page", name)
		}
	}

	if names["search_contacts"] {
		t.Error("did not expect search_contacts in non-deferred for deals page")
	}
}

func TestPropertiesPage(t *testing.T) {
	s := newSelector()
	result := s.Select("properties")

	names := toolNames(result.NonDeferred)

	// Properties page promotes both properties and lists domains.
	if !names["search_properties"] {
		t.Error("expected search_properties in non-deferred for properties page")
	}
	if !names["create_list"] {
		t.Error("expected create_list in non-deferred for properties page")
	}
	if !names["add_properties_to_list"] {
		t.Error("expected add_properties_to_list in non-deferred for properties page")
	}
}

func TestSingularPageVariant(t *testing.T) {
	s := newSelector()

	// "deal" (singular) should work the same as "deals" (plural).
	resultSingular := s.Select("deal")
	resultPlural := s.Select("deals")

	if len(resultSingular.NonDeferred) != len(resultPlural.NonDeferred) {
		t.Errorf("singular and plural page should give same result: %d vs %d",
			len(resultSingular.NonDeferred), len(resultPlural.NonDeferred))
	}
}

func TestTotalToolsPreserved(t *testing.T) {
	s := newSelector()

	pages := []string{"", "contacts", "deals", "properties", "tasks", "emails"}
	for _, page := range pages {
		result := s.Select(page)
		total := len(result.NonDeferred) + len(result.Deferred)
		if total != 65 {
			t.Errorf("page %q: expected 65 total tools, got %d", page, total)
		}
	}
}

func toolNames(tools []*registry.Tool) map[string]bool {
	m := make(map[string]bool, len(tools))
	for _, t := range tools {
		m[t.Name] = true
	}
	return m
}
