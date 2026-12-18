package stagedrulematcher

import (
	"errors"
	"fmt"
	"math"
	"math/bits"
	"slices"

	"github.com/PortobelloAuth/go-opm-core/pkg/demographicalts"
	"github.com/PortobelloAuth/go-opm-core/pkg/hashing"
	"github.com/PortobelloAuth/go-opm-core/pkg/match"
	"github.com/PortobelloAuth/go-opm-core/pkg/match/matchingrules"
	"github.com/PortobelloAuth/go-opm-core/pkg/normalization"
	"github.com/PortobelloAuth/go-opm-core/pkg/randbytes"
)

// Matcher is a match.Matcher with the various fields that used to be in HashedDemographics
// to try to make the Match algorithm sufficiently general. It implements a matcher that checks
// stages. Each stage has a potentially empty list of previous stages that it requires.
// HashedDemographics is built up with per-rule hashes like rulematcher.go. Each stage is
// checked to see if there is any hash for it and if there is a match.
type Matcher struct {
	HashAlgorithm hashing.HashFunc
	HashLabels    bool
	Salt          []byte
	Encode        func([]byte) (string, error)
	MatchingRules *matchingrules.MatchingRules
	// PadHashes, if set, maps the number of real hashes for a label to the number to send. The
	// difference is filled with decoy hashes of random values, which can never match, so the count
	// no longer reveals the length of the source demographic. See NextPowerOfTwo. nil sends the
	// real count.
	PadHashes func(n int) int
}

// NextPowerOfTwo is a PadHashes bucket function that rounds n up to the next power of two.
func NextPowerOfTwo(n int) int {
	if n <= 1 {
		return n
	}
	return 1 << bits.Len(uint(n-1))
}

func New(mr *matchingrules.MatchingRules, hashlabels bool, h hashing.HashFunc, s []byte, enc func([]byte) (string, error)) (*Matcher, error) {
	return &Matcher{
		HashAlgorithm: h,
		HashLabels:    hashlabels,
		Salt:          s,
		Encode:        enc,
		MatchingRules: mr,
	}, nil
}

type RuleValuePartial struct {
	Stage        string
	Label        string
	MatchLabels  []string
	Value        string
	BlockingAlt  bool
	IsConstraint bool
}

func rvpLabelFn(sep string) func(prefix, lbl string) string {
	return func(prefix, lbl string) string {
		return fmt.Sprintf("%s%s%s", prefix, sep, lbl)
	}
}

func (m *Matcher) hashAndEncode(v string) (string, error) {
	hashbytes, err := m.HashAlgorithm(v, m.Salt)
	if err != nil {
		return "", fmt.Errorf("hashing error: %w", err)
	}
	hashv, err := m.Encode(hashbytes)
	if err != nil {
		return "", fmt.Errorf("encoding error: %w", err)
	}
	return hashv, nil
}

func (m *Matcher) padAndShuffle(hl []string) ([]string, error) {
	if m.PadHashes != nil {
		for want := m.PadHashes(len(hl)); len(hl) < want; {
			decoy, err := randbytes.RandomBytes(16)
			if err != nil {
				return nil, err
			}
			h, err := m.hashAndEncode(string(decoy))
			if err != nil {
				return nil, err
			}
			hl = append(hl, h)
		}
	}
	for i := len(hl) - 1; i > 0; i-- {
		j, err := randbytes.RandomIntn(i + 1)
		if err != nil {
			return nil, err
		}
		hl[i], hl[j] = hl[j], hl[i]
	}
	return hl, nil
}

// HashDemographics creates HashedDemographics from Demographics by applying the Matcher's RuleSet
// Normalizations and hashing function. Only demographics identified in the RuleSet are set in the
// resulting HashedDemographics Hashes map.
func (m *Matcher) HashDemographics(raw *match.Demographics) (*match.HashedDemographics, error, error) {
	return m.HashStages(raw, nil)
}

// HashStages creates HashedDemographics from Demographics by applying the Matcher's RuleSet
// Normalizations and hashing function for the specified stages. If stageNames is nil or empty,
// all stages are used.
func (m *Matcher) HashStages(raw *match.Demographics, stageNames []string) (*match.HashedDemographics, error, error) {
	// walk the RuleSet tree collecting the demographic keys and Normlizations that need to be applied. Prefix
	// the Rule.Label to demographics so that hashes for different rules are mapped appropriately.

	flatrules, err := m.MatchingRules.GetRulesForStages(stageNames)
	if err != nil {
		return nil, nil, fmt.Errorf("unable to get rules for stages: %w", err)
	}

	hashErrors := make([]error, 0)
	hashes := map[string][]string{}
	labelhashes := map[string][]RuleValuePartial{}
	for _, fmr := range flatrules {
		flatrule := fmr.Rule
		// a list of the rule inputs so far
		partials := make([]RuleValuePartial, 0)
		componentspresent := 0

		for _, rd := range flatrule.Components {
			var alts []demographicalts.DemographicAlternative

			for _, demokey := range rd.Keys {
				v, ok := raw.Raw[demokey]
				if ok && len(v) > 0 {
					normv := v
					if rd.Normalizations != nil {
						var norm = normalization.Normalization(rd.Normalizations)
						with, ok := norm.(normalization.ContextualNormalization)
						if ok {
							norm = with.WithContext(func(s string) (string, bool) {
								v, ok := raw.Raw[s]
								return v, ok
							})
						}
						var err error
						normv, err = norm.Apply(v)
						if err != nil {
							hashErrors = append(hashErrors, fmt.Errorf("error normalizing %q for %q: %w", demokey, flatrule.Label, err))
							continue
						}
					}

					if len(normv) < 1 {
						// empty normalized values MUST NOT be compared. DO NOT hash them.
						// demographicalts as implemented here depend on the normalized value.
						continue
					}

					altFn := demographicalts.IdentityDemographicAlternativesFn
					if rd.Alternatives != nil {
						altFn = rd.Alternatives
					}

					demokeyalts := altFn(normv, rd.Label, rd.Limit)
					for _, dka := range demokeyalts {
						if len(dka.MayMatch) == 0 {
							dka.MayMatch = []string{rd.Label}
						}
						// NOTE: append each dka here so that our default MayMatch doesn't get lost
						alts = append(alts, dka)
					}
				}
			}

			seenalts := map[string][]string{}
			thiscomponentpresent := false
			// For each alt and each partial (if there are any) add a new partial
			newpartials := slices.Collect(func(yield func(RuleValuePartial) bool) {
				for _, a := range alts {
					if a.Text == "" {
						// empty DemographicAlt values also MUST NOT be compared. DO NOT hash them.
						continue
					}
					altlist, found := seenalts[a.Label]
					if !found {
						altlist = make([]string, 0)
					}
					if slices.Contains(altlist, a.Text) {
						// no need to create a duplicate
						continue
					}
					// record that we've now seen this combination of Label and Text
					altlist = append(altlist, a.Text)
					seenalts[a.Label] = altlist

					thiscomponentpresent = true

					// NOTE: a.Label here is the DemographicAlt label, not just the component label.
					// This presents multiple challenges for us:
					//   1. a.Label isn't available in the Match() method where we don't have the actual
					//      demographics
					//   2. a.Label isn't unique, many DemographicAlt values may share it
					//
					// We address these challenges by storing all of the hashes for a label in a list and
					// by passing the RuleValuePartials in a similar list in HashDemographics.Aux. This
					// allows us to determine if the comp hashes are intended to be a blocking or a fully
					// matching comparison.
					// NOTE: the RuleValuePartial labels are also used to generate the keys in
					// HashDemographics. We do not want duplicates. If two rules generate the same label
					// they also depend on the same components and DemographicAlts, therefore they have the
					// same value. Rules with the same components are discouraged.
					// NOTE: if BlockingAlt is true, this demographic alt may only be used for a potential
					// match, not a conclusive match.

					// Populate MatchLabels []string in RuleValuePartial using the labels that the
					// DemographicAlternativesFn says the alternative may match.
					// This will result in a profusion of rule labels (cartesian product of each
					// alternative's acceptable matches) but these don't go over the wire, so it should be
					// workable.

					labelFn := rvpLabelFn("%")
					if len(partials) == 0 {
						rvplabel := labelFn(flatrule.Label, a.Label)
						if !yield(RuleValuePartial{
							Stage: fmr.Stage,
							Label: rvplabel,
							MatchLabels: slices.Collect(func(yield func(string) bool) {
								for _, ml := range a.MayMatch {
									if !yield(labelFn(flatrule.Label, ml)) {
										return
									}
								}
							}),
							Value:        a.Text,
							BlockingAlt:  a.Score == math.MaxInt16,
							IsConstraint: flatrule.IsConstraint,
						}) {
							return
						}
					} else {
						labelFn = rvpLabelFn(":")
						for _, p := range partials {
							rvplabel := labelFn(p.Label, a.Label)
							if !yield(RuleValuePartial{
								Stage: fmr.Stage,
								Label: rvplabel,
								MatchLabels: slices.Collect(func(yield func(string) bool) {
									for _, ml := range a.MayMatch {
										for _, pmm := range p.MatchLabels {
											if !yield(labelFn(pmm, ml)) {
												return
											}
										}
									}
								}),
								Value:        fmt.Sprintf("%s|%s", p.Value, a.Text),
								BlockingAlt:  p.BlockingAlt || a.Score == math.MaxInt16,
								IsConstraint: flatrule.IsConstraint,
							}) {
								return
							}
						}
					}
				}
			})

			if thiscomponentpresent {
				componentspresent++
				partials = newpartials
			} else {
				// no trustworthy values for the component means we must abandon the rule
				// stop iterating through flatrule.Components
				break
			}
		}

		if componentspresent != len(flatrule.Components) {
			// don't add hashes for rules that didn't have all of their components
			continue
		}

		for _, p := range partials {
			hashv, err := m.hashAndEncode(p.Value)
			if err != nil {
				hashErrors = append(hashErrors, fmt.Errorf("error hashing %q for %q: %w", p.Label, flatrule.Label, err))
				continue
			}

			hashkey := p.Label
			if m.HashLabels {
				hashkey, err = m.hashAndEncode(p.Label)
				if err != nil {
					hashErrors = append(hashErrors, fmt.Errorf("error hashing key %q for %q: %w", p.Label, flatrule.Label, err))
					continue
				}
			}
			labelhashes[hashkey] = append(labelhashes[hashkey], p)

			existing, ok := hashes[hashkey]
			if !ok {
				existing = make([]string, 0)
			}
			if !slices.Contains(existing, hashv) {
				existing = append(existing, hashv)
				hashes[hashkey] = existing
			}
		}
	}

	// the order of the hashes within a label reveals the order the alternatives were generated in
	// (so, for example, which characters were deleted), and their number reveals the length of the
	// value, so decoy-pad and shuffle each label's list.
	for k, hl := range hashes {
		padded, err := m.padAndShuffle(hl)
		if err != nil {
			return nil, nil, fmt.Errorf("unable to pad hashes for %q: %w", k, err)
		}
		hashes[k] = padded
	}

	return &match.HashedDemographics{
		Matcher: m,
		Hashes:  hashes,
		Aux:     labelhashes,
	}, errors.Join(hashErrors...), nil
}

func (m *Matcher) Match(calc, comp *match.HashedDemographics) (*match.MatchResult, error) {
	ruledetail := make(map[string]bool)
	constraintdetail := make(map[string]bool)
	stagedetail := make(map[string]bool)
	matchedStages := make(map[string]bool)
	blockingMatchedStages := make(map[string]bool)
	knownStages := make(map[string]bool)
	constraintViolatedStages := make(map[string]bool)

	// calc.Aux carries the Matcher-specific and data dependent information about the hashes
	// generated by the stages and rules.
	labelhashes, ok := calc.Aux.(map[string][]RuleValuePartial)
	if !ok {
		labelhashes = map[string][]RuleValuePartial{}
	}

	// 1. Identify which rules matched, failed, or are unknown based on presence in comp.Hashes
	for labelhash := range calc.Hashes {
		partials, ok := labelhashes[labelhash]
		if !ok {
			// This should not occur!
			return nil, fmt.Errorf("no RuleValue information for calculated hash %q", labelhash)
		}

		comphashes, existsInComp := comp.Hashes[labelhash]
		if !existsInComp {
			// The sender sent nothing for this label
			continue
		}

		matchedInComp := false
		// for the partials that apply to this label hash
		for _, p := range partials {
			partialmatched := false
			// loop over the match labels
			for _, ml := range p.MatchLabels {
				var err error
				hashkey := ml
				if m.HashLabels {
					hashkey, err = m.hashAndEncode(ml)
					if err != nil {
						return nil, err
					}
				}

				// get the match label's rulehashes from calc
				rulehashes := calc.Hashes[hashkey]
				for _, rh := range rulehashes {
					if slices.Contains(comphashes, rh) {
						partialmatched = true
						break
					}
				}
			}

			// A partial with this labelhash successfully
			// matched with comp. Mark it as a success.
			// DO NOT break in case we have only had a blocking
			// match so far but could have a confirmed match.
			if partialmatched {
				matchedInComp = true
				if p.BlockingAlt {
					blockingMatchedStages[p.Stage] = true
				} else {
					matchedStages[p.Stage] = true
				}
				knownStages[p.Stage] = true
				ruledetail[p.Label] = true
				if m.HashLabels {
					ruledetail[labelhash] = true
				}
				if p.IsConstraint {
					constraintdetail[labelhash] = true
				}
			}
		}

		// none of the partials with this labelhash successfully
		// matched with comp. Mark it as a failure.
		if !matchedInComp {
			// The sender sent hashes for this label, but none matched
			for _, p := range partials {
				knownStages[p.Stage] = true
				ruledetail[p.Label] = false
				if m.HashLabels {
					ruledetail[labelhash] = false
				}
				if p.IsConstraint {
					constraintViolatedStages[p.Stage] = true
					constraintdetail[labelhash] = false
				}
			}
		}
	}

	// 2. Determine which stages matched, failed, or are unknown
	confirmedMatchedStages := make(map[string]bool)
	confirmedFailedStages := make(map[string]bool)
	potentialMatchStages := make(map[string]bool)

	for _, stage := range m.MatchingRules.Stages() {
		hasMatchedRule := false
		hasKnownRule := false // true if the rule is matched OR failed

		if knownStages[stage.Name] {
			hasKnownRule = true
			if matchedStages[stage.Name] || blockingMatchedStages[stage.Name] {
				hasMatchedRule = true
			}
		}

		allRequiresMatched := true
		allRequiresPotential := true
		for _, reqName := range stage.Requires {
			if knownStages[reqName] {
				if !matchedStages[reqName] {
					allRequiresMatched = false
				}
				if !(matchedStages[reqName] || blockingMatchedStages[reqName]) {
					allRequiresPotential = false
				}
			}
		}

		confirmed := false
		if hasKnownRule {
			if constraintViolatedStages[stage.Name] {
				stagedetail[stage.Name] = false
				confirmedFailedStages[stage.Name] = true
				confirmed = true
			} else if hasMatchedRule && allRequiresMatched {
				if matchedStages[stage.Name] {
					// A stage fully matches if:
					// 1. At least one of its rules matched (and it wasn't a blocking match)
					// 2. All its required stages matched
					confirmedMatchedStages[stage.Name] = true
					stagedetail[stage.Name] = true
				} else {
					potentialMatchStages[stage.Name] = true
				}
				confirmed = true
			} else if !hasMatchedRule || !allRequiresPotential {
				// A stage fully fails if:
				// 1. it is known and didn't have a match
				// 2. one of its required stages failed (all it's required stages are known, but not all of them matched)
				stagedetail[stage.Name] = false
				confirmedFailedStages[stage.Name] = true
				confirmed = true
			}
		}

		if !confirmed {
			if hasMatchedRule {
				potentialMatchStages[stage.Name] = true
			}
		}
	}

	// Final decision:
	matched := false
	potential := len(confirmedFailedStages) == 0 && (len(confirmedMatchedStages) > 0 || len(potentialMatchStages) > 0)

	for _, stage := range m.MatchingRules.Stages() {
		if m.MatchingRules.IsTerminal(stage.Name) {
			if confirmedMatchedStages[stage.Name] {
				// If any terminal stage matched, we have a confirmed match (and it is no longer just potential)
				matched = true
				potential = false
				break
			}
		}
	}

	return &match.MatchResult{
		Matched:     matched,
		Potential:   potential,
		Rules:       ruledetail,
		Constraints: constraintdetail,
		Stages:      stagedetail,
	}, nil
}
