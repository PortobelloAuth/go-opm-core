package stagedrulematcher_test

import (
	"testing"

	"github.com/PortobelloAuth/go-opm-core/pkg/hashing"
	"github.com/PortobelloAuth/go-opm-core/pkg/match"
	"github.com/PortobelloAuth/go-opm-core/pkg/match/matcher/plaintextcomponent"
	"github.com/PortobelloAuth/go-opm-core/pkg/match/matcher/stagedrulematcher"
	"github.com/PortobelloAuth/go-opm-core/pkg/match/matchingrules"
	"github.com/PortobelloAuth/go-opm-core/pkg/normalization"
	"github.com/PortobelloAuth/go-opm-core/pkg/rules"
)

func TestMatchPotential(t *testing.T) {
	lower, _ := normalization.New("lowercase")

	mr, _ := matchingrules.New([]matchingrules.Stage{
		{
			Name: "blocking",
			Rules: rules.RuleSet{
				Normalizations: &normalization.NormalizationSequence{Seq: []normalization.Normalization{lower}},
				Rules: []rules.Rule{
					{Label: "city", Components: []rules.RuleDemographic{
						{Label: "city", Key: "city"},
					}},
				},
			},
			Requires: []string{},
		},
		{
			Name: "terminal",
			Rules: rules.RuleSet{
				Normalizations: &normalization.NormalizationSequence{Seq: []normalization.Normalization{lower}},
				Rules: []rules.Rule{
					{Label: "fullname", Components: []rules.RuleDemographic{
						{Label: "given", Key: "given"},
						{Label: "family", Key: "family"},
					}},
				},
			},
			Requires: []string{"blocking"},
		},
	})

	noop, _ := hashing.New("Noop")
	matcher, _ := stagedrulematcher.New(
		mr,
		false,
		noop.HashFunc,
		[]byte{},
		plaintextcomponent.PlaintextHashToString,
	)

	// Case 1: Blocking stage matches, but terminal stage does not match.
	// (Terminal stage's rule doesn't match because 'given' and 'family' are not in comp.Hashes)
	t.Run("blocking matched, terminal not matched", func(t *testing.T) {
		raw := &match.Demographics{
			Raw: map[string]string{
				"city":   "New York",
				"given":  "John",
				"family": "Doe",
			},
		}

		comp := &match.HashedDemographics{
			Hashes: map[string][]string{
				"city%city": {"new york"}, // blocking stage matches
			},
			Matcher: matcher,
		}

		result, err := match.Match(raw, comp)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if result.Matched {
			t.Errorf("Expected Matched to be false, got true")
		}
		if !result.Potential {
			t.Errorf("Expected Potential to be true, got false\n\t%v\n", result)
		}
	})

	// Case 2: Neither matches.
	t.Run("neither matched", func(t *testing.T) {
		raw := &match.Demographics{
			Raw: map[string]string{
				"city":   "New York",
				"given":  "John",
				"family": "Doe",
			},
		}

		comp := &match.HashedDemographics{
			Hashes: map[string][]string{
				"something-else": {"something-else"},
			},
			Matcher: matcher,
		}

		result, err := match.Match(raw, comp)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if result.Matched {
			t.Errorf("Expected Matched to be false, got true")
		}
		if result.Potential {
			t.Errorf("Expected Potential to be false, got true")
		}
	})

	// Case 3: Both match.
	t.Run("both matched", func(t *testing.T) {
		raw := &match.Demographics{
			Raw: map[string]string{
				"city":   "New York",
				"given":  "John",
				"family": "Doe",
			},
		}

		comp := &match.HashedDemographics{
			Hashes: map[string][]string{
				"city%city":             {"new york"},
				"fullname%given:family": {"john|doe"},
			},
			Matcher: matcher,
		}

		result, err := match.Match(raw, comp)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if !result.Matched {
			t.Errorf("Expected Matched to be true, got false")
		}
		if result.Potential {
			t.Errorf("Expected Potential to be false, got true")
		}
	})
}
