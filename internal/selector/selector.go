package selector

import "github.com/pedroosz/toolmanager/internal/registry"

// Result holds the output of tool selection: which tools are always loaded
// and which are deferred for discovery via tool search.
type Result struct {
	NonDeferred []*registry.Tool
	Deferred    []*registry.Tool
}

// Selector decides which tools are loaded immediately (non-deferred)
// and which are discoverable via tool search (deferred).
type Selector struct {
	registry    *registry.Registry
	alwaysLoad  map[string]bool
	pageMapping map[string][]registry.Domain
}

// New creates a Selector with sensible defaults.
// alwaysLoad contains tool names that are always non-deferred regardless of page.
func New(reg *registry.Registry) *Selector {
	return &Selector{
		registry: reg,
		alwaysLoad: map[string]bool{
			"get_page_context": true,
			"navigate_to":      true,
		},
		pageMapping: defaultPageMapping(),
	}
}

// Select returns the non-deferred/deferred split for a given CRM page.
// An empty page string means no page context is available — only the
// always-loaded tools will be non-deferred.
func (s *Selector) Select(page string) Result {
	nonDeferredSet := make(map[string]bool)

	// Always-loaded tools are always non-deferred.
	for name := range s.alwaysLoad {
		nonDeferredSet[name] = true
	}

	// If we know the page, promote that page's domain tools.
	if domains, ok := s.pageMapping[page]; ok {
		for _, domain := range domains {
			for _, t := range s.registry.ByDomain(domain) {
				nonDeferredSet[t.Name] = true
			}
		}
	}

	var result Result
	for _, t := range s.registry.All() {
		if nonDeferredSet[t.Name] {
			result.NonDeferred = append(result.NonDeferred, t)
		} else {
			result.Deferred = append(result.Deferred, t)
		}
	}

	return result
}

// defaultPageMapping maps CRM page identifiers to the domains
// whose tools should be promoted to non-deferred on that page.
func defaultPageMapping() map[string][]registry.Domain {
	return map[string][]registry.Domain{
		"contacts":   {registry.DomainContacts, registry.DomainContactLists},
		"contact":    {registry.DomainContacts, registry.DomainContactLists},
		"deals":      {registry.DomainDeals},
		"deal":       {registry.DomainDeals},
		"properties": {registry.DomainProperties, registry.DomainLists},
		"property":   {registry.DomainProperties, registry.DomainLists},
		"tasks":      {registry.DomainTasks},
		"task":       {registry.DomainTasks},
		"lists":      {registry.DomainLists},
		"list":       {registry.DomainLists},
		"emails":     {registry.DomainEmails},
		"email":      {registry.DomainEmails},
		"activities": {registry.DomainActivities, registry.DomainCalls},
	}
}
