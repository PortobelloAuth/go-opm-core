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

/*
// PreparePartials
func PreparePartials(
	fmr *matchingrules.FlattenedMatchingRule,
	partials []RuleValuePartial,
	alt *demographicalts.DemographicAlternative,
	filter DemographicAltFilter,
) []RuleValuePartial {

	flatrule := fmr.Rule
	labelFn := rvpLabelFn("%")
	newpartials := slices.Collect(func(yield func(RuleValuePartial) bool) {
		if len(partials) == 0 {
			rvplabel := labelFn(flatrule.Label, alt.Label)
			if !yield(RuleValuePartial{
				Stage: fmr.Stage,
				Label: rvplabel,
				MatchLabels: slices.Collect(func(yield func(string) bool) {
					for _, ml := range alt.MayMatch {
						if !yield(labelFn(flatrule.Label, ml)) {
							return
						}
					}
				}),
				Value:        alt.Text,
				BlockingAlt:  alt.Score == math.MaxInt16,
				IsConstraint: flatrule.IsConstraint,
				Alts:         []demographicalts.DemographicAlternative{*alt},
			}) {
				return
			}
		} else {
			labelFn = rvpLabelFn(":")
			for _, p := range partials {
				rvplabel := labelFn(p.Label, alt.Label)
				if !yield(RuleValuePartial{
					Stage: fmr.Stage,
					Label: rvplabel,
					MatchLabels: slices.Collect(func(yield func(string) bool) {
						for _, ml := range alt.MayMatch {
							for _, pmm := range p.MatchLabels {
								if !yield(labelFn(pmm, ml)) {
									return
								}
							}
						}
					}),
					Value:        fmt.Sprintf("%s|%s", p.Value, alt.Text),
					BlockingAlt:  p.BlockingAlt || alt.Score == math.MaxInt16,
					IsConstraint: flatrule.IsConstraint,
					Alts:         append(p.Alts, *alt),
				}) {
					return
				}
			}
		}
	})

	return slices.Collect(func(yield func(RuleValuePartial) bool) {
		for _, p := range newpartials {
			// NOTE: We apply the filter after the RuleValuePartial has been created from the
			// alt rather than before, where the partial the alt is composed with might be nil.
			// This means we don't have to have complex nil handling logic and near, but not
			// exactly, duplicate code.
			if filter.Filter(&p) {
				if !yield(p) {
					return
				}
			}
		}
	})
}
*/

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
