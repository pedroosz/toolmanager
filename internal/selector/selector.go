package selector

import (
	"github.com/pedroosz/toolmanager/internal/classifier"
	"github.com/pedroosz/toolmanager/internal/registry"
)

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

// SelectWithIntent builds the tool split for the intent-decomposition flow:
// essentials + page-domain tools + tools from the classifier's chosen domains.
// When the intent is ambiguous, it widens to every tool — safer to let the
// model sort through a larger set than to miss the right one entirely.
//
// Deferred here means "not shipped to the model on this request" — unlike the
// tool-search approach, there is no on-demand discovery to fall back on.
func (s *Selector) SelectWithIntent(page string, intent classifier.Intent) Result {
	include := make(map[string]bool)

	for name := range s.alwaysLoad {
		include[name] = true
	}

	if domains, ok := s.pageMapping[page]; ok {
		for _, d := range domains {
			for _, t := range s.registry.ByDomain(d) {
				include[t.Name] = true
			}
		}
	}

	if intent.Ambiguous {
		for _, t := range s.registry.All() {
			include[t.Name] = true
		}
	} else {
		for _, d := range intent.Domains {
			for _, t := range s.registry.ByDomain(d) {
				include[t.Name] = true
			}
		}
	}

	var result Result
	for _, t := range s.registry.All() {
		if include[t.Name] {
			result.NonDeferred = append(result.NonDeferred, t)
		} else {
			result.Deferred = append(result.Deferred, t)
		}
	}
	return result
}

// Select returns the non-deferred/deferred split for a given CRM page.
// An empty page string means no page context is available — only the
// always-loaded tools will be non-deferred.
//
// This is the legacy page-only selection path. The intent-decomposition
// flow uses SelectWithIntent.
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
