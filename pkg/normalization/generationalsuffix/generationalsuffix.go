package generationalsuffix

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var (
	// suffixExpansions maps common suffix abbreviations/variants to canonical forms.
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

	// generationalSuffixes contains all valid canonical generational suffixes.
	generationalSuffixes map[string]struct{}

	numericSuffixRegex = regexp.MustCompile(`(?i)^(\d+)(?:st|nd|rd|th|d)$`)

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

func init() {
	generationalSuffixes = make(map[string]struct{})
	generationalSuffixes["jr"] = struct{}{}
	generationalSuffixes["sr"] = struct{}{}

	for i := 1; i <= maxGeneration; i++ {
		generationalSuffixes[toRoman(i)] = struct{}{}
	}
}

// GenerationalSuffix is a normalizer for clean suffix fields.
// It searches from the end of the input and returns the first generational suffix found.
type GenerationalSuffix struct{}

// GenerationalSuffixExtractor is a more cautious normalizer intended for use when
// searching for a suffix within a larger string (like a full name).
// It searches from the end and stops if it encounters a "real word".
type GenerationalSuffixExtractor struct{}

type Wrapped interface {
	Apply(input string) (string, error)
}

// GenerationalSuffixWrapper is a workaround to allow us to return either
// generationalsuffix implementation from New, depending on the specifier.
// FIXME: change the registration pattern in normalizer to allow us to easily
// avoid import cycles.
type GenerationalSuffixWrapper struct {
	impl Wrapped
}

// New returns the appropriate normalizer based on the specifier.
// TODO: break the normalizer.Normalizer import cycle that would prevent us
// from importing normalizer.Normalizer by moving the registry out
// of the base class and having NetworkSettings and other consumers
// do the registration. (Maybe...)
func New(specifier string) (*GenerationalSuffixWrapper, error) {
	switch specifier {
	case "generationalsuffix":
		return &GenerationalSuffixWrapper{&GenerationalSuffix{}}, nil
	case "generationalsuffix-extractor":
		return &GenerationalSuffixWrapper{&GenerationalSuffixExtractor{}}, nil
	default:
		return nil, fmt.Errorf("invalid specifier: %s", specifier)
	}
}

// Apply takes a string (e.g., a suffix component of a name) and returns the canonical
// generational suffix if one is found, otherwise returns an empty string.
func (g GenerationalSuffix) Apply(input string) (string, error) {
	if input == "" {
		return "", nil
	}

	parts := suffixSplitRegex.Split(input, -1)
	// Search from the end
	for i := len(parts) - 1; i >= 0; i-- {
		part := strings.TrimSpace(parts[i])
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

// Apply takes a string (e.g., a full name) and returns the canonical
// generational suffix if one is found, otherwise returns an empty string.
func (e GenerationalSuffixExtractor) Apply(input string) (string, error) {
	if input == "" {
		return "", nil
	}

	parts := suffixSplitRegex.Split(input, -1)
	// Search from the end
	for i := len(parts) - 1; i >= 0; i-- {
		part := strings.TrimSpace(parts[i])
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

		if isRealWord(part) {
			return "", nil
		}
	}

	return "", nil
}

func (w *GenerationalSuffixWrapper) Apply(input string) (string, error) {
	return w.impl.Apply(input)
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
	_, ok := generationalSuffixes[canon]
	return ok
}

func isRealWord(token string) bool {
	lower := strings.ToLower(token)
	if _, ok := suffixExpansions[lower]; ok {
		return false
	}
	if len(token) <= 3 {
		return false
	}

	// A capitalized mixed case word (starts with Upper, has a Lower)
	hasUpper := false
	hasLower := false
	for _, r := range token {
		if unicode.IsUpper(r) {
			hasUpper = true
		} else if unicode.IsLower(r) {
			hasLower = true
		}
		if hasUpper && hasLower {
			break
		}
	}
	return hasUpper && hasLower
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
