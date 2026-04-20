package selector

import (
	"testing"

	"github.com/pedroosz/toolmanager/internal/classifier"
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

func TestSelectWithIntentNarrow(t *testing.T) {
	s := newSelector()
	intent := classifier.Intent{
		Domains:    []registry.Domain{registry.DomainContacts},
		Confidence: 0.95,
	}

	result := s.SelectWithIntent("", intent)
	names := toolNames(result.NonDeferred)

	// Essentials always present.
	if !names["get_page_context"] || !names["navigate_to"] {
		t.Error("essential tools missing from intent-narrowed result")
	}
	// Contact domain tools included.
	if !names["contacts_count"] || !names["search_contacts"] {
		t.Error("expected contact tools in narrowed selection")
	}
	// Deal tools excluded.
	if names["get_deals"] {
		t.Error("deal tools should not be included for a contacts-only intent")
	}
}

func TestSelectWithIntentCrossDomain(t *testing.T) {
	s := newSelector()
	intent := classifier.Intent{
		Domains: []registry.Domain{
			registry.DomainProperties,
			registry.DomainLists,
			registry.DomainTasks,
		},
		Confidence: 0.88,
	}

	result := s.SelectWithIntent("", intent)
	names := toolNames(result.NonDeferred)

	for _, want := range []string{"search_properties", "create_list", "add_properties_to_list", "create_task"} {
		if !names[want] {
			t.Errorf("expected %q in cross-domain narrowed selection", want)
		}
	}
	if names["send_email"] {
		t.Error("did not expect email tools in property/list/task intent")
	}
}

func TestSelectWithIntentAmbiguousWidens(t *testing.T) {
	s := newSelector()
	intent := classifier.Intent{
		Domains:    []registry.Domain{registry.DomainProperties},
		Confidence: 0.3,
		Ambiguous:  true,
	}

	result := s.SelectWithIntent("", intent)
	if len(result.NonDeferred) != 65 {
		t.Errorf("ambiguous intent should widen to all 65 tools, got %d", len(result.NonDeferred))
	}
	if len(result.Deferred) != 0 {
		t.Errorf("ambiguous intent should leave nothing deferred, got %d", len(result.Deferred))
	}
}

func TestSelectWithIntentUnionsPageAndDomains(t *testing.T) {
	s := newSelector()
	intent := classifier.Intent{
		Domains:    []registry.Domain{registry.DomainEmails},
		Confidence: 0.9,
	}

	// Page says contacts; intent adds emails. Both should be in.
	result := s.SelectWithIntent("contacts", intent)
	names := toolNames(result.NonDeferred)

	if !names["search_contacts"] {
		t.Error("expected contact tools from page context")
	}
	if !names["send_email"] {
		t.Error("expected email tools from intent domains")
	}
}

func toolNames(tools []*registry.Tool) map[string]bool {
	m := make(map[string]bool, len(tools))
	for _, t := range tools {
		m[t.Name] = true
	}
	return m
}
