package generationalsuffix

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	// suffixExpansions maps common suffix abbreviations/variants to canonical forms.
	// We keep this minimal as per user instruction, focusing on what helps identify generational suffixes.
	suffixExpansions = map[string]string{
		"jr":      "jr",
		"junior":  "jr",
		"jnr":     "jr",
		"sr":      "sr",
		"senior":  "sr",
		"snr":     "sr",
		"i":       "i",
		"1st":     "i",
		"first":   "i",
		"ii":      "ii",
		"2nd":     "ii",
		"second":  "ii",
		"iii":     "iii",
		"3rd":     "iii",
		"third":   "iii",
		"iv":      "iv",
		"4th":     "iv",
		"fourth":  "iv",
		"v":       "v",
		"5th":     "v",
		"fifth":   "v",
		"vi":      "vi",
		"6th":     "vi",
		"sixth":   "vi",
		"vii":     "vii",
		"7th":     "vii",
		"seventh": "vii",
		"viii":    "viii",
		"8th":     "viii",
		"eighth":  "viii",
		"ix":      "ix",
		"9th":     "ix",
		"ninth":   "ix",
		"x":       "x",
		"10th":    "x",
		"tenth":   "x",
		"2d":      "ii",
		"3d":      "iii",
	}

	// generationalSuffixes contains canonical suffixes that are considered generational.
	generationalSuffixes = map[string]struct{}{
		"jr":   {},
		"sr":   {},
		"i":    {},
		"ii":   {},
		"iii":  {},
		"iv":   {},
		"v":    {},
		"vi":   {},
		"vii":  {},
		"viii": {},
		"ix":   {},
		"x":    {},
	}

	romanSuffixRegex   = regexp.MustCompile(`(?i)^[ivx]+$`)
	numericSuffixRegex = regexp.MustCompile(`(?i)^(\d+)(?:st|nd|rd|th|d)?$`)

	romanValues = []struct {
		value   int
		numeral string
	}{
		{10, "x"},
		{9, "ix"},
		{5, "v"},
		{4, "iv"},
		{1, "i"},
	}

	maxGeneration = 39

	suffixSplitRegex = regexp.MustCompile(`[\s,;/\-.]+`)
	suffixStopwords  = map[string]struct{}{
		"the": {},
	}
)

type Generationalsuffix struct{}

// New creates a new Generationalsuffix normalizer.
func New(specifier string) (Generationalsuffix, error) {
	if specifier != "generationalsuffix" {
		return Generationalsuffix{}, fmt.Errorf("invalid specifier: %s", specifier)
	}
	return Generationalsuffix{}, nil
}

// Apply takes a string (e.g., a suffix component of a name) and returns the canonical
// generational suffix if one is found, otherwise returns an empty string.
func (g Generationalsuffix) Apply(input string) (string, error) {
	if input == "" {
		return "", nil
	}

	parts := suffixSplitRegex.Split(input, -1)
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if _, ok := suffixStopwords[strings.ToLower(part)]; ok {
			continue
		}

		canon := canonicalSuffix(part)
		if isGenerational(canon) {
			return canon, nil
		}
	}

	return "", nil
}

func canonicalSuffix(token string) string {
	cleaned := strings.ToLower(strings.TrimSpace(token))
	if val, ok := suffixExpansions[cleaned]; ok {
		return val
	}

	if matches := numericSuffixRegex.FindStringSubmatch(cleaned); matches != nil {
		if num, err := strconv.Atoi(matches[1]); err == nil && num >= 1 && num <= maxGeneration {
			return toRoman(num)
		}
	}

	return cleaned
}

func isGenerational(canon string) bool {
	if _, ok := generationalSuffixes[canon]; ok {
		return true
	}
	return romanSuffixRegex.MatchString(canon)
}

func toRoman(n int) string {
	var out strings.Builder
	for _, rv := range romanValues {
		for n >= rv.value {
			out.WriteString(rv.numeral)
			n -= rv.value
		}
	}
	return out.String()
}
