package registry

import "github.com/pedroosz/toolmanager/internal/anthropic"

// NewWithDefaults creates a Registry pre-loaded with all CRM tool definitions.
func NewWithDefaults() *Registry {
	r := New()
	for _, t := range allTools() {
		_ = r.Add(t) // safe: names are unique by construction
	}
	return r
}

func allTools() []Tool {
	return []Tool{
		// ── Activities ──────────────────────────────────────────────
		{
			Name:        "get_activities",
			Description: "Retrieve recent activities and interactions such as calls, emails, notes, and meetings for contacts or deals. Use when the user wants to see activity history or a timeline of events.",
			Domain:      DomainActivities,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"contact_id": {Type: "string", Description: "Filter activities by contact ID"},
					"deal_id":    {Type: "string", Description: "Filter activities by deal ID"},
					"type":       {Type: "string", Description: "Filter by activity type", Enum: []string{"call", "email", "note", "meeting"}},
					"limit":      {Type: "integer", Description: "Maximum number of activities to return", Default: 25},
					"offset":     {Type: "integer", Description: "Pagination offset", Default: 0},
				},
			},
			Examples:     []string{"Show me recent activities", "What happened with this contact?", "Show the activity timeline"},
			RelatedTools: []string{"activities_count", "get_contact", "get_deal"},
		},
		{
			Name:        "activities_count",
			Description: "Count the total number of activities, optionally filtered by contact, deal, or activity type. Use when the user asks how many interactions have occurred.",
			Domain:      DomainActivities,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"contact_id": {Type: "string", Description: "Filter by contact ID"},
					"deal_id":    {Type: "string", Description: "Filter by deal ID"},
					"type":       {Type: "string", Description: "Filter by activity type", Enum: []string{"call", "email", "note", "meeting"}},
				},
			},
			Examples:     []string{"How many activities are there?", "How many calls were made?"},
			RelatedTools: []string{"get_activities"},
		},

		// ── Calls ───────────────────────────────────────────────────
		{
			Name:        "get_calls",
			Description: "List phone calls with filtering by contact, date range, or call outcome. Use when the user wants to review call logs or phone history.",
			Domain:      DomainCalls,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"contact_id": {Type: "string", Description: "Filter calls by contact ID"},
					"from_date":  {Type: "string", Description: "Start date filter (ISO 8601)"},
					"to_date":    {Type: "string", Description: "End date filter (ISO 8601)"},
					"limit":      {Type: "integer", Description: "Maximum number of calls to return", Default: 25},
				},
			},
			Examples:     []string{"Show me recent calls", "List all calls with this contact"},
			RelatedTools: []string{"get_call"},
		},
		{
			Name:        "get_call",
			Description: "Get full details of a single phone call including duration, recording, notes, and outcome. Use when the user wants specifics about one particular call.",
			Domain:      DomainCalls,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"call_id": {Type: "string", Description: "The unique ID of the call"},
				},
				Required: []string{"call_id"},
			},
			Examples:     []string{"Show me details of that call", "What was discussed in call X?"},
			RelatedTools: []string{"get_calls"},
		},

		// ── Contact Lists ───────────────────────────────────────────
		{
			Name:        "get_contact_lists",
			Description: "List all contact lists (static groups of contacts). Use when the user wants to see available contact lists or segments.",
			Domain:      DomainContactLists,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"limit":  {Type: "integer", Description: "Maximum number of lists to return", Default: 25},
					"offset": {Type: "integer", Description: "Pagination offset", Default: 0},
				},
			},
			Examples:     []string{"Show me all contact lists", "What contact lists do I have?"},
			RelatedTools: []string{"get_contact_list", "create_contact_list"},
		},
		{
			Name:        "get_contact_list",
			Description: "Get details of a specific contact list including its name, member count, and metadata. Use when the user asks about a particular contact list.",
			Domain:      DomainContactLists,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"list_id": {Type: "string", Description: "The unique ID of the contact list"},
				},
				Required: []string{"list_id"},
			},
			Examples:     []string{"Show me the investors list", "How many contacts are in this list?"},
			RelatedTools: []string{"get_contact_lists", "add_contacts_to_contact_list"},
		},
		{
			Name:        "create_contact_list",
			Description: "Create a new contact list to group contacts together. Use when the user wants to make a new segment or group of contacts.",
			Domain:      DomainContactLists,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"name":        {Type: "string", Description: "Name for the new contact list"},
					"description": {Type: "string", Description: "Optional description of the list's purpose"},
				},
				Required: []string{"name"},
			},
			Examples:     []string{"Create a new contact list called VIP", "Make a list for investors"},
			RelatedTools: []string{"add_contacts_to_contact_list", "get_contact_lists"},
		},
		{
			Name:        "update_contact_list",
			Description: "Update a contact list's name or description. Use when the user wants to rename or modify an existing contact list.",
			Domain:      DomainContactLists,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"list_id":     {Type: "string", Description: "The unique ID of the contact list"},
					"name":        {Type: "string", Description: "New name for the contact list"},
					"description": {Type: "string", Description: "New description for the contact list"},
				},
				Required: []string{"list_id"},
			},
			Examples:     []string{"Rename this contact list", "Update the list description"},
			RelatedTools: []string{"get_contact_list"},
		},
		{
			Name:        "delete_contact_list",
			Description: "Delete a contact list. This removes the list but not the contacts in it. Use when the user wants to remove a contact list.",
			Domain:      DomainContactLists,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"list_id": {Type: "string", Description: "The unique ID of the contact list to delete"},
				},
				Required: []string{"list_id"},
			},
			Examples:     []string{"Delete this contact list", "Remove the old leads list"},
			RelatedTools: []string{"get_contact_lists"},
		},
		{
			Name:        "add_contacts_to_contact_list",
			Description: "Add one or more contacts to an existing contact list. Use when the user wants to put contacts into a group or segment.",
			Domain:      DomainContactLists,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"list_id":     {Type: "string", Description: "The contact list to add contacts to"},
					"contact_ids": {Type: "array", Description: "List of contact IDs to add", Items: &anthropic.Property{Type: "string"}},
				},
				Required: []string{"list_id", "contact_ids"},
			},
			Examples:     []string{"Add these contacts to the VIP list", "Put John in the investors list"},
			RelatedTools: []string{"get_contact_list", "remove_contacts_from_contact_list", "search_contacts"},
		},
		{
			Name:        "remove_contacts_from_contact_list",
			Description: "Remove one or more contacts from a contact list. Use when the user wants to take contacts out of a group.",
			Domain:      DomainContactLists,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"list_id":     {Type: "string", Description: "The contact list to remove contacts from"},
					"contact_ids": {Type: "array", Description: "List of contact IDs to remove", Items: &anthropic.Property{Type: "string"}},
				},
				Required: []string{"list_id", "contact_ids"},
			},
			Examples:     []string{"Remove this contact from the list", "Take them off the VIP list"},
			RelatedTools: []string{"get_contact_list", "add_contacts_to_contact_list"},
		},

		// ── Contacts ────────────────────────────────────────────────
		{
			Name:        "search_contacts",
			Description: "Search for contacts by name, email, phone, tag, or custom field. Use when the user wants to find people in the CRM.",
			Domain:      DomainContacts,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"query":  {Type: "string", Description: "Search term to match against name, email, or phone"},
					"tag":    {Type: "string", Description: "Filter by tag name"},
					"limit":  {Type: "integer", Description: "Maximum number of contacts to return", Default: 25},
					"offset": {Type: "integer", Description: "Pagination offset", Default: 0},
				},
			},
			Examples:     []string{"Find contacts tagged investor", "Search for John Smith", "Find contacts in Miami"},
			RelatedTools: []string{"get_contact", "contacts_count"},
		},
		{
			Name:        "get_contact",
			Description: "Get full details of a single contact including name, email, phone, tags, custom fields, and linked deals. Use when the user asks about a specific person.",
			Domain:      DomainContacts,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"contact_id": {Type: "string", Description: "The unique ID of the contact"},
				},
				Required: []string{"contact_id"},
			},
			Examples:     []string{"Show me this contact's details", "Who is contact X?"},
			RelatedTools: []string{"search_contacts", "update_contact", "get_contact_properties"},
		},
		{
			Name:        "contacts_count",
			Description: "Count the total number of contacts, optionally filtered by tag or search query. Use when the user asks how many contacts exist.",
			Domain:      DomainContacts,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"query": {Type: "string", Description: "Optional search term to filter the count"},
					"tag":   {Type: "string", Description: "Optional tag to filter the count"},
				},
			},
			Examples:     []string{"How many contacts do I have?", "How many contacts are tagged investor?"},
			RelatedTools: []string{"search_contacts"},
		},
		{
			Name:        "create_contact",
			Description: "Create a new contact with name, email, phone, and other fields. Use when the user wants to add a new person to the CRM.",
			Domain:      DomainContacts,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"first_name": {Type: "string", Description: "Contact's first name"},
					"last_name":  {Type: "string", Description: "Contact's last name"},
					"email":      {Type: "string", Description: "Contact's email address"},
					"phone":      {Type: "string", Description: "Contact's phone number"},
				},
				Required: []string{"first_name", "last_name"},
			},
			Examples:     []string{"Add a new contact John Smith", "Create a contact for jane@example.com"},
			RelatedTools: []string{"search_contacts", "add_contact_tag"},
		},
		{
			Name:        "create_contacts_from_properties",
			Description: "Create contacts from property owner data, linking them to their properties. Use when the user wants to import property owners as CRM contacts.",
			Domain:      DomainContacts,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"property_ids": {Type: "array", Description: "List of property IDs whose owners should become contacts", Items: &anthropic.Property{Type: "string"}},
				},
				Required: []string{"property_ids"},
			},
			Examples:     []string{"Create contacts from these property owners", "Import owners as contacts"},
			RelatedTools: []string{"search_properties", "create_contact"},
		},
		{
			Name:        "update_contact",
			Description: "Update an existing contact's fields such as name, email, phone, or custom fields. Use when the user wants to edit a contact's information.",
			Domain:      DomainContacts,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"contact_id":  {Type: "string", Description: "The unique ID of the contact to update"},
					"first_name":  {Type: "string", Description: "Updated first name"},
					"last_name":   {Type: "string", Description: "Updated last name"},
					"email":       {Type: "string", Description: "Updated email address"},
					"phone":       {Type: "string", Description: "Updated phone number"},
				},
				Required: []string{"contact_id"},
			},
			Examples:     []string{"Update this contact's email", "Change the phone number for John"},
			RelatedTools: []string{"get_contact"},
		},
		{
			Name:        "delete_contacts",
			Description: "Delete one or more contacts from the CRM permanently. Use when the user wants to remove contacts.",
			Domain:      DomainContacts,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"contact_ids": {Type: "array", Description: "List of contact IDs to delete", Items: &anthropic.Property{Type: "string"}},
				},
				Required: []string{"contact_ids"},
			},
			Examples:     []string{"Delete these contacts", "Remove John from the CRM"},
			RelatedTools: []string{"search_contacts"},
		},
		{
			Name:        "add_contact_tag",
			Description: "Add a tag to a contact for categorization. Use when the user wants to label or categorize a contact.",
			Domain:      DomainContacts,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"contact_id": {Type: "string", Description: "The contact to tag"},
					"tag":        {Type: "string", Description: "The tag to add"},
				},
				Required: []string{"contact_id", "tag"},
			},
			Examples:     []string{"Tag this contact as investor", "Add the VIP tag to John"},
			RelatedTools: []string{"get_contact_tags", "get_contact"},
		},
		{
			Name:        "get_contact_tags",
			Description: "Get all tags assigned to a contact. Use when the user asks what labels or categories a contact has.",
			Domain:      DomainContacts,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"contact_id": {Type: "string", Description: "The contact whose tags to retrieve"},
				},
				Required: []string{"contact_id"},
			},
			Examples:     []string{"What tags does this contact have?", "Show me John's tags"},
			RelatedTools: []string{"add_contact_tag", "get_contact"},
		},
		{
			Name:        "relate_contacts",
			Description: "Create a relationship between two contacts such as spouse, partner, or business associate. Use when the user wants to link contacts together.",
			Domain:      DomainContacts,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"contact_id_a":     {Type: "string", Description: "First contact ID"},
					"contact_id_b":     {Type: "string", Description: "Second contact ID"},
					"relationship_type": {Type: "string", Description: "Type of relationship", Enum: []string{"spouse", "partner", "associate", "referral"}},
				},
				Required: []string{"contact_id_a", "contact_id_b", "relationship_type"},
			},
			Examples:     []string{"Link these two contacts as partners", "Mark them as spouses"},
			RelatedTools: []string{"get_contact"},
		},
		{
			Name:        "add_contact_note",
			Description: "Add a text note to a contact's record. Use when the user wants to save a note or memo about a contact.",
			Domain:      DomainContacts,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"contact_id": {Type: "string", Description: "The contact to add a note to"},
					"note":       {Type: "string", Description: "The note content"},
				},
				Required: []string{"contact_id", "note"},
			},
			Examples:     []string{"Add a note to this contact", "Save a note that John prefers email"},
			RelatedTools: []string{"get_contact"},
		},
		{
			Name:        "get_contact_properties",
			Description: "Get all properties (real estate) linked to a contact. Use when the user asks what properties a contact owns or is associated with.",
			Domain:      DomainContacts,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"contact_id": {Type: "string", Description: "The contact whose properties to retrieve"},
				},
				Required: []string{"contact_id"},
			},
			Examples:     []string{"What properties does this contact own?", "Show me John's properties"},
			RelatedTools: []string{"get_contact", "search_properties"},
		},

		// ── Deals ───────────────────────────────────────────────────
		{
			Name:        "get_deals",
			Description: "List deals with optional filtering by status, pipeline, contact, or date range. Use when the user wants to see deals in the pipeline.",
			Domain:      DomainDeals,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"status":      {Type: "string", Description: "Filter by deal status"},
					"pipeline_id": {Type: "string", Description: "Filter by pipeline ID"},
					"contact_id":  {Type: "string", Description: "Filter by associated contact"},
					"limit":       {Type: "integer", Description: "Maximum number of deals to return", Default: 25},
					"offset":      {Type: "integer", Description: "Pagination offset", Default: 0},
				},
			},
			Examples:     []string{"Show me all active deals", "List deals in the sales pipeline", "What deals are open?"},
			RelatedTools: []string{"get_deal", "deals_count", "get_deal_pipelines"},
		},
		{
			Name:        "get_deal",
			Description: "Get full details of a single deal including value, status, pipeline stage, contacts, and properties involved. Use when the user asks about a specific deal.",
			Domain:      DomainDeals,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"deal_id": {Type: "string", Description: "The unique ID of the deal"},
				},
				Required: []string{"deal_id"},
			},
			Examples:     []string{"Show me this deal", "What's the status of deal X?"},
			RelatedTools: []string{"get_deals", "get_deal_notes", "update_deal"},
		},
		{
			Name:        "deals_count",
			Description: "Count the total number of deals, optionally filtered by status or pipeline. Use when the user asks how many deals exist.",
			Domain:      DomainDeals,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"status":      {Type: "string", Description: "Filter by deal status"},
					"pipeline_id": {Type: "string", Description: "Filter by pipeline ID"},
				},
			},
			Examples:     []string{"How many deals do I have?", "How many active deals?"},
			RelatedTools: []string{"get_deals"},
		},
		{
			Name:        "get_deal_statuses",
			Description: "List all available deal statuses (e.g., open, won, lost). Use when the user asks what statuses deals can have.",
			Domain:      DomainDeals,
			InputSchema: &anthropic.InputSchema{
				Type:       "object",
				Properties: map[string]anthropic.Property{},
			},
			Examples:     []string{"What deal statuses are available?", "Show me the deal stages"},
			RelatedTools: []string{"get_deals", "get_deal_pipelines"},
		},
		{
			Name:        "get_deal_pipelines",
			Description: "List all deal pipelines and their stages. Use when the user asks about pipelines or wants to see how deals are organized.",
			Domain:      DomainDeals,
			InputSchema: &anthropic.InputSchema{
				Type:       "object",
				Properties: map[string]anthropic.Property{},
			},
			Examples:     []string{"Show me the pipelines", "What pipelines do we have?"},
			RelatedTools: []string{"get_deals", "get_deal_statuses"},
		},
		{
			Name:        "create_deal",
			Description: "Create a new deal with a name, value, pipeline, and associated contact. Use when the user wants to start tracking a new deal or opportunity.",
			Domain:      DomainDeals,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"name":        {Type: "string", Description: "Deal name or title"},
					"value":       {Type: "number", Description: "Deal monetary value"},
					"pipeline_id": {Type: "string", Description: "Pipeline to place the deal in"},
					"contact_id":  {Type: "string", Description: "Primary contact for the deal"},
				},
				Required: []string{"name"},
			},
			Examples:     []string{"Create a new deal for $500K", "Start a deal with John Smith"},
			RelatedTools: []string{"get_deal_pipelines", "get_deals"},
		},
		{
			Name:        "update_deal",
			Description: "Update a deal's status, value, stage, or other fields. Use when the user wants to change something about an existing deal.",
			Domain:      DomainDeals,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"deal_id": {Type: "string", Description: "The deal to update"},
					"name":    {Type: "string", Description: "Updated deal name"},
					"value":   {Type: "number", Description: "Updated deal value"},
					"status":  {Type: "string", Description: "Updated deal status"},
				},
				Required: []string{"deal_id"},
			},
			Examples:     []string{"Update this deal to won", "Change the deal value to $1M"},
			RelatedTools: []string{"get_deal"},
		},
		{
			Name:        "delete_deals",
			Description: "Delete one or more deals permanently. Use when the user wants to remove deals from the CRM.",
			Domain:      DomainDeals,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"deal_ids": {Type: "array", Description: "List of deal IDs to delete", Items: &anthropic.Property{Type: "string"}},
				},
				Required: []string{"deal_ids"},
			},
			Examples:     []string{"Delete these deals", "Remove the old deals"},
			RelatedTools: []string{"get_deals"},
		},
		{
			Name:        "get_deal_notes",
			Description: "Get all notes attached to a deal. Use when the user wants to review notes or history on a deal.",
			Domain:      DomainDeals,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"deal_id": {Type: "string", Description: "The deal whose notes to retrieve"},
				},
				Required: []string{"deal_id"},
			},
			Examples:     []string{"Show me notes on this deal", "What notes are on deal X?"},
			RelatedTools: []string{"add_deal_note", "get_deal"},
		},
		{
			Name:        "add_deal_note",
			Description: "Add a text note to a deal's record. Use when the user wants to save a note or memo about a deal.",
			Domain:      DomainDeals,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"deal_id": {Type: "string", Description: "The deal to add a note to"},
					"note":    {Type: "string", Description: "The note content"},
				},
				Required: []string{"deal_id", "note"},
			},
			Examples:     []string{"Add a note to this deal", "Note that the buyer wants a quick close"},
			RelatedTools: []string{"get_deal_notes", "get_deal"},
		},

		// ── Emails ──────────────────────────────────────────────────
		{
			Name:        "get_email_campaigns",
			Description: "List email campaigns with their status and metrics. Use when the user wants to see marketing email campaigns.",
			Domain:      DomainEmails,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"status": {Type: "string", Description: "Filter by campaign status", Enum: []string{"draft", "scheduled", "sent", "archived"}},
					"limit":  {Type: "integer", Description: "Maximum number of campaigns to return", Default: 25},
				},
			},
			Examples:     []string{"Show me email campaigns", "List active campaigns"},
			RelatedTools: []string{"get_email_campaign", "create_email_campaign"},
		},
		{
			Name:        "get_email_campaign",
			Description: "Get full details of a single email campaign including recipients, open rates, and click rates. Use when the user asks about a specific campaign.",
			Domain:      DomainEmails,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"campaign_id": {Type: "string", Description: "The unique ID of the email campaign"},
				},
				Required: []string{"campaign_id"},
			},
			Examples:     []string{"Show me this campaign's results", "What was the open rate?"},
			RelatedTools: []string{"get_email_campaigns"},
		},
		{
			Name:        "create_email_campaign",
			Description: "Create a new email campaign to send to a list of contacts. Use when the user wants to set up a new marketing email blast or drip campaign.",
			Domain:      DomainEmails,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"name":        {Type: "string", Description: "Campaign name"},
					"template_id": {Type: "string", Description: "Email template to use"},
					"list_id":     {Type: "string", Description: "Contact list to send to"},
					"subject":     {Type: "string", Description: "Email subject line"},
				},
				Required: []string{"name", "subject"},
			},
			Examples:     []string{"Create an email campaign for the new listing", "Set up a drip campaign"},
			RelatedTools: []string{"get_email_templates", "get_contact_lists"},
		},
		{
			Name:        "get_email_templates",
			Description: "List available email templates for campaigns or individual emails. Use when the user wants to see what templates are available.",
			Domain:      DomainEmails,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"limit": {Type: "integer", Description: "Maximum number of templates to return", Default: 25},
				},
			},
			Examples:     []string{"Show me email templates", "What templates are available?"},
			RelatedTools: []string{"create_email_campaign", "send_email"},
		},
		{
			Name:        "get_email_providers",
			Description: "List configured email providers and their connection status. Use when the user asks about email sending configuration or integration.",
			Domain:      DomainEmails,
			InputSchema: &anthropic.InputSchema{
				Type:       "object",
				Properties: map[string]anthropic.Property{},
			},
			Examples:     []string{"What email providers are set up?", "Show email configuration"},
			RelatedTools: []string{"send_email"},
		},
		{
			Name:        "send_email",
			Description: "Send an email to one or more contacts directly. Use when the user wants to email someone or reach out to a contact.",
			Domain:      DomainEmails,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"to":          {Type: "array", Description: "List of contact IDs or email addresses", Items: &anthropic.Property{Type: "string"}},
					"subject":     {Type: "string", Description: "Email subject line"},
					"body":        {Type: "string", Description: "Email body content (HTML supported)"},
					"template_id": {Type: "string", Description: "Optional template to use instead of body"},
				},
				Required: []string{"to", "subject"},
			},
			Examples:     []string{"Email this contact", "Send an email about the new listing", "Reach out to all of them"},
			RelatedTools: []string{"get_email_templates", "search_contacts"},
		},

		// ── Lists (Property) ────────────────────────────────────────
		{
			Name:        "get_lists",
			Description: "List all property lists. Property lists are collections of real estate properties grouped for tracking or comparison. Use when the user wants to see their property lists.",
			Domain:      DomainLists,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"folder_id": {Type: "string", Description: "Filter by folder ID"},
					"limit":     {Type: "integer", Description: "Maximum number of lists to return", Default: 25},
				},
			},
			Examples:     []string{"Show me my property lists", "What lists do I have?"},
			RelatedTools: []string{"get_list", "create_list"},
		},
		{
			Name:        "get_list",
			Description: "Get details of a specific property list including its name, item count, and folder. Use when the user asks about a particular property list.",
			Domain:      DomainLists,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"list_id": {Type: "string", Description: "The unique ID of the property list"},
				},
				Required: []string{"list_id"},
			},
			Examples:     []string{"Show me this list", "How many properties are in this list?"},
			RelatedTools: []string{"get_lists", "get_list_items"},
		},
		{
			Name:        "create_list",
			Description: "Create a new property list to group properties together. Use when the user wants to make a new collection of properties.",
			Domain:      DomainLists,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"name":        {Type: "string", Description: "Name for the new property list"},
					"description": {Type: "string", Description: "Optional description"},
					"folder_id":   {Type: "string", Description: "Optional folder to place the list in"},
				},
				Required: []string{"name"},
			},
			Examples:     []string{"Create a new list for Miami properties", "Make a property list"},
			RelatedTools: []string{"add_properties_to_list", "get_lists"},
		},
		{
			Name:        "get_list_items",
			Description: "Get all properties in a property list. Use when the user wants to see what properties are in a list.",
			Domain:      DomainLists,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"list_id": {Type: "string", Description: "The property list to retrieve items from"},
					"limit":   {Type: "integer", Description: "Maximum number of items to return", Default: 25},
					"offset":  {Type: "integer", Description: "Pagination offset", Default: 0},
				},
				Required: []string{"list_id"},
			},
			Examples:     []string{"Show me properties in this list", "What's in the Miami list?"},
			RelatedTools: []string{"get_list", "add_properties_to_list"},
		},
		{
			Name:        "list_items_count",
			Description: "Count the number of properties in a property list. Use when the user asks how many properties are in a list.",
			Domain:      DomainLists,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"list_id": {Type: "string", Description: "The property list to count items in"},
				},
				Required: []string{"list_id"},
			},
			Examples:     []string{"How many properties are in this list?"},
			RelatedTools: []string{"get_list", "get_list_items"},
		},
		{
			Name:        "update_list_item",
			Description: "Update a property's metadata within a list, such as notes or status. Use when the user wants to annotate a property in a list.",
			Domain:      DomainLists,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"list_id": {Type: "string", Description: "The property list containing the item"},
					"item_id": {Type: "string", Description: "The item to update"},
					"notes":   {Type: "string", Description: "Updated notes for the item"},
					"status":  {Type: "string", Description: "Updated status for the item"},
				},
				Required: []string{"list_id", "item_id"},
			},
			Examples:     []string{"Update the notes on this property in the list", "Mark this property as reviewed"},
			RelatedTools: []string{"get_list_items"},
		},
		{
			Name:        "delete_list_items",
			Description: "Remove one or more properties from a property list. Use when the user wants to take properties out of a list.",
			Domain:      DomainLists,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"list_id":  {Type: "string", Description: "The property list to remove items from"},
					"item_ids": {Type: "array", Description: "List of item IDs to remove", Items: &anthropic.Property{Type: "string"}},
				},
				Required: []string{"list_id", "item_ids"},
			},
			Examples:     []string{"Remove these properties from the list"},
			RelatedTools: []string{"get_list_items"},
		},
		{
			Name:        "add_properties_to_list",
			Description: "Add one or more properties to a property list. Use when the user wants to put properties into a list or collection.",
			Domain:      DomainLists,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"list_id":      {Type: "string", Description: "The property list to add to"},
					"property_ids": {Type: "array", Description: "List of property IDs to add", Items: &anthropic.Property{Type: "string"}},
				},
				Required: []string{"list_id", "property_ids"},
			},
			Examples:     []string{"Add these properties to the Miami list", "Put this property in the list"},
			RelatedTools: []string{"get_list", "search_properties", "create_list"},
		},
		{
			Name:        "get_list_folders",
			Description: "List all folders used to organize property lists. Use when the user wants to see how lists are organized.",
			Domain:      DomainLists,
			InputSchema: &anthropic.InputSchema{
				Type:       "object",
				Properties: map[string]anthropic.Property{},
			},
			Examples:     []string{"Show me list folders", "How are the lists organized?"},
			RelatedTools: []string{"create_list_folder", "get_lists"},
		},
		{
			Name:        "create_list_folder",
			Description: "Create a new folder to organize property lists. Use when the user wants to create a folder for grouping lists.",
			Domain:      DomainLists,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"name": {Type: "string", Description: "Folder name"},
				},
				Required: []string{"name"},
			},
			Examples:     []string{"Create a folder for Q1 lists"},
			RelatedTools: []string{"get_list_folders", "move_list_to_folder"},
		},
		{
			Name:        "move_list_to_folder",
			Description: "Move a property list into a folder. Use when the user wants to reorganize their lists.",
			Domain:      DomainLists,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"list_id":   {Type: "string", Description: "The list to move"},
					"folder_id": {Type: "string", Description: "The destination folder"},
				},
				Required: []string{"list_id", "folder_id"},
			},
			Examples:     []string{"Move this list to the Q1 folder"},
			RelatedTools: []string{"get_list_folders", "get_lists"},
		},

		// ── Properties ──────────────────────────────────────────────
		{
			Name:        "search_properties",
			Description: "Search for real estate properties by address, city, zip code, price range, or other criteria. Use when the user wants to find properties.",
			Domain:      DomainProperties,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"query":     {Type: "string", Description: "Search term to match against address or description"},
					"city":      {Type: "string", Description: "Filter by city name"},
					"zip":       {Type: "string", Description: "Filter by zip code"},
					"min_price": {Type: "number", Description: "Minimum price filter"},
					"max_price": {Type: "number", Description: "Maximum price filter"},
					"limit":     {Type: "integer", Description: "Maximum number of properties to return", Default: 25},
					"offset":    {Type: "integer", Description: "Pagination offset", Default: 0},
				},
			},
			Examples:     []string{"Find properties in Miami", "Search for properties under $500K", "Show me properties on Main Street"},
			RelatedTools: []string{"get_property", "count_properties", "add_properties_to_list"},
		},
		{
			Name:        "get_property",
			Description: "Get full details of a single property including address, price, owner, features, and linked deals. Use when the user asks about a specific property.",
			Domain:      DomainProperties,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"property_id": {Type: "string", Description: "The unique ID of the property"},
				},
				Required: []string{"property_id"},
			},
			Examples:     []string{"Show me this property", "What are the details of 123 Main Street?"},
			RelatedTools: []string{"search_properties", "get_contact"},
		},
		{
			Name:        "count_properties",
			Description: "Count the total number of properties, optionally filtered by city, zip, or price range. Use when the user asks how many properties exist.",
			Domain:      DomainProperties,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"city":      {Type: "string", Description: "Filter by city"},
					"zip":       {Type: "string", Description: "Filter by zip code"},
					"min_price": {Type: "number", Description: "Minimum price filter"},
					"max_price": {Type: "number", Description: "Maximum price filter"},
				},
			},
			Examples:     []string{"How many properties do I have?", "How many properties in Miami?"},
			RelatedTools: []string{"search_properties"},
		},
		{
			Name:        "get_saved_searches",
			Description: "List saved property search filters. Use when the user asks about their saved searches or wants to reuse a previous search.",
			Domain:      DomainProperties,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"limit": {Type: "integer", Description: "Maximum number of saved searches to return", Default: 25},
				},
			},
			Examples:     []string{"Show me my saved searches", "What searches have I saved?"},
			RelatedTools: []string{"create_saved_search", "search_properties"},
		},
		{
			Name:        "create_saved_search",
			Description: "Save the current property search filters for reuse. Use when the user wants to save a search to run again later.",
			Domain:      DomainProperties,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"name":   {Type: "string", Description: "Name for the saved search"},
					"filter": {Type: "object", Description: "The search filter criteria to save"},
				},
				Required: []string{"name", "filter"},
			},
			Examples:     []string{"Save this search as Miami condos", "Save this filter for later"},
			RelatedTools: []string{"get_saved_searches", "search_properties"},
		},
		{
			Name:        "update_saved_search",
			Description: "Update a saved property search's name or filters. Use when the user wants to modify an existing saved search.",
			Domain:      DomainProperties,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"search_id": {Type: "string", Description: "The saved search to update"},
					"name":      {Type: "string", Description: "Updated name"},
					"filter":    {Type: "object", Description: "Updated search filter criteria"},
				},
				Required: []string{"search_id"},
			},
			Examples:     []string{"Update this saved search", "Change the price range on my saved search"},
			RelatedTools: []string{"get_saved_searches"},
		},
		{
			Name:        "delete_saved_search",
			Description: "Delete a saved property search. Use when the user no longer needs a saved search.",
			Domain:      DomainProperties,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"search_id": {Type: "string", Description: "The saved search to delete"},
				},
				Required: []string{"search_id"},
			},
			Examples:     []string{"Delete this saved search", "Remove my old saved search"},
			RelatedTools: []string{"get_saved_searches"},
		},

		// ── Tasks ───────────────────────────────────────────────────
		{
			Name:        "get_tasks",
			Description: "List tasks with optional filtering by status, assignee, or due date. Use when the user wants to see their to-do list or pending tasks.",
			Domain:      DomainTasks,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"status":    {Type: "string", Description: "Filter by task status", Enum: []string{"pending", "in_progress", "completed"}},
					"assignee":  {Type: "string", Description: "Filter by assigned user"},
					"due_before": {Type: "string", Description: "Filter tasks due before this date (ISO 8601)"},
					"limit":     {Type: "integer", Description: "Maximum number of tasks to return", Default: 25},
				},
			},
			Examples:     []string{"Show me my tasks", "What tasks are pending?", "List overdue tasks"},
			RelatedTools: []string{"get_task", "tasks_count", "create_task"},
		},
		{
			Name:        "get_task",
			Description: "Get full details of a single task including description, due date, assignee, and linked contacts or deals. Use when the user asks about a specific task.",
			Domain:      DomainTasks,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"task_id": {Type: "string", Description: "The unique ID of the task"},
				},
				Required: []string{"task_id"},
			},
			Examples:     []string{"Show me this task", "What are the details of task X?"},
			RelatedTools: []string{"get_tasks", "update_task"},
		},
		{
			Name:        "tasks_count",
			Description: "Count the total number of tasks, optionally filtered by status or assignee. Use when the user asks how many tasks exist.",
			Domain:      DomainTasks,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"status":   {Type: "string", Description: "Filter by task status"},
					"assignee": {Type: "string", Description: "Filter by assigned user"},
				},
			},
			Examples:     []string{"How many tasks do I have?", "How many pending tasks?"},
			RelatedTools: []string{"get_tasks"},
		},
		{
			Name:        "create_task",
			Description: "Create a new task with a title, description, due date, and optional links to contacts or deals. Use when the user wants to add something to their to-do list.",
			Domain:      DomainTasks,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"title":       {Type: "string", Description: "Task title"},
					"description": {Type: "string", Description: "Task description"},
					"due_date":    {Type: "string", Description: "Due date (ISO 8601)"},
					"assignee":    {Type: "string", Description: "User to assign the task to"},
					"contact_id":  {Type: "string", Description: "Link task to a contact"},
					"deal_id":     {Type: "string", Description: "Link task to a deal"},
				},
				Required: []string{"title"},
			},
			Examples:     []string{"Create a task to follow up with John", "Add a reminder to review the deal", "Create a task to review these properties"},
			RelatedTools: []string{"get_tasks", "update_task"},
		},
		{
			Name:        "update_task",
			Description: "Update a task's status, title, due date, or other fields. Use when the user wants to modify or complete a task.",
			Domain:      DomainTasks,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"task_id":     {Type: "string", Description: "The task to update"},
					"title":       {Type: "string", Description: "Updated title"},
					"status":      {Type: "string", Description: "Updated status", Enum: []string{"pending", "in_progress", "completed"}},
					"due_date":    {Type: "string", Description: "Updated due date (ISO 8601)"},
					"description": {Type: "string", Description: "Updated description"},
				},
				Required: []string{"task_id"},
			},
			Examples:     []string{"Mark this task as done", "Update the due date", "Complete the task"},
			RelatedTools: []string{"get_task"},
		},
		{
			Name:        "delete_task",
			Description: "Delete a task permanently. Use when the user wants to remove a task from their list.",
			Domain:      DomainTasks,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"task_id": {Type: "string", Description: "The task to delete"},
				},
				Required: []string{"task_id"},
			},
			Examples:     []string{"Delete this task", "Remove the old task"},
			RelatedTools: []string{"get_tasks"},
		},

		// ── Navigation ──────────────────────────────────────────────
		{
			Name:        "navigate_to",
			Description: "Navigate the CRM interface to a specific page, record, or view. Use when the user wants to go to a different part of the CRM.",
			Domain:      DomainNavigation,
			InputSchema: &anthropic.InputSchema{
				Type: "object",
				Properties: map[string]anthropic.Property{
					"page":      {Type: "string", Description: "Target page or section", Enum: []string{"contacts", "deals", "properties", "tasks", "lists", "emails", "activities", "settings"}},
					"record_id": {Type: "string", Description: "Optional specific record to navigate to"},
				},
				Required: []string{"page"},
			},
			Examples:     []string{"Go to contacts", "Open the deals page", "Navigate to settings"},
			RelatedTools: []string{"get_page_context"},
		},

		// ── Meta ────────────────────────────────────────────────────
		{
			Name:        "get_page_context",
			Description: "Get information about the current CRM page the user is viewing, including the page type, active record, and visible data. Use to understand what the user is currently looking at.",
			Domain:      DomainMeta,
			InputSchema: &anthropic.InputSchema{
				Type:       "object",
				Properties: map[string]anthropic.Property{},
			},
			Examples:     []string{"What am I looking at?", "What page is this?"},
			RelatedTools: []string{"navigate_to"},
		},
	}
}
