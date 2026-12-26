package padalts_test

import (
	"testing"

	"github.com/poetic-systems/poem-core/pkg/demographicalts"
	"github.com/poetic-systems/poem-core/pkg/demographicalts/padalts"
)

func gen(n int) demographicalts.DemographicAlternativesFn {
	return func(dv, name string, limit int) []demographicalts.DemographicAlternative {
		a := []demographicalts.DemographicAlternative{{Label: name, Text: dv}}
		for i := 0; i < n; i++ {
			a = append(a, demographicalts.DemographicAlternative{Label: name + "|x", Text: string(rune('a'+i)) + dv, Score: 1})
		}
		return a
	}
}

func TestPadHidesCount(t *testing.T) {
	const bucket = 64
	for _, n := range []int{0, 1, 5, 30, 62, 63, 64} {
		fn, err := padalts.Pad(gen(n), bucket)
		if err != nil {
			t.Fatal(err)
		}
		out := fn("smith", "fam", 0)
		if len(out)%bucket != 0 {
			t.Errorf("n=%d: got %d alternatives, not a multiple of %d", n, len(out), bucket)
		}
		if out[0].Text != "smith" || out[0].Score != 0 {
			t.Errorf("n=%d: identity not first: %+v", n, out[0])
		}
		real := 0
		for _, a := range out {
			if a.Label != "fam|pad" {
				real++
			}
		}
		if real != n+1 {
			t.Errorf("n=%d: kept %d real alternatives, want %d", n, real, n+1)
		}
	}
}

func TestPadShufflesAndDecoysUnique(t *testing.T) {
	fn, _ := padalts.Pad(gen(20), 64)
	seen := map[string]bool{}
	for _, a := range fn("jones", "fam", 0) {
		if seen[a.Text] {
			t.Fatalf("duplicate text %q", a.Text)
		}
		seen[a.Text] = true
	}
	same := true
	first := fn("jones", "fam", 0)
	second := fn("jones", "fam", 0)
	for i := 1; i < 21; i++ {
		if first[i].Text != second[i].Text {
			same = false
		}
	}
	if same {
		t.Error("two runs produced identical order")
	}
}

func TestPadRejectsBadBucket(t *testing.T) {
	if _, err := padalts.Pad(gen(1), 0); err == nil {
		t.Error("want error for bucket 0")
	}
}
