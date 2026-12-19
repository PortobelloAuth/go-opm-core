package stagedrulematcher_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/PortobelloAuth/go-opm-core/pkg/demographicaltfilter"
	"github.com/PortobelloAuth/go-opm-core/pkg/demographicalts"
	"github.com/PortobelloAuth/go-opm-core/pkg/demographicalts/dameraulevenshtein"
	dateofbirthalts "github.com/PortobelloAuth/go-opm-core/pkg/demographicalts/dateofbirthalts"
	_ "github.com/PortobelloAuth/go-opm-core/pkg/demographicalts/diacriticalts"
	"github.com/PortobelloAuth/go-opm-core/pkg/demographicalts/metaphone"
	"github.com/PortobelloAuth/go-opm-core/pkg/hashing"
	"github.com/PortobelloAuth/go-opm-core/pkg/match"
	"github.com/PortobelloAuth/go-opm-core/pkg/match/matcher/plaintextmatcher"
	"github.com/PortobelloAuth/go-opm-core/pkg/match/matcher/stagedrulematcher"
	"github.com/PortobelloAuth/go-opm-core/pkg/match/matchingrules"
	"github.com/PortobelloAuth/go-opm-core/pkg/normalization"
	"github.com/PortobelloAuth/go-opm-core/pkg/rules"
)

func TestMatch(t *testing.T) {
	var testcases = []struct {
		Name   string
		Raw    map[string]string
		Hashes map[string][]string
	}{
		{
			Name: "diacritic in family name",
			Raw: map[string]string{
				"given":  "Maria",
				"family": "García",
			},
			Hashes: map[string][]string{
				"fullname%given:family":      {"maria|garcía"},
				"fullname%given:family|fold": {"maria|garcia"},
			},
		},
		{
			Name: "diacritic in given and family name",
			Raw: map[string]string{
				"given":  "José",
				"family": "López",
			},
			Hashes: map[string][]string{
				"fullname%given:family":      {"josé|lópez"},
				"fullname%given:family|fold": {"josé|lopez"},
			},
		},
		{
			Name: "no diacritics in names",
			Raw: map[string]string{
				"given":  "Myra",
				"family": "Jones",
			},
			Hashes: map[string][]string{
				"fullname%given:family": {"myra|jones"},
			},
		},
	}

	lower, err := normalization.New("lowercase")
	if err != nil {
		t.Fatalf("Failed to initialize %s normalization", "lowercase")
	}

	diacritics, err := demographicalts.New("diacritics")
	if err != nil {
		t.Fatalf("Failed to initialize %s alternatives function", "diacritics")
	}

	mr, _ := matchingrules.New([]matchingrules.Stage{
		{
			Name: "fullname",
			Rules: rules.RuleSet{
				Normalizations: &normalization.NormalizationSequence{Seq: []normalization.Normalization{lower}},
				Rules: []rules.Rule{
					{Label: "fullname", Components: []rules.RuleDemographic{
						{Label: "given", Keys: []string{"given"}},
						{Label: "family", Keys: []string{"family"}, Alternatives: diacritics},
					}},
				},
			},
			Requires: []string{},
		},
	})

	noop, err := hashing.New("Noop")
	if err != nil {
		t.Fatalf("Unable to instatiate Noop (non-)hashing algorithm: %s", err)
	}

	matcher, err := stagedrulematcher.New(
		mr,
		false,
		noop.HashFunc,
		// empty salt does not matter for noop
		[]byte{},
		plaintextmatcher.PlaintextHashToString,
	)
	if err != nil {
		t.Fatalf("Unable to instatiate rulematcher Matcher: %s", err)
	}

	for _, tc := range testcases {
		t.Run(tc.Name, func(t *testing.T) {
			rawDemographics := &match.Demographics{
				Raw: tc.Raw,
			}

			result, err := match.Match(
				rawDemographics,
				&match.HashedDemographics{
					Hashes:  tc.Hashes,
					Matcher: matcher,
				},
			)
			if err != nil {
				t.Fatalf("Unexpected error determining match status: %s", err)
			}

			if !result.Matched {
				t.Errorf("Expected match status to be true: %v", result)
			}

			for hkey := range tc.Hashes {
				d, ok := result.Rules[hkey]
				if !(ok && d) {
					t.Errorf("Expected match details for %s to be true: %v", hkey, result)
				}
			}
		})
	}
}

// ErrorNormalizer is a no-op normalization function that errors when it
// sees the string "normal" so that we can test what Match() does when
// encountering a normalization error.
type ErrorNormalizer struct{}

func NewErrorNormalizer() (*ErrorNormalizer, error) {
	return &ErrorNormalizer{}, nil
}

var testNormalizationError = errors.New("test normalization error")

func (l *ErrorNormalizer) Apply(input string) (string, error) {
	if strings.Contains(input, "normal") {
		return "", testNormalizationError
	}
	return input, nil
}

// ErrorNoop is a no-op hashing function that errors when it sees the
// string "hash" so that we can test what Match() does when encountering
// a hashing error.
type ErrorNoop struct{}

func NewErrorNoop() (*ErrorNoop, error) {
	return &ErrorNoop{}, nil
}

func (n *ErrorNoop) HashFn(source []byte, salt []byte) ([]byte, error) {
	return n.HashFunc(string(source), salt)
}

var testHashError = errors.New("test hash error")

func (n *ErrorNoop) HashFunc(source string, salt []byte) ([]byte, error) {
	if strings.Contains(source, "hash") {
		return nil, testHashError
	}
	return []byte(source), nil
}

func TestMatchWithErrors(t *testing.T) {
	var testcases = []struct {
		Name   string
		Raw    map[string]string
		Hashes map[string][]string
		Result bool
		Error  error
	}{
		{
			Name: "diacritic in family name, no error",
			Raw: map[string]string{
				"given":  "Maria",
				"family": "García",
				"error":  "",
			},
			Hashes: map[string][]string{
				"fullname%given:family":      {"maria|garcía"},
				"fullname%given:family|fold": {"maria|garcia"},
			},
			Result: true,
			Error:  nil,
		},
		{
			Name: "diacritic in family name, with normailzation error",
			Raw: map[string]string{
				"given":  "José",
				"family": "López",
				"error":  "normalization",
			},
			Hashes: map[string][]string{
				"fullname%given:family":      {"josé|lópez"},
				"fullname%given:family|fold": {"josé|lopez"},
			},
			Result: true,
			Error:  testNormalizationError,
		},
		{
			Name: "no diacritics in names, with hashing error",
			Raw: map[string]string{
				"given":  "Myra",
				"family": "Jones",
				"error":  "hashing",
			},
			Hashes: map[string][]string{
				"fullname%given:family": {"myra|jones"},
			},
			Result: true,
			Error:  testHashError,
		},
		{
			Name: "non-match, no diacritics in names, with hashing error",
			Raw: map[string]string{
				"given":  "Myra",
				"family": "Jones",
				"error":  "hashing",
			},
			Hashes: map[string][]string{
				"fullname%given:family": {"adam|smith"},
			},
			Result: false,
			Error:  testHashError,
		},
	}

	errNoop, err := NewErrorNoop()
	if err != nil {
		t.Fatalf("Unable to instatiate ErrorNoop test (non-)hashing algorithm: %s", err)
	}

	lower, err := normalization.New("lowercase")
	if err != nil {
		t.Fatalf("Failed to initialize %s normalization", "lowercase")
	}

	errnorm, err := NewErrorNormalizer()
	if err != nil {
		t.Fatalf("Failed to initialize test erroring normalization")
	}

	diacritics, err := demographicalts.New("diacritics")
	if err != nil {
		t.Fatalf("Failed to initialize %s alternatives function", "diacritics")
	}

	mr, _ := matchingrules.New([]matchingrules.Stage{
		{
			Name: "fullname",
			Rules: rules.RuleSet{
				Rules: []rules.Rule{
					{Label: "fullname", Components: []rules.RuleDemographic{
						{Label: "given", Keys: []string{"given"}},
						{Label: "family", Keys: []string{"family"}, Alternatives: diacritics},
					}},
				},
			},
			Requires: []string{},
		},
		{
			Name: "other",
			Rules: rules.RuleSet{
				Rules: []rules.Rule{
					{Label: "other", Components: []rules.RuleDemographic{
						{Label: "error", Keys: []string{"error"}},
					}},
				},
			},
			Requires: []string{},
		},
	}, matchingrules.WithNormalizations(&normalization.NormalizationSequence{Seq: []normalization.Normalization{errnorm, lower}}))

	matcher, err := stagedrulematcher.New(
		mr,
		false,
		errNoop.HashFunc,
		// empty salt does not matter for noop
		[]byte{},
		plaintextmatcher.PlaintextHashToString,
	)
	if err != nil {
		t.Fatalf("Unable to instatiate rulematcher Matcher: %s", err)
	}

	for _, tc := range testcases {
		t.Run(tc.Name, func(t *testing.T) {
			rawDemographics := &match.Demographics{
				Raw: tc.Raw,
			}

			result, err := match.Match(
				rawDemographics,
				&match.HashedDemographics{
					Hashes:  tc.Hashes,
					Matcher: matcher,
				},
			)
			if err != nil {
				t.Fatalf("Unexpected returned error from Match() %q", err)
			}

			if !errors.Is(result.HashError, tc.Error) {
				t.Errorf("Expected match result HashError %q to be %q", err, tc.Error)
			}

			if tc.Result != result.Matched {
				t.Errorf("Expected match status to be %t: %v", tc.Result, result)
			}

			if tc.Result {
				for hkey := range tc.Hashes {
					d, ok := result.Rules[hkey]
					if !(ok && d) {
						t.Errorf("Expected match details for %s to be true: %v", hkey, result)
					}
				}
			}
		})
	}
}

// EmptyNormalizer is a normalization function turns any value under an .
type EmptyNormalizer struct{}

func NewEmptyNormalizer() (*EmptyNormalizer, error) {
	return &EmptyNormalizer{}, nil
}

func (l *EmptyNormalizer) Apply(input string) (string, error) {
	return "", nil
}

func TestMatchWithAllValuesNormalizedToBlanks(t *testing.T) {
	var testcases = []struct {
		Name string
		RawA map[string]string
		RawB map[string]string
	}{
		{
			Name: "Maria Garcia",
			RawA: map[string]string{
				"given":  "Maria",
				"family": "García",
				"empty":  "",
			},
			RawB: map[string]string{
				"given":  "maria",
				"family": "garcía",
			},
		},
		{
			Name: "Jose Lopez",
			RawA: map[string]string{
				"given":  "José",
				"family": "López",
				"empty":  "normalization",
			},
			RawB: map[string]string{
				"given":  "josé",
				"family": "lópez",
			},
		},
		{
			Name: "Myra Jones",
			RawA: map[string]string{
				"given":  "Myra",
				"family": "Jones",
				"empty":  "",
			},
			RawB: map[string]string{
				"given":  "myra",
				"family": "jones",
			},
		},
		{
			Name: "Myra Jones != Adam Smith",
			RawA: map[string]string{
				"given":  "Myra",
				"family": "Jones",
				"empty":  "",
			},
			RawB: map[string]string{
				"given":  "adam",
				"family": "smith",
			},
		},
		{
			Name: "Empty",
			RawA: map[string]string{
				"empty": "",
			},
			RawB: map[string]string{},
		},
	}

	emptynorm, err := NewEmptyNormalizer()
	if err != nil {
		t.Fatalf("Failed to initialize test emptying normalization")
	}

	testRules := rules.RuleSet{
		Normalizations: &normalization.NormalizationSequence{Seq: []normalization.Normalization{emptynorm}},
		Rules: []rules.Rule{
			{Label: "fullname", Components: []rules.RuleDemographic{
				{Label: "given", Keys: []string{"given"}},
				{Label: "family", Keys: []string{"family"}},
			}},
			{Label: "other", Components: []rules.RuleDemographic{
				{Label: "empty", Keys: []string{"empty"}},
				{Label: "notreal", Keys: []string{"notreal"}},
			}},
		},
	}

	testStages := []matchingrules.Stage{
		{
			Name:     "fullname",
			Rules:    testRules,
			Requires: []string{},
		},
	}

	testMatchingRules, err := matchingrules.New(testStages)
	if err != nil {
		t.Fatalf("Unable to instatiate test matching rules: %s", err)
	}

	noop, err := hashing.New("Noop")
	if err != nil {
		t.Fatalf("Unable to instatiate Noop (non-)hashing algorithm: %s", err)
	}

	matcher, err := stagedrulematcher.New(
		testMatchingRules,
		false,
		noop.HashFunc,
		// empty salt does not matter for noop
		[]byte{},
		plaintextmatcher.PlaintextHashToString,
	)
	if err != nil {
		t.Fatalf("Unable to instatiate rulematcher Matcher: %s", err)
	}

	for _, tc := range testcases {
		t.Run(tc.Name, func(t *testing.T) {
			rawADemographics := &match.Demographics{
				Raw: tc.RawA,
			}

			hashed, e1, e2 := matcher.HashDemographics(rawADemographics)
			if e1 != nil {
				t.Errorf("Unexpected hash error from matcher.HashDemographics() %q", e1)
			}

			if e2 != nil {
				t.Fatalf("Unexpected fatal error from matcher.HashDemographics() %q", e2)
			}

			result, err := match.Match(
				&match.Demographics{
					Raw: tc.RawB,
				},
				hashed,
			)
			if err != nil {
				t.Fatalf("Unexpected returned error from Match() %q", err)
			}

			// when all values normalize to an empty string it should not be possible to match
			if result.Matched {
				t.Fatalf("Expected match status to be false: %v", result)
			}
		})
	}
}

func TestHashDemographicsCompleteness(t *testing.T) {
	var testcases = []struct {
		Name           string
		Raw            map[string]string
		ExpectedHashes map[string]int // Key -> expected number of hashes
	}{
		{
			Name: "rule with duplicate alternatives producing same hash",
			Raw: map[string]string{
				"given":  "John",
				"family": "Doe",
			},
			ExpectedHashes: map[string]int{
				"fullname%given:family": 1,
			},
		},
		{
			Name: "rule with all components present",
			Raw: map[string]string{
				"given":  "John",
				"family": "Doe",
			},
			ExpectedHashes: map[string]int{
				"fullname%given:family": 1,
			},
		},
		{
			Name: "rule with missing component (family)",
			Raw: map[string]string{
				"given": "John",
			},
			ExpectedHashes: map[string]int{
				"fullname%given:family": 0,
			},
		},
		{
			Name: "rule with empty component value (considered missing)",
			Raw: map[string]string{
				"given":  "John",
				"family": "",
			},
			ExpectedHashes: map[string]int{
				"fullname%given:family": 0,
			},
		},
		{
			Name: "rule with component that has no trustworthy alternatives",
			Raw: map[string]string{
				"given":  "John",
				"family": "NoAlts",
			},
			ExpectedHashes: map[string]int{
				"fullname%given:family": 0,
			},
		},
		{
			Name: "multiple rules, some complete some incomplete",
			Raw: map[string]string{
				"given": "John",
				"city":  "New York",
			},
			ExpectedHashes: map[string]int{
				"fullname%given:family": 0,
				"location%city":         1,
			},
		},
	}

	lower, _ := normalization.New("lowercase")

	// A custom alternatives function that returns empty for "NoAlts" and returns duplicate values otherwise
	testAltsFn := func(v string, key string, limit int) []demographicalts.DemographicAlternative {
		if v == "noalts" {
			return []demographicalts.DemographicAlternative{}
		}

		return []demographicalts.DemographicAlternative{
			{Label: key, Text: v},
			{Label: key, Text: v},
		}
	}

	testRules := rules.RuleSet{
		Normalizations: &normalization.NormalizationSequence{Seq: []normalization.Normalization{lower}},
		Rules: []rules.Rule{
			{Label: "fullname", Components: []rules.RuleDemographic{
				{Label: "given", Keys: []string{"given"}},
				{Label: "family", Keys: []string{"family"}, Alternatives: testAltsFn},
			}},
			{Label: "location", Components: []rules.RuleDemographic{
				{Label: "city", Keys: []string{"city"}, Alternatives: testAltsFn},
			}},
		},
	}

	testStages := []matchingrules.Stage{
		{
			Name:     "fullname",
			Rules:    testRules,
			Requires: []string{},
		},
	}

	testMatchingRules, err := matchingrules.New(testStages)
	if err != nil {
		t.Fatalf("Unable to instatiate test matching rules: %s", err)
	}

	noop, _ := hashing.New("Noop")
	matcher, _ := stagedrulematcher.New(
		testMatchingRules,
		false,
		noop.HashFunc,
		[]byte{},
		plaintextmatcher.PlaintextHashToString,
	)

	for _, tc := range testcases {
		t.Run(tc.Name, func(t *testing.T) {
			raw := &match.Demographics{Raw: tc.Raw}
			hashed, _, err := matcher.HashDemographics(raw)
			if err != nil {
				t.Fatalf("Unexpected fatal error from HashDemographics: %v", err)
			}

			for key, count := range tc.ExpectedHashes {
				actual := len(hashed.Hashes[key])
				if actual != count {
					t.Errorf("For key %s, expected %d hashes, got %d", key, count, actual)
				}
			}
		})
	}
}
func TestMatchPotential(t *testing.T) {
	lower, _ := normalization.New("lowercase")

	mr, _ := matchingrules.New([]matchingrules.Stage{
		{
			Name: "blocking",
			Rules: rules.RuleSet{
				Normalizations: &normalization.NormalizationSequence{Seq: []normalization.Normalization{lower}},
				Rules: []rules.Rule{
					{Label: "city", Components: []rules.RuleDemographic{
						{Label: "city", Keys: []string{"city"}},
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
						{Label: "given", Keys: []string{"given"}},
						{Label: "family", Keys: []string{"family"}},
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
		plaintextmatcher.PlaintextHashToString,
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

func TestMatchConstraints(t *testing.T) {
	lower, _ := normalization.New("lowercase")
	noop, _ := hashing.New("Noop")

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

	matcher, _ := stagedrulematcher.New(mr, false, noop.HashFunc, []byte{}, plaintextmatcher.PlaintextHashToString)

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

func TestBlockingAltOnNonFinalComponent(t *testing.T) {
	lower, _ := normalization.New("lowercase")
	noop, _ := hashing.New("Noop")

	mr, _ := matchingrules.New([]matchingrules.Stage{
		{
			Name: "fullname",
			Rules: rules.RuleSet{
				Normalizations: &normalization.NormalizationSequence{Seq: []normalization.Normalization{lower}},
				Rules: []rules.Rule{
					{
						Label: "fullname",
						Components: []rules.RuleDemographic{
							// Metaphone returns a blocking alt (Score: math.MaxInt16)
							{Label: "given", Keys: []string{"given"}, Alternatives: metaphone.Metaphone},
							{Label: "family", Keys: []string{"family"}, Alternatives: demographicalts.IdentityDemographicAlternativesFn},
						},
					},
				},
			},
			Requires: []string{},
		},
	})

	matcher, _ := stagedrulematcher.New(mr, false, noop.HashFunc, []byte{}, plaintextmatcher.PlaintextHashToString)

	// Jon and John should have the same metaphone.
	// Calc has Jon (identity) and Jon|metaphone (blocking)
	// Comp has John (identity)
	// If they match on metaphone, the match is a blocking match.
	// Because the rule has two components, the rule match itself should be "potential" if it's only a blocking match.

	// We need to make sure the hashes are generated correctly.
	// HashDemographics will produce hashes for:
	// fullname%given:family (if both match)
	// fullname%given|metaphone:family (if metaphone matches)

	// Let's use the actual names from the prompt.
	// Calc has Jon Smith, comp has John Smith.
	// fullname%given|metaphone:family should be in hashes if metaphone matches.

	rawCalc := map[string]string{
		"given":  "Jon",
		"family": "Smith",
	}
	rawComp := map[string]string{
		"given":  "John",
		"family": "Smith",
	}

	hashedCalc, _, _ := matcher.HashDemographics(&match.Demographics{Raw: rawCalc})
	hashedComp, _, _ := matcher.HashDemographics(&match.Demographics{Raw: rawComp})

	result, err := matcher.Match(hashedCalc, hashedComp)
	if err != nil {
		t.Fatalf("Unexpected error determining match status: %s", err)
	}

	// If the bug exists, result.Matched will be true.
	// If the bug is fixed, result.Matched should be false, and result.Potential should be true.
	if result.Matched {
		t.Errorf("Bug 1: Expected Matched=false (because it's a blocking match), but got Matched=true")
	}
	if !result.Potential {
		t.Errorf("Bug 1: Expected Potential=true, but got Potential=false")
	}
}

func TestBlockingPrerequisitePotentialDependentStage(t *testing.T) {
	lower, _ := normalization.New("lowercase")
	noop, _ := hashing.New("Noop")

	mr, _ := matchingrules.New([]matchingrules.Stage{
		{
			Name: "stage1",
			Rules: rules.RuleSet{
				Normalizations: &normalization.NormalizationSequence{Seq: []normalization.Normalization{lower}},
				Rules: []rules.Rule{
					{
						Label: "rule1",
						Components: []rules.RuleDemographic{
							{Label: "given", Keys: []string{"given"}, Alternatives: metaphone.Metaphone},
						},
					},
				},
			},
			Requires: []string{},
		},
		{
			Name: "stage2",
			Rules: rules.RuleSet{
				Normalizations: &normalization.NormalizationSequence{Seq: []normalization.Normalization{lower}},
				Rules: []rules.Rule{
					{
						Label: "rule2",
						Components: []rules.RuleDemographic{
							{Label: "family", Keys: []string{"family"}, Alternatives: demographicalts.IdentityDemographicAlternativesFn},
						},
					},
				},
			},
			Requires: []string{"stage1"},
		},
	})

	matcher, _ := stagedrulematcher.New(mr, false, noop.HashFunc, []byte{}, plaintextmatcher.PlaintextHashToString)

	// Calc has Jon (which will match via metaphone, a blocking alt) and Smith.
	// Comp has John (which will match via identity) and Smith.
	// Because Jon and John have the same metaphone, they match.
	// But since metaphone is a blocking alt, stage1 will be a potential match.
	// Stage2 requires stage1. Stage2 matches family=Smith.
	// Therefore stage2 should also be a potential match, not a failure.

	rawCalc := map[string]string{
		"given":  "Jon",
		"family": "Smith",
	}
	rawComp := map[string]string{
		"given":  "John",
		"family": "Smith",
	}

	hashedCalc, _, _ := matcher.HashDemographics(&match.Demographics{Raw: rawCalc})
	hashedComp, _, _ := matcher.HashDemographics(&match.Demographics{Raw: rawComp})

	result, err := matcher.Match(hashedComp, hashedCalc)
	if err != nil {
		t.Fatalf("Unexpected error: %s", err)
	}

	// If the bug exists, stage2 will be in confirmedFailedStages, and result.Matched will be false, result.Potential will be false.
	// If the bug is fixed, stage2 should be a potential match, and result.Potential should be true.

	if result.Matched {
		t.Errorf("Expected Matched=false, got Matched=%t", result.Matched)
	}
	if !result.Potential {
		t.Errorf("Expected Potential=true, got Potential=%t", result.Potential)
	}
}

func TestMatchResultCollections(t *testing.T) {
	lower, _ := normalization.New("lowercase")
	noop, _ := hashing.New("Noop")

	mr, _ := matchingrules.New([]matchingrules.Stage{
		{
			Name: "stage1",
			Rules: rules.RuleSet{
				Normalizations: &normalization.NormalizationSequence{Seq: []normalization.Normalization{lower}},
				Rules: []rules.Rule{
					{
						Label: "rule1",
						Components: []rules.RuleDemographic{
							{Label: "given", Keys: []string{"given"}},
						},
					},
				},
				Constraints: []rules.Rule{
					{
						Label: "rule_constraint",
						Components: []rules.RuleDemographic{
							{Label: "suffix", Keys: []string{"suffix"}},
						},
					},
				},
			},
			Requires: []string{},
		},
		{
			Name: "stage2",
			Rules: rules.RuleSet{
				Normalizations: &normalization.NormalizationSequence{Seq: []normalization.Normalization{lower}},
				Rules: []rules.Rule{
					{
						Label: "rule2",
						Components: []rules.RuleDemographic{
							{Label: "family", Keys: []string{"family"}},
						},
					},
				},
			},
			Requires: []string{"stage1"},
		},
	})

	matcher, _ := stagedrulematcher.New(mr, false, noop.HashFunc, []byte{}, plaintextmatcher.PlaintextHashToString)

	t.Run("all collections populated correctly on match", func(t *testing.T) {
		rawA := map[string]string{
			"given":  "John",
			"family": "Doe",
			"suffix": "Jr",
		}
		rawB := map[string]string{
			"given":  "john",
			"family": "doe",
			"suffix": "jr",
		}

		hashedA, _, _ := matcher.HashDemographics(&match.Demographics{Raw: rawA})
		hashedB, _, _ := matcher.HashDemographics(&match.Demographics{Raw: rawB})

		result, err := matcher.Match(hashedB, hashedA)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		// Check Rules
		if !result.Rules["rule1%given"] {
			t.Errorf("Expected rule1%%given to be matched in Rules collection")
		}
		if !result.Rules["rule2%family"] {
			t.Errorf("Expected rule2%%family to be matched in Rules collection")
		}

		// Check Constraints
		if !result.Constraints["rule_constraint%suffix"] {
			t.Errorf("Expected constraint rule_constraint%%suffix to be satisfied in Constraints collection")
		}

		// Check Stages
		if !result.Stages["stage1"] {
			t.Errorf("Expected stage1 to be matched in Stages collection")
		}
		if !result.Stages["stage2"] {
			t.Errorf("Expected stage2 to be matched in Stages collection")
		}
	})

	t.Run("collections reflect failures and violations", func(t *testing.T) {
		rawA := map[string]string{
			"given":  "John",
			"family": "Doe",
			"suffix": "Jr",
		}
		// Violate constraint: suffix mismatch
		// Rule2 fails because family is missing or different
		rawB := map[string]string{
			"given":  "john",
			"family": "Smith", // Violates rule2
			"suffix": "Sr",    // Violates constraint
		}

		hashedA, _, _ := matcher.HashDemographics(&match.Demographics{Raw: rawA})
		hashedB, _, _ := matcher.HashDemographics(&match.Demographics{Raw: rawB})

		result, err := matcher.Match(hashedB, hashedA)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		// rule1 matched
		if !result.Rules["rule1%given"] {
			t.Errorf("Expected rule1%%given to be matched")
		}
		// rule2 (family) did not match
		if result.Rules["rule2%family"] {
			t.Errorf("Expected rule2%%family to be NOT matched")
		}

		// constraint (suffix) violated
		if result.Constraints["rule_constraint%suffix"] {
			t.Errorf("Expected constraint rule_constraint%%suffix to be NOT satisfied")
		}

		// stage1 failed because constraint was violated
		if result.Stages["stage1"] {
			t.Errorf("Expected stage1 to be NOT matched due to constraint violation")
		}
		// stage2 failed because stage1 did not match
		if result.Stages["stage2"] {
			t.Errorf("Expected stage2 to be NOT matched because stage1 failed")
		}
	})
}

func TestCrossMatch(t *testing.T) {
	lower, _ := normalization.New("lowercase")
	noop, _ := hashing.New("Noop")

	// We want to see if Identity.FirstName can match by reading from raw Demographics keys.

	mr, _ := matchingrules.New([]matchingrules.Stage{
		{
			Name: "stage1",
			Rules: rules.RuleSet{
				Normalizations: &normalization.NormalizationSequence{Seq: []normalization.Normalization{lower}},
				Rules: []rules.Rule{
					{
						Label: "Identity",
						Components: []rules.RuleDemographic{
							{Label: "FirstName", Keys: []string{"first_name", "given", "nickname"}},
						},
					},
				},
			},
			Requires: []string{},
		},
	})

	matcher, _ := stagedrulematcher.New(
		mr,
		false,
		noop.HashFunc,
		[]byte{},
		plaintextmatcher.PlaintextHashToString,
	)

	// The calcualted hash reads the value from first_name
	rawCalc := &match.Demographics{
		Raw: map[string]string{
			"first_name": "John",
		},
	}
	hashedCalc, _, _ := matcher.HashDemographics(rawCalc)

	// our first test has a different value for first_name, but has a matching value in nickname
	rawComp := &match.Demographics{
		Raw: map[string]string{
			"first_name": "Johnathan",
			"nickname":   "John",
		},
	}
	hashedComp, _, _ := matcher.HashDemographics(rawComp)

	result, err := matcher.Match(hashedCalc, hashedComp)

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if !result.Matched {
		t.Errorf("Expected match for Identity.FirstName between first_name and nickname, but got Matched=false. Rules: %v", result.Rules)
	}

	// our second test doesn't have first_name at all, but it does have given, which should match
	rawComp2 := &match.Demographics{
		Raw: map[string]string{
			"given": "John",
		},
	}
	hashedComp2, _, _ := matcher.HashDemographics(rawComp2)

	result2, err := matcher.Match(hashedCalc, hashedComp2)

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if !result2.Matched {
		t.Errorf("Expected match for Identity.FirstName between first_name and given, but got Matched=false. Rules: %v", result2.Rules)
	}
}

func TestMatchWithMatchLabels(t *testing.T) {
	lower, _ := normalization.New("lowercase")
	noop, _ := hashing.New("Noop")

	mr, _ := matchingrules.New([]matchingrules.Stage{
		{
			Name: "dob_stage",
			Rules: rules.RuleSet{
				Normalizations: &normalization.NormalizationSequence{Seq: []normalization.Normalization{lower}},
				Rules: []rules.Rule{
					{
						Label: "dob_rule",
						Components: []rules.RuleDemographic{
							{Label: "dob", Keys: []string{"dob"}, Alternatives: dateofbirthalts.PlusOrMinus1Day},
						},
					},
				},
			},
			Requires: []string{},
		},
		{
			Name: "levenshtein_stage",
			Rules: rules.RuleSet{
				Normalizations: &normalization.NormalizationSequence{Seq: []normalization.Normalization{lower}},
				Rules: []rules.Rule{
					{
						Label: "lev_rule",
						Components: []rules.RuleDemographic{
							{Label: "name", Keys: []string{"name"}, Alternatives: dameraulevenshtein.Distance1(5)},
						},
					},
				},
			},
			Requires: []string{},
		},
	})

	matcher, _ := stagedrulematcher.New(mr, false, noop.HashFunc, []byte{}, plaintextmatcher.PlaintextHashToString)

	t.Run("DOB +/- 1 day match", func(t *testing.T) {
		// calc = 1980-05-10
		// comp = 1980-05-11
		rawCalc := &match.Demographics{Raw: map[string]string{"dob": "1980-05-10"}}
		rawComp := &match.Demographics{Raw: map[string]string{"dob": "1980-05-11"}}

		hashedCalc, _, _ := matcher.HashDemographics(rawCalc)
		hashedComp, _, _ := matcher.HashDemographics(rawComp)

		result, err := matcher.Match(hashedCalc, hashedComp)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if !result.Matched {
			t.Errorf("Expected DOB +/- 1 day to match, but got Matched=%t. Result: %+v", result.Matched, result)
		}
	})

	t.Run("Levenshtein distance 2 should NOT match", func(t *testing.T) {
		// johnson vs jahnsen (distance 2: o->a, n->n, s->s, o->e, n->n... wait)
		// j o h n s o n
		// j a h n s e n
		// edits: o->a, o->e. Total 2.
		rawCalc := &match.Demographics{Raw: map[string]string{"name": "johnson"}}
		rawComp := &match.Demographics{Raw: map[string]string{"name": "jahnsen"}}

		hashedCalc, _, _ := matcher.HashDemographics(rawCalc)
		hashedComp, _, _ := matcher.HashDemographics(rawComp)

		result, err := matcher.Match(hashedCalc, hashedComp)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if result.Matched {
			t.Errorf("Expected Levenshtein distance 2 NOT to match, but got Matched=%t. Result: %+v", result.Matched, result)
		}
	})
}

func TestMatchWithDemographicAltFilter(t *testing.T) {
	lower, _ := normalization.New("lowercase")
	noop, _ := hashing.New("Noop")

	customAlts := func(v string, key string, limit int) []demographicalts.DemographicAlternative {
		if v == "john" {
			return []demographicalts.DemographicAlternative{
				{Label: key, Text: "john_fuzzy", Score: 5},
			}
		}
		return []demographicalts.DemographicAlternative{
			{Label: key, Text: v, Score: 0},
		}
	}

	mr, _ := matchingrules.New([]matchingrules.Stage{
		{
			Name: "stage1",
			Rules: rules.RuleSet{
				Normalizations: &normalization.NormalizationSequence{Seq: []normalization.Normalization{lower}},
				Rules: []rules.Rule{
					{
						Label: "rule1",
						Components: []rules.RuleDemographic{
							{Label: "given", Keys: []string{"given"}, Alternatives: customAlts},
						},
						Filter: demographicaltfilter.MaxFuzzy(0),
					},
				},
			},
			Requires: []string{},
		},
	})

	matcher, _ := stagedrulematcher.New(mr, false, noop.HashFunc, []byte{}, plaintextmatcher.PlaintextHashToString)

	t.Run("filter excludes fuzzy match", func(t *testing.T) {
		// Calc has 'john' which produces 'john_fuzzy' (score 5)
		// Comp has 'john_fuzzy' which produces 'john_fuzzy' (score 0)
		// MaxFuzzy(0) should exclude this match.

		raw := &match.Demographics{Raw: map[string]string{"given": "john"}}
		hashed, _, _ := matcher.HashDemographics(raw)

		rawComp := &match.Demographics{Raw: map[string]string{"given": "john_fuzzy"}}
		hashedComp, _, _ := matcher.HashDemographics(rawComp)

		result, err := matcher.Match(hashed, hashedComp)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if result.Matched {
			t.Errorf("Expected Matched=false due to filter, but got Matched=%t\n calc: %#v\n comp: %#v", result.Matched, hashed.Hashes, hashedComp.Hashes)
		}
	})

	t.Run("filter allows exact match", func(t *testing.T) {
		// Calc has 'jane' which produces 'jane' (score 0)
		// Comp has 'jane' which produces 'jane' (score 0)
		// MaxFuzzy(0) should allow this match.

		raw := &match.Demographics{Raw: map[string]string{"given": "jane"}}
		hashed, _, _ := matcher.HashDemographics(raw)

		rawComp := &match.Demographics{Raw: map[string]string{"given": "jane"}}
		hashedComp, _, _ := matcher.HashDemographics(rawComp)

		result, err := matcher.Match(hashed, hashedComp)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if !result.Matched {
			t.Errorf("Expected Matched=true, but got Matched=%t", result.Matched)
		}
	})
}

func TestHashDemographicsWithDemographicAltFilter(t *testing.T) {
	lower, _ := normalization.New("lowercase")
	noop, _ := hashing.New("Noop")

	customAlts := func(v string, key string, limit int) []demographicalts.DemographicAlternative {
		return []demographicalts.DemographicAlternative{
			{Label: key, Text: v, Score: 0},
			{Label: key, Text: v + "_fuzzy", Score: 5},
		}
	}

	filteredmr, _ := matchingrules.New([]matchingrules.Stage{
		{
			Name: "stage1",
			Rules: rules.RuleSet{
				Normalizations: &normalization.NormalizationSequence{Seq: []normalization.Normalization{lower}},
				Rules: []rules.Rule{
					{
						Label: "rule1",
						Components: []rules.RuleDemographic{
							{Label: "given", Keys: []string{"given"}, Alternatives: customAlts},
						},
						Filter: demographicaltfilter.MaxFuzzy(0),
					},
				},
			},
			Requires: []string{},
		},
	})

	filteredmatcher, _ := stagedrulematcher.New(filteredmr, false, noop.HashFunc, []byte{}, plaintextmatcher.PlaintextHashToString)

	unfilteredmr, _ := matchingrules.New([]matchingrules.Stage{
		{
			Name: "stage1",
			Rules: rules.RuleSet{
				Normalizations: &normalization.NormalizationSequence{Seq: []normalization.Normalization{lower}},
				Rules: []rules.Rule{
					{
						Label: "rule1",
						Components: []rules.RuleDemographic{
							{Label: "given", Keys: []string{"given"}, Alternatives: customAlts},
						},
					},
				},
			},
			Requires: []string{},
		},
	})

	unfilteredmatcher, _ := stagedrulematcher.New(unfilteredmr, false, noop.HashFunc, []byte{}, plaintextmatcher.PlaintextHashToString)

	t.Run("filter excludes fuzzy alternative", func(t *testing.T) {
		// The unfiltered hashes have both 'john' (score 0) and 'john_fuzzy' (score 5)
		// The filtered hashes have only 'john' (score 0)

		raw := &match.Demographics{
			Raw: map[string]string{"given": "john"},
		}

		unfilteredhashed, _, _ := unfilteredmatcher.HashDemographics(raw)
		unfiltered := unfilteredhashed.Hashes["rule1%given"]

		filteredhashed, _, _ := filteredmatcher.HashDemographics(raw)
		filtered := filteredhashed.Hashes["rule1%given"]

		if !(slices.Contains(unfiltered, "john") && slices.Contains(unfiltered, "john_fuzzy")) {
			t.Errorf("unfiltered hashes do not contain expected values: %#v", unfiltered)
		}

		if !slices.Contains(filtered, "john") {
			t.Errorf("filtered hashes does not contain expected value: %#v", filtered)
		}

		if slices.Contains(filtered, "john_fuzzy") {
			t.Errorf("filtered hashes contains unexpected value that should be filtered: %#v", filtered)
		}
	})
}
