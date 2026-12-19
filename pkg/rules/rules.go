package rules

import (
	"fmt"
	"slices"

	"github.com/PortobelloAuth/go-opm-core/pkg/demographicaltfilter"
	"github.com/PortobelloAuth/go-opm-core/pkg/demographicalts"
	"github.com/PortobelloAuth/go-opm-core/pkg/normalization"
)

type RuleDemographic struct {
	// Label is an input to the hash label for the Rule
	Label          string
	Normalizations *normalization.NormalizationSequence
	// Keys is the set of raw demographic keys by which we look up the demographic, not the value or hash itself.
	// Multiple keys may be specified to support given <-> nickname matches and historical name matches. Keys[0]
	// serves as a fallback for unlabeled rule demographics.
	Keys         []string
	Alternatives demographicalts.DemographicAlternativesFn
	Limit        int
}

type Rule struct {
	// Label describes the Rule
	Label string
	// Components of a Rule must all match
	Components []RuleDemographic
	// A Rule may contain a RuleSet or Components, not both
	Set *RuleSet
	// A Filter constrains possible matches (demographic alternatives) for the Rule.
	// Filters are combined as a Rule is flattened.
	Filter demographicaltfilter.DemographicAltFilter
}

// A FlattenedRule tracks the normalizations and set of demographic alternatives that
// must match for a given permutation of a rule to match. This means there will be a
// distinct FlattenedRule for each demographic alternative of each Rule Demographic
// that exists between the root of the RuleSet and the leaf Rule Demographics.
type FlattenedRule struct {
	Label        string
	Components   []RuleDemographic
	IsConstraint bool
	Filter       demographicaltfilter.DemographicAltFilter
}

type FlattenedRuleSet []FlattenedRule

type RuleSet struct {
	// RuleSet-level Normalizations are applied to all Demographics
	// before RuleDemographic-level Normalizations
	Normalizations *normalization.NormalizationSequence
	// any Rule in a RuleSet may match
	Rules []Rule
	// a Constraint is effectively a Rule that negates a Match if its components exist
	// in the hashes being compared, but they do not match. This is similar to a normal
	// Rule except that a normal Rule creates a Match if its components exist in the
	// hashes being compared and they do match.
	// NOTE: when flattened, a Constraint combined with a Rule will generate a
	// FlattenedRule with IsConstraint set.
	Constraints []Rule
}

type ruleOrConstraint struct {
	Rule         Rule
	IsConstraint bool
}

// Flatten walks the tree of Rules in the Rule Set and creates a simple
// list of Flattened Rules
func (rs *RuleSet) Flatten() (FlattenedRuleSet, error) {
	flat := make(FlattenedRuleSet, 0)

	// Collect our Rules and Constraints so we don't have to copy / paste flattening logic
	rulesAndConstraints := slices.Collect(func(yield func(ruleOrConstraint) bool) {
		for _, r := range rs.Rules {
			if !yield(ruleOrConstraint{Rule: r, IsConstraint: false}) {
				return
			}
		}
		for _, c := range rs.Constraints {
			if !yield(ruleOrConstraint{Rule: c, IsConstraint: true}) {
				return
			}
		}
	})

	for _, rc := range rulesAndConstraints {
		r := rc.Rule
		var err error
		child := make(FlattenedRuleSet, 0)
		if r.Set != nil {
			// Depth first, get the flattened rules for the next level down
			child, err = r.Set.Flatten()
			if err != nil {
				// NOTE: This is currently only here because we want to be able to return
				// errors if we find we need to.
				return nil, err
			}
		}
		layerComponents := make([]RuleDemographic, 0)
		label := r.Label
		marker := ""
		for _, rd := range r.Components {
			if len(rd.Keys) < 1 || len(rd.Keys[0]) == 0 {
				return nil, fmt.Errorf("no keys provided for rule demographic: %v", rd)
			}
			for i, k := range rd.Keys {
				if len(k) < 1 {
					return nil, fmt.Errorf("empty key at index %d for rule demographic: %v", i, rd)
				}
			}
			componentlabel := rd.Label
			if len(componentlabel) < 1 {
				componentlabel = rd.Keys[0]
			}
			if len(r.Label) < 1 {
				label = fmt.Sprintf("%s%s%s", label, marker, componentlabel)
			}

			mergedseq := make([]normalization.Normalization, 0)
			if rs.Normalizations != nil && len(rs.Normalizations.Seq) > 0 {
				mergedseq = append(mergedseq, rs.Normalizations.Seq...)
			}
			if rd.Normalizations != nil && len(rd.Normalizations.Seq) > 0 {
				mergedseq = append(mergedseq, rd.Normalizations.Seq...)
			}
			flatrdnorms := &normalization.NormalizationSequence{Seq: mergedseq}

			layerComponents = append(layerComponents, RuleDemographic{
				Label:          componentlabel,
				Normalizations: flatrdnorms,
				Keys:           rd.Keys,
				Alternatives:   rd.Alternatives,
				Limit:          rd.Limit,
			})
			marker = "+"
		}
		for _, cfr := range child {
			// for every FlattenedRule in the child FlattenedRuleSet create a new FlattenedRule for
			// each component from the current RuleSet in the current FlattenedRuleSet
			flat = append(flat, FlattenedRule{
				Label:        fmt.Sprintf("%s>%s", label, cfr.Label),
				Components:   append(layerComponents, cfr.Components...),
				IsConstraint: rc.IsConstraint || cfr.IsConstraint,
				Filter:       demographicaltfilter.And(cfr.Filter, r.Filter),
			})
		}
		if len(child) == 0 {
			// for rules with no children, just create a flattened rule
			flat = append(flat, FlattenedRule{
				Label:        fmt.Sprintf("%s", label),
				Components:   layerComponents,
				IsConstraint: rc.IsConstraint,
				Filter:       r.Filter,
			})
		}
	}

	return flat, nil
}
