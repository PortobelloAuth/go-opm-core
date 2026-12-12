package generationalsuffix

import (
	"testing"
)

func TestGenerationalsuffix_Apply(t *testing.T) {
	g, _ := New("generationalsuffix")

	tests := []struct {
		input    string
		expected string
	}{
		{"jr", "jr"},
		{"Junior", "jr"},
		{"JNR", "jr"},
		{"sr", "sr"},
		{"Senior", "sr"},
		{"SNR", "sr"},
		{"i", "i"},
		{"1st", "i"},
		{"First", "i"},
		{"ii", "ii"},
		{"2nd", "ii"},
		{"Second", "ii"},
		{"iii", "iii"},
		{"3rd", "iii"},
		{"Third", "iii"},
		{"iv", "iv"},
		{"4th", "iv"},
		{"Fourth", "iv"},
		{"v", "v"},
		{"5th", "v"},
		{"Fifth", "v"},
		{"vi", "vi"},
		{"6th", "vi"},
		{"Sixth", "vi"},
		{"vii", "vii"},
		{"7th", "vii"},
		{"Seventh", "vii"},
		{"viii", "viii"},
		{"8th", "viii"},
		{"Eighth", "viii"},
		{"ix", "ix"},
		{"9th", "ix"},
		{"Ninth", "ix"},
		{"x", "x"},
		{"10th", "x"},
		{"Tenth", "x"},
		{"2d", "ii"},
		{"3d", "iii"},
		{"esq", ""},
		{"MD", ""},
		{"PhD", ""},
		{"do", ""},
		{"dds", ""},
		{"", ""},
		{"Jr., MD", "md"}, // Wait, MD is NOT a generational suffix.
		// If I search from the end of ["Jr", "MD"], I get MD (not suffix), then Jr (suffix).
		// So it should return "jr". My previous test expectation was wrong.
	}

	// Let's re-evaluate the "Jr., MD" case with the new logic.
	// parts = ["Jr", "MD"]
	// reverse: "MD", "Jr"
	// 1. "MD" -> not suffix.
	// 2. "Jr" -> suffix! returns "jr".
	// So "Jr., MD" should return "jr".

	// Let's redo the test cases carefully.
	tests = []struct {
		input    string
		expected string
	}{
		{"jr", "jr"},
		{"Junior", "jr"},
		{"JNR", "jr"},
		{"sr", "sr"},
		{"Senior", "sr"},
		{"SNR", "sr"},
		{"i", "i"},
		{"1st", "i"},
		{"First", "i"},
		{"ii", "ii"},
		{"2nd", "ii"},
		{"Second", "ii"},
		{"iii", "iii"},
		{"3rd", "iii"},
		{"Third", "iii"},
		{"iv", "iv"},
		{"4th", "iv"},
		{"Fourth", "iv"},
		{"v", "v"},
		{"5th", "v"},
		{"Fifth", "v"},
		{"vi", "vi"},
		{"6th", "vi"},
		{"Sixth", "vi"},
		{"vii", "vii"},
		{"7th", "vii"},
		{"Seventh", "vii"},
		{"viii", "viii"},
		{"8th", "viii"},
		{"Eighth", "viii"},
		{"ix", "ix"},
		{"9th", "ix"},
		{"Ninth", "ix"},
		{"x", "x"},
		{"10th", "x"},
		{"Tenth", "x"},
		{"2d", "ii"},
		{"3d", "iii"},
		{"esq", ""},
		{"MD", ""},
		{"PhD", ""},
		{"do", ""},
		{"dds", ""},
		{"", ""},
		{"Jr., MD", "jr"}, // MD is not generational, so it skips to Jr.
		{"Jr III", "iii"}, // Searches from end, finds III.
		{"Jr/Sr", "sr"},   // Searches from end, finds Sr.
		{"Jr-MD", "jr"},   // MD is not generational, skips to Jr.
		{"the second", "ii"},
		{"MD, PhD", ""},
		{"II, III", "iii"}, // Searches from end, finds III.
		{"1st, 2nd", "ii"}, // Searches from end, finds 2nd -> ii.
		{"X, XI", "xi"},    // Searches from end, finds XI -> xi.
		{"something-else", ""},
	}

	for _, tt := range tests {
		got, err := g.Apply(tt.input)
		if err != nil {
			t.Errorf("Apply(%q) returned error: %v", tt.input, err)
			continue
		}
		if got != tt.expected {
			t.Errorf("Apply(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestGenerationalSuffixExtractor_Apply(t *testing.T) {
	e, _ := New("generationalsuffix-extractor")

	tests := []struct {
		input    string
		expected string
	}{
		// Basic suffixes at the end
		{"John Smith, Jr", "jr"},
		{"John Smith III", "iii"},
		{"John Smith V", "v"},
		{"John Smith 2nd", "ii"},
		{"John Smith 10th", "x"},

		// Multiple suffixes (should return the last one that is generational)
		{"John Smith, Jr, MD", "jr"},
		{"John Smith, MD, Jr", "jr"},
		{"John Smith, II, III", "iii"},

		// Searching from the end, finding nothing
		{"John Smith", ""},
		{"John Smith, MD", ""},
		{"John Smith, PhD", ""},
		{"John Smith, Esq", ""},

		// Heuristic: stop on "real word"
		{"Smith, Jr", "jr"},
		{"Smith, MD, Jr", "jr"},
		{"Smith, MD", ""},          // MD is short, doesn't trigger real word stop. But no suffix found.
		{"Smith, MD, Johnson", ""}, // Johnson is real word. Stops before MD.
		{"Xi Smith", ""},           // Smith is real word. Stops.

		// Edge cases
		{"", ""},
		{"the second", "ii"},
		{"1st", "i"},
		{"J.R.", ""},
	}

	for _, tt := range tests {
		got, err := e.Apply(tt.input)
		if err != nil {
			t.Errorf("Apply(%q) returned error: %v", tt.input, err)
			continue
		}
		if got != tt.expected {
			t.Errorf("Apply(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestNew(t *testing.T) {
	_, err := New("generationalsuffix")
	if err != nil {
		t.Errorf("New(\"generationalsuffix\") returned error: %v", err)
	}

	_, err = New("wrong")
	if err == nil {
		t.Error("New(\"wrong\") should have returned error")
	}

	_, err = New("generationalsuffix-extractor")
	if err != nil {
		t.Errorf("New(\"generationalsuffix-extractor\") returned error: %v", err)
	}

	_, err = New("wrong-extractor")
	if err == nil {
		t.Error("New(\"wrong-extractor\") should have returned error")
	}
}
