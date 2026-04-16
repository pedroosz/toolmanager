package registry

import "fmt"

// Registry stores and indexes tool definitions for lookup by name or domain.
type Registry struct {
	tools    map[string]*Tool
	byDomain map[Domain][]*Tool
}

// New creates an empty Registry.
func New() *Registry {
	return &Registry{
		tools:    make(map[string]*Tool),
		byDomain: make(map[Domain][]*Tool),
	}
}

// Add registers a tool. Returns an error if a tool with the same name already exists.
func (r *Registry) Add(t Tool) error {
	if _, exists := r.tools[t.Name]; exists {
		return fmt.Errorf("tool %q already registered", t.Name)
	}
	stored := t // copy
	r.tools[t.Name] = &stored
	r.byDomain[t.Domain] = append(r.byDomain[t.Domain], &stored)
	return nil
}

// Get returns a tool by name, or nil if not found.
func (r *Registry) Get(name string) *Tool {
	return r.tools[name]
}

// ByDomain returns all tools in the given domain.
func (r *Registry) ByDomain(d Domain) []*Tool {
	return r.byDomain[d]
}

// All returns every registered tool.
func (r *Registry) All() []*Tool {
	out := make([]*Tool, 0, len(r.tools))
	for _, t := range r.tools {
		out = append(out, t)
	}
	return out
}

// Domains returns all domains that have at least one registered tool.
func (r *Registry) Domains() []Domain {
	out := make([]Domain, 0, len(r.byDomain))
	for d := range r.byDomain {
		out = append(out, d)
	}
	return out
}

// Len returns the total number of registered tools.
func (r *Registry) Len() int {
	return len(r.tools)
}
