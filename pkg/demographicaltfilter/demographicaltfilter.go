package demographicaltfilter

import (
	"github.com/PortobelloAuth/go-opm-core/pkg/demographicalts"
)

type RuleValuePartial struct {
	Stage        string
	Label        string
	MatchLabels  []string
	Value        string
	BlockingAlt  bool
	IsConstraint bool
	Alts         []demographicalts.DemographicAlternative
}

type DemographicAltFilter interface {
	Filter(p *RuleValuePartial) bool
}

type DemographicAltFilterFunc func(p *RuleValuePartial) bool

func (fn DemographicAltFilterFunc) Filter(p *RuleValuePartial) bool {
	return fn(p)
}

func And(a, b DemographicAltFilter) DemographicAltFilterFunc {
	return func(p *RuleValuePartial) bool {
		return a.Filter(p) && b.Filter(p)
	}
}

func Or(a, b DemographicAltFilter) DemographicAltFilterFunc {
	return func(p *RuleValuePartial) bool {
		return a.Filter(p) || b.Filter(p)
	}
}

func Not(a DemographicAltFilter) DemographicAltFilterFunc {
	return func(p *RuleValuePartial) bool {
		return !a.Filter(p)
	}
}

func Xor(a, b DemographicAltFilter) DemographicAltFilterFunc {
	return func(p *RuleValuePartial) bool {
		resultA := a.Filter(p)
		resultB := b.Filter(p)

		return (resultA && !resultB) || (resultB && !resultA)
	}
}

func MaxFuzzy(max int) DemographicAltFilterFunc {
	return func(p *RuleValuePartial) bool {
		// count the number of alts that represent a fuzzy match
		// and compare it to the max
		count := 0
		for _, a := range p.Alts {
			if a.Score > 0 {
				count++
			}
		}
		return max >= count
	}
}
