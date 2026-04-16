package registry

import "testing"

func TestNewWithDefaults(t *testing.T) {
	r := NewWithDefaults()

	// The spec says "~60 tools" — the actual count from the tool table is 65.
	if r.Len() != 65 {
		t.Errorf("expected 65 tools, got %d", r.Len())
	}
}

func TestGet(t *testing.T) {
	r := NewWithDefaults()

	tool := r.Get("search_contacts")
	if tool == nil {
		t.Fatal("expected search_contacts to exist")
	}
	if tool.Domain != DomainContacts {
		t.Errorf("expected domain %q, got %q", DomainContacts, tool.Domain)
	}
}

func TestGetNotFound(t *testing.T) {
	r := NewWithDefaults()

	if r.Get("nonexistent_tool") != nil {
		t.Error("expected nil for nonexistent tool")
	}
}

func TestByDomain(t *testing.T) {
	r := NewWithDefaults()

	contacts := r.ByDomain(DomainContacts)
	if len(contacts) != 12 {
		t.Errorf("expected 12 contact tools, got %d", len(contacts))
	}

	deals := r.ByDomain(DomainDeals)
	if len(deals) != 10 {
		t.Errorf("expected 10 deal tools, got %d", len(deals))
	}
}

func TestAddDuplicate(t *testing.T) {
	r := New()
	err := r.Add(Tool{Name: "test_tool", Domain: DomainMeta})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	err = r.Add(Tool{Name: "test_tool", Domain: DomainMeta})
	if err == nil {
		t.Error("expected error on duplicate add")
	}
}

func TestDomains(t *testing.T) {
	r := NewWithDefaults()

	domains := r.Domains()
	if len(domains) != 11 {
		t.Errorf("expected 11 domains, got %d", len(domains))
	}
}

func TestAllToolsHaveDescriptions(t *testing.T) {
	r := NewWithDefaults()

	for _, tool := range r.All() {
		if tool.Description == "" {
			t.Errorf("tool %q has empty description", tool.Name)
		}
	}
}

func TestAllToolsHaveExamples(t *testing.T) {
	r := NewWithDefaults()

	for _, tool := range r.All() {
		if len(tool.Examples) == 0 {
			t.Errorf("tool %q has no examples", tool.Name)
		}
	}
}
