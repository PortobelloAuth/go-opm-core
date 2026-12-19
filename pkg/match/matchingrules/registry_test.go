package matchingrules

import (
	"slices"
	"testing"
)

func TestRegistry(t *testing.T) {
	r := NewRegistry()
	a, b := &MatchingRules{}, &MatchingRules{}
	if err := r.Register("v2", b); err != nil {
		t.Fatal(err)
	}
	if err := r.Register("v1", a); err != nil {
		t.Fatal(err)
	}
	if got, ok := r.Get("v1"); !ok || got != a {
		t.Errorf("Get(v1) = %v, %v", got, ok)
	}
	if _, ok := r.Get("v3"); ok {
		t.Error("Get(v3) found an unregistered id")
	}
	if want := []string{"v1", "v2"}; !slices.Equal(r.IDs(), want) {
		t.Errorf("IDs() = %v, want %v", r.IDs(), want)
	}
}

func TestRegistryRejects(t *testing.T) {
	r := NewRegistry()
	if r.Register("", &MatchingRules{}) == nil {
		t.Error("empty id accepted")
	}
	if r.Register("v1", nil) == nil {
		t.Error("nil rules accepted")
	}
	if err := r.Register("v1", &MatchingRules{}); err != nil {
		t.Fatal(err)
	}
	if r.Register("v1", &MatchingRules{}) == nil {
		t.Error("duplicate id accepted")
	}
}
