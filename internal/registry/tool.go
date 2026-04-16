package registry

import "github.com/pedroosz/toolmanager/internal/anthropic"

// Domain represents a functional area of the CRM.
type Domain string

const (
	DomainActivities    Domain = "activities"
	DomainCalls         Domain = "calls"
	DomainContactLists  Domain = "contact_lists"
	DomainContacts      Domain = "contacts"
	DomainDeals         Domain = "deals"
	DomainEmails        Domain = "emails"
	DomainLists         Domain = "lists"
	DomainProperties    Domain = "properties"
	DomainTasks         Domain = "tasks"
	DomainNavigation    Domain = "navigation"
	DomainMeta          Domain = "meta"
)

// Tool holds a tool's full metadata used for registration, selection, and API assembly.
type Tool struct {
	// Name is the unique identifier for the tool (e.g., "search_contacts").
	Name string

	// Description is written for BM25 search — it should contain
	// the words a user would naturally say when requesting this action.
	Description string

	// Domain groups the tool for page-aware pre-selection.
	Domain Domain

	// InputSchema defines the tool's parameters as JSON Schema.
	InputSchema *anthropic.InputSchema

	// Examples are user prompts that would trigger this tool.
	// These help document intent and can be used for testing.
	Examples []string

	// RelatedTools lists tools commonly used alongside this one.
	RelatedTools []string
}
