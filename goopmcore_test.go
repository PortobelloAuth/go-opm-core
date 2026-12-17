package goopmcore_test

import (
	"maps"
	"testing"

	goopmcore "github.com/PortobelloAuth/go-opm-core"
	"github.com/PortobelloAuth/go-opm-core/internal/test/placeholdertestfixture"
	"github.com/PortobelloAuth/go-opm-core/pkg/demographicalts"
	_ "github.com/PortobelloAuth/go-opm-core/pkg/demographicalts/dameraulevenshtein"
	_ "github.com/PortobelloAuth/go-opm-core/pkg/demographicalts/dateofbirthalts"
	"github.com/PortobelloAuth/go-opm-core/pkg/match"
	"github.com/PortobelloAuth/go-opm-core/pkg/match/matchingrules"
	"github.com/PortobelloAuth/go-opm-core/pkg/normalization"
	"github.com/PortobelloAuth/go-opm-core/pkg/rules"
)

func TestPlaintextMatch(t *testing.T) {

	check := &match.Demographics{
		Raw: map[string]string{
			"given":  "Myra",
			"family": "Jones",
		},
	}
	against_fail := &match.Demographics{
		Raw: map[string]string{
			"given":  "Adam",
			"family": "Everyman",
		},
	}

	simpleRules := rules.RuleSet{
		Rules: []rules.Rule{
			{Label: "fullname", Components: []rules.RuleDemographic{
				{Label: "given", Keys: []string{"given"}},
				{Label: "family", Keys: []string{"family"}},
			}},
		},
	}

	stages := []matchingrules.Stage{
		{
			Name:  "default",
			Rules: simpleRules,
		},
	}

	mrules, err := matchingrules.New(stages)
	if err != nil {
		t.Fatalf("Unable to instantiate matching rules: %s", err)
	}

	result, err := goopmcore.PlaintextMatch(check, against_fail, mrules)
	if err != nil {
		t.Fatalf("Error checking mismatched demographics: %v", err)
	}

	if result {
		t.Fatalf("Match %v and %v should be false: %v", check, against_fail, result)
	}

	against_succeed := &match.Demographics{
		Raw: maps.Clone(check.Raw),
	}

	result, err = goopmcore.PlaintextMatch(check, against_succeed, mrules)
	if err != nil {
		t.Fatalf("Error checking matching demographics: %v", err)
	}

	if !result {
		t.Fatalf("Match %v and %v should be true: %v", check, against_succeed, result)
	}
}

func TestPlaintextMatchWithPlaceholders(t *testing.T) {

	check := &match.Demographics{
		Raw: map[string]string{
			"given":     "Unknown",
			"birthDate": "01/01/1900",
			"email":     "test@test.com",
		},
	}

	// This should fail because both set's of raw hashes should
	// become empty after Placeholder removal, leaving no values
	// to match on
	against_fail := &match.Demographics{
		Raw: map[string]string{
			"given":     "Unk",
			"birthDate": "01/01/1901",
			"email":     "none@none.com",
		},
	}

	lowercase, err := normalization.New("lowercase")
	if err != nil {
		t.Fatalf("Error preparing lowercase normalizer: %v", err)
	}
	names, err := placeholdertestfixture.NewSpecified("placeholder-names")
	if err != nil {
		t.Fatalf("Error preparing names placeholder removal: %v", err)
	}
	dateofbirth, err := placeholdertestfixture.NewSpecified("placeholder-dateofbirth")
	if err != nil {
		t.Fatalf("Error preparing dateofbirth placeholder removal: %v", err)
	}
	email, err := placeholdertestfixture.NewSpecified("placeholder-email")
	if err != nil {
		t.Fatalf("Error preparing email placeholder removal: %v", err)
	}

	simpleRules := rules.RuleSet{
		Normalizations: &normalization.NormalizationSequence{Seq: []normalization.Normalization{lowercase}},
		Rules: []rules.Rule{
			{Components: []rules.RuleDemographic{
				{Label: "given", Keys: []string{"given"}, Normalizations: &normalization.NormalizationSequence{Seq: []normalization.Normalization{names}}},
				{Label: "birthDate", Keys: []string{"birthDate"}, Normalizations: &normalization.NormalizationSequence{Seq: []normalization.Normalization{dateofbirth}}},
				{Label: "email", Keys: []string{"email"}, Normalizations: &normalization.NormalizationSequence{Seq: []normalization.Normalization{email}}},
			}},
		},
	}

	stages := []matchingrules.Stage{
		{
			Name:  "default",
			Rules: simpleRules,
		},
	}

	mrules, err := matchingrules.New(stages)
	if err != nil {
		t.Fatalf("Unable to instantiate matching rules: %s", err)
	}

	result, err := goopmcore.PlaintextMatch(check, against_fail, mrules)
	if err != nil {
		t.Fatalf("Error checking mismatched placeholder demographics: %v", err)
	}

	if result {
		t.Fatalf("Match %v and %v should be false: %v", check, against_fail, result)
	}
}

func testcaseMatchingRules(t *testing.T, key, alt string) *matchingrules.MatchingRules {
	fn, err := demographicalts.New(alt)
	if err != nil {
		t.Fatalf("error initializing demographic alt %s for test: %s", alt, err)
	}

	tcRules := rules.RuleSet{Rules: []rules.Rule{{Label: "testrule", Components: []rules.RuleDemographic{
		{Keys: []string{key}, Alternatives: fn}, {Keys: []string{"phone"}},
	}}}}

	stages := []matchingrules.Stage{
		{
			Name:  "default",
			Rules: tcRules,
		},
	}

	mrules, err := matchingrules.New(stages)
	if err != nil {
		t.Fatalf("error initializing matching rules for test: %s", err)
	}
	return mrules
}

func TestDemographicAltMatchLabels(t *testing.T) {
	cases := []struct {
		name     string
		key      string
		alt      string
		a        string
		b        string
		expected bool
	}{
		{"dob same", "birthDate", "dateofbirth", "1980-05-10", "1980-05-10", true},
		{"dob +1", "birthDate", "dateofbirth", "1980-05-10", "1980-05-11", true},
		{"dob -1", "birthDate", "dateofbirth", "1980-05-10", "1980-05-09", true},
		{"dob +2", "birthDate", "dateofbirth", "1980-05-10", "1980-05-12", false},
		{"dob -2", "birthDate", "dateofbirth", "1980-05-10", "1980-05-08", false},
		{"DL dist1", "family", "dameraulevenshtein-1-5", "johnson", "johnsen", true},
		{"DL dist2", "family", "dameraulevenshtein-1-5", "johnson", "jahnsen", false},
		{"DL dist3", "family", "dameraulevenshtein-1-5", "johnson", "jahnsax", false},
		{"DL 5 vs 4", "family", "dameraulevenshtein-1-5", "smith", "smit", true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := &match.Demographics{Raw: map[string]string{c.key: c.a, "phone": "5551234567"}}
			b := &match.Demographics{Raw: map[string]string{c.key: c.b, "phone": "5551234567"}}
			matched, err := goopmcore.PlaintextMatch(a, b, testcaseMatchingRules(t, c.key, c.alt))
			if err != nil {
				t.Fatal(err)
			}

			if matched != c.expected {
				t.Fatalf("matched was %t when we expected %t", matched, c.expected)
			}
		})
	}
}
