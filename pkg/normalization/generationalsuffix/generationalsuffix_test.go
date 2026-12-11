package generationalsuffix

import (
	"testing"
)

func TestApply(t *testing.T) {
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
		{"Jr., MD", "jr"},
		{"Jr III", "jr"},
		{"Jr/Sr", "jr"},
		{"Jr-MD", "jr"},
		{"the second", "ii"},
		{"MD, PhD", ""},
		{"II, III", "ii"},
		{"1st, 2nd", "i"},
		{"X, XI", "x"},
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

func TestNew(t *testing.T) {
	_, err := New("generationalsuffix")
	if err != nil {
		t.Errorf("New(\"generationalsuffix\") returned error: %v", err)
	}

	_, err = New("wrong")
	if err == nil {
		t.Error("New(\"wrong\") should have returned error")
	}
}
