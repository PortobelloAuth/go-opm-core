package plaintextmatcher_test

import (
	"testing"

	"github.com/PortobelloAuth/go-opm-core/pkg/match"
	"github.com/PortobelloAuth/go-opm-core/pkg/match/matcher/plaintextmatcher"
	"github.com/PortobelloAuth/go-opm-core/pkg/match/matchingrules"
	"github.com/PortobelloAuth/go-opm-core/pkg/normalization"
	"github.com/PortobelloAuth/go-opm-core/pkg/rules"
)

func TestPlaintextMatcher_Match(t *testing.T) {
	lower, _ := normalization.New("lowercase")

	mr, _ := matchingrules.New([]matchingrules.Stage{
		{
			Name: "fullname",
			Rules: rules.RuleSet{
				Normalizations: &normalization.NormalizationSequence{Seq: []normalization.Normalization{lower}},
				Rules: []rules.Rule{
					{Label: "fullname", Components: []rules.RuleDemographic{
						{Label: "given", Keys: []string{"given"}},
						{Label: "family", Keys: []string{"family"}},
					}},
				},
			},
			Requires: []string{},
		},
	})

	matcher, _ := plaintextmatcher.New(mr)

	t.Run("exact match", func(t *testing.T) {
		rawA := map[string]string{"given": "Maria", "family": "Garcia"}
		rawB := map[string]string{"given": "maria", "family": "garcia"}

		hashedA, _, _ := matcher.HashDemographics(&match.Demographics{Raw: rawA})
		hashedB, _, _ := matcher.HashDemographics(&match.Demographics{Raw: rawB})

		result, err := matcher.Match(hashedB, hashedA)
		if err != nil {
			t.Fatalf("Unexpected error: %s", err)
		}
		if !result.Matched {
			t.Errorf("Expected match, got %v", result)
		}
	})

	t.Run("no match", func(t *testing.T) {
		rawA := map[string]string{"given": "Maria", "family": "Garcia"}
		rawB := map[string]string{"given": "John", "family": "Doe"}

		hashedA, _, _ := matcher.HashDemographics(&match.Demographics{Raw: rawA})
		hashedB, _, _ := matcher.HashDemographics(&match.Demographics{Raw: rawB})

		result, err := matcher.Match(hashedB, hashedA)
		if err != nil {
			t.Fatalf("Unexpected error: %s", err)
		}
		if result.Matched {
			t.Errorf("Expected no match, got %v", result)
		}
	})
}

func TestPlaintextMatcher_Constraints(t *testing.T) {
	lower, _ := normalization.New("lowercase")

	mr, _ := matchingrules.New([]matchingrules.Stage{
		{
			Name: "fullname",
			Rules: rules.RuleSet{
				Normalizations: &normalization.NormalizationSequence{Seq: []normalization.Normalization{lower}},
				Rules: []rules.Rule{
					{Label: "fullname", Components: []rules.RuleDemographic{
						{Label: "given", Keys: []string{"given"}},
						{Label: "family", Keys: []string{"family"}},
					}},
				},
				Constraints: []rules.Rule{
					{Label: "fullname_constraint", Components: []rules.RuleDemographic{
						{Label: "suffix", Keys: []string{"suffix"}},
					}},
				},
			},
			Requires: []string{},
		},
	})

	matcher, _ := plaintextmatcher.New(mr)

	t.Run("constraint satisfied (hashes match)", func(t *testing.T) {
		rawA := map[string]string{"given": "Maria", "family": "Garcia", "suffix": "Jr"}
		rawB := map[string]string{"given": "maria", "family": "garcia", "suffix": "jr"}

		hashedA, _, _ := matcher.HashDemographics(&match.Demographics{Raw: rawA})
		hashedB, _, _ := matcher.HashDemographics(&match.Demographics{Raw: rawB})

		result, err := matcher.Match(hashedB, hashedA)
		if err != nil {
			t.Fatalf("Unexpected error: %s", err)
		}
		if !result.Matched {
			t.Errorf("Expected match, got %v", result)
		}
	})

	t.Run("constraint violated (hashes mismatch)", func(t *testing.T) {
		rawA := map[string]string{"given": "Maria", "family": "Garcia", "suffix": "Jr"}
		rawB := map[string]string{"given": "Maria", "family": "Garcia", "suffix": "Sr"}

		hashedA, _, _ := matcher.HashDemographics(&match.Demographics{Raw: rawA})
		hashedB, _, _ := matcher.HashDemographics(&match.Demographics{Raw: rawB})

		result, err := matcher.Match(hashedB, hashedA)
		if err != nil {
			t.Fatalf("Unexpected error: %s", err)
		}
		if result.Matched {
			t.Errorf("Expected no match due to constraint violation, got %v", result)
		}
	})

	t.Run("constraint not triggered (missing from comp)", func(t *testing.T) {
		rawA := map[string]string{"given": "Maria", "family": "Garcia", "suffix": "Jr"}
		rawB := map[string]string{"given": "maria", "family": "garcia"} // 'suffix' missing in B

		hashedA, _, _ := matcher.HashDemographics(&match.Demographics{Raw: rawA})
		hashedB, _, _ := matcher.HashDemographics(&match.Demographics{Raw: rawB})

		result, err := matcher.Match(hashedB, hashedA)
		if err != nil {
			t.Fatalf("Unexpected error: %s", err)
		}
		if !result.Matched {
			t.Errorf("Expected match (constraint should not trigger if missing in comp), got %v", result)
		}
	})

	t.Run("constraint not triggered (missing from calc)", func(t *testing.T) {
		rawA := map[string]string{"given": "Maria", "family": "Garcia"} // 'suffix' missing in A
		rawB := map[string]string{"given": "maria", "family": "garcia", "suffix": "Jr"}

		hashedA, _, _ := matcher.HashDemographics(&match.Demographics{Raw: rawA})
		hashedB, _, _ := matcher.HashDemographics(&match.Demographics{Raw: rawB})

		result, err := matcher.Match(hashedB, hashedA)
		if err != nil {
			t.Fatalf("Unexpected error: %s", err)
		}
		if !result.Matched {
			t.Errorf("Expected match (constraint should not trigger if missing in calc), got %v", result)
		}
	})
}
