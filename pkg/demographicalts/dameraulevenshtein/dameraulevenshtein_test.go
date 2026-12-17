package dameraulevenshtein_test

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/PortobelloAuth/go-opm-core/pkg/demographicalts"
)

func TestSmithDistance1Edits(t *testing.T) {
	fn, err := demographicalts.New("dameraulevenshtein-1-5")
	if err != nil {
		t.Fatalf("New(dameraulevenshtein-1-5): %s", err)
	}

	const in = "smith"
	out := fn(in, "name", 0)
	if len(out) < 2 {
		t.Fatalf("expected edits for %q, got %#v", in, out)
	}
	if out[0].Label != "name" || out[0].Text != in || out[0].Score != 0 {
		t.Fatalf("identity alternative = %+v", out[0])
	}

	got := map[string]demographicalts.DemographicAlternative{}
	for i, alt := range out {
		if prev, dup := got[alt.Text]; dup {
			t.Errorf("duplicate text %q at %d and earlier label %q", alt.Text, i, prev.Label)
		}
		got[alt.Text] = alt
		if i == 0 {
			continue
		}
		if alt.Label != "name|dameraulevenshtein" {
			t.Errorf("edit %q label = %q", alt.Text, alt.Label)
		}
		if alt.Score != 1 {
			t.Errorf("edit %q score = %d", alt.Text, alt.Score)
		}
		if alt.Text == in {
			t.Errorf("original string emitted again as an edit")
		}
	}

	// substitution, insertion, deletion, adjacent transposition
	for _, want := range []string{
		"smyth",  // substitution i -> y
		"smiath", // insertion of a
		"smit",   // deletion of h
		"mith",   // deletion of s
		"smtih",  // adjacent transposition of i and t
		"smiht",  // adjacent transposition of t and h
		"sm th",  // substitution i -> space
		"sm1th",  // substitution i -> digit
		"0smith", // insertion of a digit
		"smith ", // insertion of a space
	} {
		alt, ok := got[want]
		if !ok {
			t.Errorf("missing distance-1 alternative %q", want)
			continue
		}
		if alt.Score != 1 {
			t.Errorf("%q score = %d, want 1", want, alt.Score)
		}
	}

	// distance 2, a non-adjacent swap, and a letter outside the alphabet
	for _, absent := range []string{
		"smyht", // substitution i -> y plus transposition of th
		"smi",   // two deletions
		"imsth", // non-adjacent transposition of s and i
		"Smith", // uppercase is not in the alphabet
	} {
		if _, ok := got[absent]; ok {
			t.Errorf("produced %q, which is not a single Damerau-Levenshtein edit", absent)
		}
	}
}

func TestBelowMinLength(t *testing.T) {
	fn, err := demographicalts.New("dameraulevenshtein-1-5")
	if err != nil {
		t.Fatal(err)
	}

	// 2 less than minLength should produce only the identity
	for _, in := range []string{"cue", "abé", ""} {
		out := fn(in, "street", 0)
		if len(out) != 1 || out[0].Text != in || out[0].Label != "street" || out[0].Score != 0 {
			t.Errorf("%q (%d runes) = %#v, want only the identity alternative", in, len([]rune(in)), out)
		}
	}

	// 1 less than minLength should produce only the identity and insertions
	testcases := []struct {
		in          string
		expectedLen int
	}{{"smit", 182}, {"abcé", 183}}

	for _, tc := range testcases {
		out := fn(tc.in, "street", 0)
		if len(out) != tc.expectedLen || out[0].Text != tc.in || out[0].Label != "street" || out[0].Score != 0 {
			t.Errorf("%q (%d runes, 1 less than minLength) = %d alternatives; want only the identity and insertion alternatives", tc.in, len([]rune(tc.in)), len(out))
		}
	}

	// default minLength is 5 when the piece is omitted
	defaults, err := demographicalts.New("dameraulevenshtein")
	if err != nil {
		t.Fatal(err)
	}
	if out := defaults("cat", "street", 0); len(out) != 1 {
		t.Errorf("default specifier edited a 3-rune string: %#v", out)
	}
	if out := defaults("smit", "street", 0); len(out) != 182 {
		t.Errorf("default specifier produced an unexpected number of insertions for a 4-rune string: %d", len(out))
	}
	if out := defaults("smith", "street", 0); len(out) < 2 {
		t.Errorf("default specifier produced no edits for a 5-rune string")
	}

	// length == minLength is edited; length below it is not
	shorter, err := demographicalts.New("dameraulevenshtein-1-4")
	if err != nil {
		t.Fatal(err)
	}
	at := shorter("smit", "name", 0)
	if _, ok := index(at)["mit"]; !ok {
		t.Errorf("minLength 4 should delete from %q, got %d alternatives", "smit", len(at))
	}
	if out := shorter("smi", "name", 0); len(out) != 146 {
		t.Errorf("3-rune string with minLength 4 = %d alternatives", len(out))
	}
}

func TestNonASCIIRuneIsOneRune(t *testing.T) {
	// "abcé" is 4 runes and 5 bytes. A byte length would cross minLength 5.
	const short = "abcé"
	if len(short) != 5 || len([]rune(short)) != 4 {
		t.Fatalf("setup: %q is %d bytes and %d runes", short, len(short), len([]rune(short)))
	}

	fn, err := demographicalts.New("dameraulevenshtein-1-5")
	if err != nil {
		t.Fatal(err)
	}
	if out := fn(short, "name", 0); len(out) != 183 || out[0].Text != short {
		t.Fatalf("4-rune string %q = %d alternatives; want identity and insertions only", short, len(out))
	}

	// í is one rune (two bytes). Deletion, substitution, and transposition
	// must move that whole rune.
	const accented = "smíth"
	if len([]rune(accented)) != 5 || len(accented) != 6 {
		t.Fatalf("setup: %q is %d bytes and %d runes", accented, len(accented), len([]rune(accented)))
	}
	out := fn(accented, "name", 0)
	got := index(out)
	for _, want := range []string{
		"smth",  // deletion of í
		"smith", // substitution í -> i
		"smtíh", // adjacent transposition of í and t
		"símth", // adjacent transposition of m and í
	} {
		if _, ok := got[want]; !ok {
			t.Errorf("missing rune-oriented edit %q", want)
		}
	}
	for _, alt := range out {
		if !utf8.ValidString(alt.Text) {
			t.Errorf("invalid UTF-8 alternative %q", alt.Text)
		}
	}
	if del, ok := got["smth"]; ok && len([]rune(del.Text)) != 4 {
		t.Errorf("deleting í from %q produced %d runes", accented, len([]rune(del.Text)))
	}

	// 😀 is one rune and four bytes.
	const emoji = "ab😀cd"
	if len([]rune(emoji)) != 5 {
		t.Fatalf("setup: %q is %d runes", emoji, len([]rune(emoji)))
	}
	emojiOut := index(fn(emoji, "name", 0))
	for _, want := range []string{"abcd", "abxcd", "abc😀d"} {
		if _, ok := emojiOut[want]; !ok {
			t.Errorf("missing rune-oriented edit %q of %q", want, emoji)
		}
	}
	// four runes, seven bytes: byte length would look long enough to edit
	const shortEmoji = "abc😀"
	if len([]rune(shortEmoji)) != 4 || len(shortEmoji) < 5 {
		t.Fatalf("setup: %q is %d bytes and %d runes", shortEmoji, len(shortEmoji), len([]rune(shortEmoji)))
	}
	if out := fn(shortEmoji, "name", 0); len(out) != 183 {
		t.Errorf("%q = %d alternatives, want identity and insertions only", shortEmoji, len(out))
	}
}

func TestUnsupportedDistance(t *testing.T) {
	unsupported := []string{
		"dameraulevenshtein-0",
		"dameraulevenshtein-2",
		"dameraulevenshtein-2-5",
		"dameraulevenshtein-3-5",
	}
	for _, spec := range unsupported {
		_, err := demographicalts.New(spec)
		if err == nil {
			t.Errorf("New(%q) succeeded, want an error", spec)
			continue
		}
		if !strings.Contains(err.Error(), "not supported") {
			t.Errorf("New(%q) error = %q", spec, err)
		}
	}
}

func TestInvalidSpecifiers(t *testing.T) {
	invalid := []string{
		"dameraulevenshtein-",
		"dameraulevenshtein-abc",
		"dameraulevenshtein-abc-5",
		"dameraulevenshtein-1-xyz",
		"dameraulevenshtein-1-",
	}
	for _, spec := range invalid {
		_, err := demographicalts.New(spec)
		if err == nil {
			t.Errorf("New(%q) succeeded, want an error", spec)
			continue
		}
		if !strings.Contains(err.Error(), "not a number") {
			t.Errorf("New(%q) error = %q", spec, err)
		}
	}

	for _, spec := range []string{"dameraulevenshtein", "dameraulevenshtein-1", "dameraulevenshtein-1-5"} {
		if _, err := demographicalts.New(spec); err != nil {
			t.Errorf("New(%q): %s", spec, err)
		}
	}
}

func TestLimit(t *testing.T) {
	fn, err := demographicalts.New("dameraulevenshtein-1-5")
	if err != nil {
		t.Fatal(err)
	}

	all := fn("smith", "name", 0)
	if len(all) < 2 || all[0].Score != 0 {
		t.Fatalf("limit 0 = %#v", all[:min(1, len(all))])
	}
	if len(fn("smith", "name", -3)) != len(all) {
		t.Errorf("negative limit filtered edits")
	}

	onlyID := fn("smith", "name", 1)
	if len(onlyID) != 1 || onlyID[0].Text != "smith" || onlyID[0].Score != 0 {
		t.Errorf("limit 1 = %#v, want identity only", onlyID)
	}

	if got := fn("smith", "name", 2); len(got) != len(all) {
		t.Errorf("limit 2 returned %d alternatives, want %d", len(got), len(all))
	}
}

func TestNeighborhoodMatchesSingleEdits(t *testing.T) {
	fn, err := demographicalts.New("dameraulevenshtein-1-0")
	if err != nil {
		t.Fatal(err)
	}

	for _, in := range []string{"smith", "aaaaa", "bookk", "ab cd", "smíth", "a b"} {
		out := fn(in, "name", 0)
		if len(out) == 0 || out[0].Text != in || out[0].Score != 0 {
			t.Errorf("%q identity = %#v", in, out)
			continue
		}
		got := map[string]struct{}{}
		for _, alt := range out[1:] {
			got[alt.Text] = struct{}{}
			if alt.Score != 1 || alt.Label != "name|dameraulevenshtein" {
				t.Errorf("%q edit %+v", in, alt)
			}
		}
		if len(got) != len(out)-1 {
			t.Errorf("%q produced duplicate edits", in)
		}
		want := singleEdits(in)
		missing, extra := diff(want, got)
		if len(missing) > 0 || len(extra) > 0 {
			t.Errorf("%q missing %d e.g. %q extra %d e.g. %q (got %d want %d)",
				in, len(missing), first(missing), len(extra), first(extra), len(got), len(want))
		}
	}
}

// singleEdits is an independent enumeration of the distance-1 neighborhood.
func singleEdits(s string) map[string]struct{} {
	runes := []rune(s)
	out := map[string]struct{}{}
	add := func(buf []rune) {
		text := string(buf)
		if text != s {
			out[text] = struct{}{}
		}
	}

	for i := range runes {
		buf := make([]rune, 0, len(runes)-1)
		buf = append(buf, runes[:i]...)
		buf = append(buf, runes[i+1:]...)
		add(buf)
	}
	for i := 0; i <= len(runes); i++ {
		for _, c := range editAlphabet {
			buf := make([]rune, 0, len(runes)+1)
			buf = append(buf, runes[:i]...)
			buf = append(buf, c)
			buf = append(buf, runes[i:]...)
			add(buf)
		}
	}
	for i, r := range runes {
		for _, c := range editAlphabet {
			if c == r {
				continue
			}
			buf := append([]rune(nil), runes...)
			buf[i] = c
			add(buf)
		}
	}
	for i := 0; i < len(runes)-1; i++ {
		if runes[i] == runes[i+1] {
			continue
		}
		buf := append([]rune(nil), runes...)
		buf[i], buf[i+1] = buf[i+1], buf[i]
		add(buf)
	}
	return out
}

const editAlphabet = "abcdefghijklmnopqrstuvwxyz0123456789 "

func index(alts []demographicalts.DemographicAlternative) map[string]demographicalts.DemographicAlternative {
	m := make(map[string]demographicalts.DemographicAlternative, len(alts))
	for _, alt := range alts {
		m[alt.Text] = alt
	}
	return m
}

func diff(want, got map[string]struct{}) (missing, extra []string) {
	for s := range want {
		if _, ok := got[s]; !ok {
			missing = append(missing, s)
		}
	}
	for s := range got {
		if _, ok := want[s]; !ok {
			extra = append(extra, s)
		}
	}
	slices.Sort(missing)
	slices.Sort(extra)
	return missing, extra
}

func first(ss []string) string {
	if len(ss) == 0 {
		return ""
	}
	return ss[0]
}
