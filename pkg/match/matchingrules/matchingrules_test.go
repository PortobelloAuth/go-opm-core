package matchingrules

import (
	"strings"
	"testing"

	"github.com/poetic-systems/poem-core/pkg/normalization"
	"github.com/poetic-systems/poem-core/pkg/rules"
)

// stubNorm is a trivial Normalization for sequence-divergence tests.
type stubNorm struct{}

func (stubNorm) Apply(input string) (string, error) { return input, nil }

func suffixRule() rules.Rule {
	return rules.Rule{
		Label: "suffix",
		Components: []rules.RuleDemographic{
			{Label: "suffix", Keys: []string{"name.suffix"}},
		},
	}
}

// A label reused across stages is legitimate — §V.B stacks the generational
// suffix check on Category 1 and the Category 2 individual stage — as long as
// both stages normalize it identically.
func TestLabelAcrossStagesIdenticalSequences(t *testing.T) {
	mr, err := New([]Stage{
		{Name: "category1", Rules: rules.RuleSet{Rules: []rules.Rule{suffixRule()}}},
		{Name: "individual", Rules: rules.RuleSet{Rules: []rules.Rule{suffixRule()}}},
	})
	if err != nil {
		t.Fatalf("identical cross-stage label should resolve: %v", err)
	}
	if len(mr.rulesByStage["category1"]) != 1 || len(mr.rulesByStage["individual"]) != 1 {
		t.Fatalf("expected one rule per stage, got %+v", mr.rulesByStage)
	}
}

// The same label in two stages with different normalization sequences would
// make the single per-label wire hash ambiguous — reject it.
func TestLabelAcrossStagesDivergentSequences(t *testing.T) {
	_, err := New([]Stage{
		{Name: "category1", Rules: rules.RuleSet{Rules: []rules.Rule{suffixRule()}}},
		{Name: "individual", Rules: rules.RuleSet{
			Normalizations: &normalization.NormalizationSequence{Seq: []normalization.Normalization{stubNorm{}}},
			Rules:          []rules.Rule{suffixRule()},
		}},
	})
	if err == nil || !strings.Contains(err.Error(), "different normalization sequences") {
		t.Fatalf("divergent cross-stage sequences should be rejected, got %v", err)
	}
}

// Within a single stage a label identifies one hashed field; duplicates there
// remain an error.
func TestDuplicateLabelWithinStage(t *testing.T) {
	_, err := New([]Stage{
		{Name: "category1", Rules: rules.RuleSet{Rules: []rules.Rule{suffixRule(), suffixRule()}}},
	})
	if err == nil || !strings.Contains(err.Error(), "multiple rules labeled") {
		t.Fatalf("duplicate label within a stage should be rejected, got %v", err)
	}
}
