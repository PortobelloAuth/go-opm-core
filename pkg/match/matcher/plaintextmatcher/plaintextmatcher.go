package plaintextmatcher

import (
	"github.com/PortobelloAuth/go-opm-core/pkg/hashing"
	"github.com/PortobelloAuth/go-opm-core/pkg/match"
	"github.com/PortobelloAuth/go-opm-core/pkg/match/matcher/stagedrulematcher"
	"github.com/PortobelloAuth/go-opm-core/pkg/match/matchingrules"
)

var noopHash hashing.Hash

func init() {
	var err error
	noopHash, err = hashing.New("Noop")
	if err != nil {
		panic(err)
	}
}

// PlaintextHashToString converts bytes to string without hashing.
func PlaintextHashToString(b []byte) (string, error) {
	return string(b), nil
}

// Matcher is a wrapper around stagedrulematcher.Matcher that uses plaintext encoding.
type Matcher struct {
	internal *stagedrulematcher.Matcher
}

// New creates a new Matcher using the provided matching rules.
// It uses plaintext encoding and a no-op hash function.
func New(mr *matchingrules.MatchingRules) (*Matcher, error) {
	m, err := stagedrulematcher.New(mr, false, noopHash.HashFunc, []byte{}, PlaintextHashToString)
	if err != nil {
		return nil, err
	}
	return &Matcher{internal: m}, nil
}

// HashDemographics creates HashedDemographics from Demographics by applying the Matcher's RuleSet
// Normalizations and hashing function.
func (m *Matcher) HashDemographics(raw *match.Demographics) (*match.HashedDemographics, error, error) {
	return m.internal.HashDemographics(raw)
}

// Match performs the matching between two HashedDemographics.
func (m *Matcher) Match(calc, comp *match.HashedDemographics) (*match.MatchResult, error) {
	return m.internal.Match(calc, comp)
}
