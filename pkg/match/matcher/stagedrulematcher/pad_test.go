package stagedrulematcher_test

import (
	"slices"
	"testing"

	"github.com/PortobelloAuth/go-opm-core/pkg/demographicalts/dameraulevenshtein"
	"github.com/PortobelloAuth/go-opm-core/pkg/hashing"
	"github.com/PortobelloAuth/go-opm-core/pkg/match"
	"github.com/PortobelloAuth/go-opm-core/pkg/match/matcher/plaintextmatcher"
	"github.com/PortobelloAuth/go-opm-core/pkg/match/matcher/stagedrulematcher"
	"github.com/PortobelloAuth/go-opm-core/pkg/match/matchingrules"
	"github.com/PortobelloAuth/go-opm-core/pkg/rules"
)

func TestNextPowerOfTwo(t *testing.T) {
	for in, want := range map[int]int{0: 0, 1: 1, 2: 2, 3: 4, 4: 4, 5: 8, 75: 128, 128: 128, 129: 256} {
		if got := stagedrulematcher.NextPowerOfTwo(in); got != want {
			t.Errorf("NextPowerOfTwo(%d) = %d, want %d", in, got, want)
		}
	}
}

// Issue #45: the number and order of hashes must not reveal the length of the value.
func TestPadAndShuffleHashes(t *testing.T) {
	dl := dameraulevenshtein.Distance1(0)
	mr, _ := matchingrules.New([]matchingrules.Stage{{
		Name: "family",
		Rules: rules.RuleSet{Rules: []rules.Rule{
			{Label: "family", Components: []rules.RuleDemographic{
				{Label: "family", Keys: []string{"family"}, Alternatives: dl},
			}},
		}},
		Requires: []string{},
	}})
	noop, _ := hashing.New("Noop")
	build := func(pad func(int) int) *stagedrulematcher.Matcher {
		m, err := stagedrulematcher.New(mr, false, noop.HashFunc, []byte{}, plaintextmatcher.PlaintextHashToString)
		if err != nil {
			t.Fatal(err)
		}
		m.PadHashes = pad
		return m
	}
	hash := func(m *stagedrulematcher.Matcher, v string) *match.HashedDemographics {
		h, _, err := m.HashDemographics(&match.Demographics{Raw: map[string]string{"family": v}})
		if err != nil {
			t.Fatal(err)
		}
		return h
	}

	// the key holding the distance-1 alternatives (the biggest list)
	key := ""
	plain := build(nil)
	for k, hs := range hash(plain, "smith").Hashes {
		if key == "" || len(hs) > len(hash(plain, "smith").Hashes[key]) {
			key = k
		}
	}
	padded := build(stagedrulematcher.NextPowerOfTwo)

	real := hash(plain, "smith").Hashes[key]
	got := hash(padded, "smith").Hashes[key]
	if want := stagedrulematcher.NextPowerOfTwo(len(real)); len(got) != want {
		t.Fatalf("padded to %d hashes, want %d (real %d)", len(got), want, len(real))
	}
	if len(got) <= len(real) {
		t.Fatalf("test needs real count (%d) below its bucket", len(real))
	}
	for _, h := range real {
		if !slices.Contains(got, h) {
			t.Errorf("real hash %q missing after padding", h)
		}
	}

	// values of different length with the same bucket are indistinguishable by count
	if a, b := len(hash(padded, "smith").Hashes[key]), len(hash(padded, "smyth").Hashes[key]); a != b {
		t.Errorf("same-length values got %d and %d hashes", a, b)
	}

	// decoys are random: two runs share the real hashes but not the decoys
	other := hash(padded, "smith").Hashes[key]
	decoys := func(hs []string) (d []string) {
		for _, h := range hs {
			if !slices.Contains(real, h) {
				d = append(d, h)
			}
		}
		return
	}
	for _, d := range decoys(got) {
		if slices.Contains(other, d) {
			t.Errorf("decoy %q repeated across runs", d)
		}
	}

	// padded hashes still match the same value and not another
	if r, err := padded.Match(hash(padded, "smith"), hash(padded, "smith")); err != nil || !r.Matched {
		t.Errorf("padded smith vs smith: matched=%v err=%v", r != nil && r.Matched, err)
	}
	if r, err := padded.Match(hash(padded, "smith"), hash(padded, "jones")); err != nil || r.Matched {
		t.Errorf("padded smith vs jones: matched=%v err=%v", r != nil && r.Matched, err)
	}

	// order is shuffled: generation order must not survive in at least one of 20 runs
	same := true
	for i := 0; i < 20 && same; i++ {
		same = slices.Equal(hash(plain, "smith").Hashes[key], real)
	}
	if same {
		t.Errorf("hash order identical across 20 runs; not shuffled")
	}
}
