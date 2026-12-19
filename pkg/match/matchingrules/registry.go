package matchingrules

import (
	"fmt"
	"slices"
	"sync"
)

// Registry maps a rule-set identifier (for example "patientmatching.org/3.4.1")
// to its MatchingRules, so several versions can run side by side for different
// NetworkSettings. It is safe for concurrent use.
type Registry struct {
	mu    sync.RWMutex
	rules map[string]*MatchingRules
}

func NewRegistry() *Registry {
	return &Registry{rules: make(map[string]*MatchingRules)}
}

// Register adds mr under id. It fails on an empty id, a nil mr or a duplicate id.
func (r *Registry) Register(id string, mr *MatchingRules) error {
	if id == "" {
		return fmt.Errorf("matchingrules: empty registry id")
	}
	if mr == nil {
		return fmt.Errorf("matchingrules: nil MatchingRules for %q", id)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.rules[id]; ok {
		return fmt.Errorf("matchingrules: %q already registered", id)
	}
	r.rules[id] = mr
	return nil
}

// Get returns the MatchingRules registered under id.
func (r *Registry) Get(id string) (*MatchingRules, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	mr, ok := r.rules[id]
	return mr, ok
}

// IDs returns the registered identifiers in sorted order.
func (r *Registry) IDs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ids := make([]string, 0, len(r.rules))
	for id := range r.rules {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}
