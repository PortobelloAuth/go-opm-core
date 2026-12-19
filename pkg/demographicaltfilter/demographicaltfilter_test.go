package demographicaltfilter_test

import (
	"testing"

	"github.com/PortobelloAuth/go-opm-core/pkg/demographicaltfilter"
	"github.com/PortobelloAuth/go-opm-core/pkg/demographicalts"
)

func TestAnd(t *testing.T) {
	f1 := demographicaltfilter.DemographicAltFilterFunc(func(p *demographicaltfilter.RuleValuePartial) bool {
		return p.Value == "foo"
	})
	f2 := demographicaltfilter.DemographicAltFilterFunc(func(p *demographicaltfilter.RuleValuePartial) bool {
		return p.IsConstraint
	})
	combined := demographicaltfilter.And(f1, f2)

	tests := []struct {
		name     string
		partial  *demographicaltfilter.RuleValuePartial
		expected bool
	}{
		{
			name: "both true",
			partial: &demographicaltfilter.RuleValuePartial{
				Value:        "foo",
				IsConstraint: true,
			},
			expected: true,
		},
		{
			name: "f1 false, f2 true",
			partial: &demographicaltfilter.RuleValuePartial{
				Value:        "bar",
				IsConstraint: true,
			},
			expected: false,
		},
		{
			name: "f1 true, f2 false",
			partial: &demographicaltfilter.RuleValuePartial{
				Value:        "foo",
				IsConstraint: false,
			},
			expected: false,
		},
		{
			name: "both false",
			partial: &demographicaltfilter.RuleValuePartial{
				Value:        "bar",
				IsConstraint: false,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := combined.Filter(tt.partial); got != tt.expected {
				t.Errorf("And().Filter() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestOr(t *testing.T) {
	f1 := demographicaltfilter.DemographicAltFilterFunc(func(p *demographicaltfilter.RuleValuePartial) bool {
		return p.Value == "foo"
	})
	f2 := demographicaltfilter.DemographicAltFilterFunc(func(p *demographicaltfilter.RuleValuePartial) bool {
		return p.IsConstraint
	})
	combined := demographicaltfilter.Or(f1, f2)

	tests := []struct {
		name     string
		partial  *demographicaltfilter.RuleValuePartial
		expected bool
	}{
		{
			name: "both true",
			partial: &demographicaltfilter.RuleValuePartial{
				Value:        "foo",
				IsConstraint: true,
			},
			expected: true,
		},
		{
			name: "f1 false, f2 true",
			partial: &demographicaltfilter.RuleValuePartial{
				Value:        "bar",
				IsConstraint: true,
			},
			expected: true,
		},
		{
			name: "f1 true, f2 false",
			partial: &demographicaltfilter.RuleValuePartial{
				Value:        "foo",
				IsConstraint: false,
			},
			expected: true,
		},
		{
			name: "both false",
			partial: &demographicaltfilter.RuleValuePartial{
				Value:        "bar",
				IsConstraint: false,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := combined.Filter(tt.partial); got != tt.expected {
				t.Errorf("Or().Filter() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestNot(t *testing.T) {
	f1 := demographicaltfilter.DemographicAltFilterFunc(func(p *demographicaltfilter.RuleValuePartial) bool {
		return p.Value == "foo"
	})
	combined := demographicaltfilter.Not(f1)

	tests := []struct {
		name     string
		partial  *demographicaltfilter.RuleValuePartial
		expected bool
	}{
		{
			name: "f1 true",
			partial: &demographicaltfilter.RuleValuePartial{
				Value: "foo",
			},
			expected: false,
		},
		{
			name: "f1 false",
			partial: &demographicaltfilter.RuleValuePartial{
				Value: "bar",
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := combined.Filter(tt.partial); got != tt.expected {
				t.Errorf("Not().Filter() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestXor(t *testing.T) {
	f1 := demographicaltfilter.DemographicAltFilterFunc(func(p *demographicaltfilter.RuleValuePartial) bool {
		return p.Value == "foo"
	})
	f2 := demographicaltfilter.DemographicAltFilterFunc(func(p *demographicaltfilter.RuleValuePartial) bool {
		return p.IsConstraint
	})
	combined := demographicaltfilter.Xor(f1, f2)

	tests := []struct {
		name     string
		partial  *demographicaltfilter.RuleValuePartial
		expected bool
	}{
		{
			name: "both true",
			partial: &demographicaltfilter.RuleValuePartial{
				Value:        "foo",
				IsConstraint: true,
			},
			expected: false,
		},
		{
			name: "f1 false, f2 true",
			partial: &demographicaltfilter.RuleValuePartial{
				Value:        "bar",
				IsConstraint: true,
			},
			expected: true,
		},
		{
			name: "f1 true, f2 false",
			partial: &demographicaltfilter.RuleValuePartial{
				Value:        "foo",
				IsConstraint: false,
			},
			expected: true,
		},
		{
			name: "both false",
			partial: &demographicaltfilter.RuleValuePartial{
				Value:        "bar",
				IsConstraint: false,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := combined.Filter(tt.partial); got != tt.expected {
				t.Errorf("Xor().Filter() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestMaxFuzzy(t *testing.T) {
	f := demographicaltfilter.MaxFuzzy(1)

	tests := []struct {
		name     string
		partial  *demographicaltfilter.RuleValuePartial
		expected bool
	}{
		{
			name: "zero fuzzy alts",
			partial: &demographicaltfilter.RuleValuePartial{
				Alts: []demographicalts.DemographicAlternative{
					{Score: 0},
					{Score: 0},
				},
			},
			expected: true,
		},
		{
			name: "one fuzzy alt",
			partial: &demographicaltfilter.RuleValuePartial{
				Alts: []demographicalts.DemographicAlternative{
					{Score: 1},
					{Score: 0},
				},
			},
			expected: true,
		},
		{
			name: "two fuzzy alts",
			partial: &demographicaltfilter.RuleValuePartial{
				Alts: []demographicalts.DemographicAlternative{
					{Score: 1},
					{Score: 2},
				},
			},
			expected: false,
		},
		{
			name: "zero fuzzy alts with score 0",
			partial: &demographicaltfilter.RuleValuePartial{
				Alts: []demographicalts.DemographicAlternative{
					{Score: 0},
				},
			},
			expected: true,
		},
		{
			name: "one fuzzy alt with score 0",
			partial: &demographicaltfilter.RuleValuePartial{
				Alts: []demographicalts.DemographicAlternative{
					{Score: 0},
					{Score: 5},
				},
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := f.Filter(tt.partial); got != tt.expected {
				t.Errorf("MaxFuzzy(1).Filter() = %v, want %v", got, tt.expected)
			}
		})
	}
}
