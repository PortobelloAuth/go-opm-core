package dameraulevenshtein

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/PortobelloAuth/go-opm-core/pkg/demographicalts"
)

// editAlphabet is the insertion and substitution alphabet: lowercase a-z,
// digits 0-9, and space. The caller normalizes case and diacritics first.
// The trailing space is an alphabet character.
const editAlphabet = "abcdefghijklmnopqrstuvwxyz0123456789 "

func init() {
	demographicalts.Register("dameraulevenshtein", func(s string) (demographicalts.DemographicAlternativesFn, error) {
		parts := strings.Split(s, "-")
		distance := 1
		minLength := 5
		if len(parts) > 1 {
			var err error
			distance, err = strconv.Atoi(parts[1])
			if err != nil {
				return nil, fmt.Errorf("incorrect dameraulevenshtein specifier: distance is not a number")
			}
			if distance != 1 {
				return nil, fmt.Errorf("incorrect dameraulevenshtein specifier: distance %d is not supported", distance)
			}

			if len(parts) > 2 {
				minLength, err = strconv.Atoi(parts[2])
				if err != nil {
					return nil, fmt.Errorf("incorrect dameraulevenshtein specifier: minimum length is not a number")
				}
			}
		}

		return Distance1(minLength), nil
	})
}

// Distance1 returns a demographic alternatives function for Damerau-Levenshtein
// distance 1.
//
// The identity alternative is always first (the supplied name, the input text,
// score 0). When the input has at least minLength runes, the result also
// includes every distinct string at distance exactly 1: one deletion, one
// insertion, one substitution, or one adjacent transposition. A transposition
// of two adjacent runes is one edit. Edited alternatives use the label
// name+"|dameraulevenshtein" and score 1. The original string is not emitted
// again as an edit. Edits are computed on runes.
//
// limit <= 0 means no score filter, so a zero limit still returns score-1
// edits. A positive limit keeps the identity alternative and only those edits
// whose score is less than limit.
func Distance1(minLength int) demographicalts.DemographicAlternativesFn {
	return func(dv string, name string, limit int) []demographicalts.DemographicAlternative {
		alts := make([]demographicalts.DemographicAlternative, 0)
		alts = append(alts, demographicalts.DemographicAlternative{
			Label: name,
			Text:  dv,
			Score: 0,
		})

		runes := []rune(dv)
		// NOTE: minLength-1 so that we can produce insertions that will match a
		// 5-character string.
		if len(runes) < (minLength - 1) {
			return alts
		}

		editLabel := name + "|dameraulevenshtein"
		seen := map[string]struct{}{dv: {}}

		add := func(text string) {
			if _, found := seen[text]; found {
				return
			}
			seen[text] = struct{}{}
			const score = 1
			if limit > 0 && score >= limit {
				return
			}
			alts = append(alts, demographicalts.DemographicAlternative{
				Label:    editLabel,
				MayMatch: []string{name},
				Text:     text,
				Score:    score,
			})
		}

		// If the string is 1 less than minLength then we will include only the
		// insertions (as the inverse of delete) to allow a length 5 name to
		// match one that is length 4.
		// TODO: decide whether this reveals too much information by indicating
		// the length of the input string through the number of hashes exposed.
		// NOTE: technically all dameraulevenshtein alts have this problem
		// because the number of hashes is a function of the number of runes.
		for i := 0; i <= len(runes); i++ {
			for _, c := range editAlphabet {
				add(insertAt(runes, i, c))
			}
		}

		if len(runes) >= minLength {
			for i := range runes {
				add(deleteAt(runes, i))
			}

			for i, r := range runes {
				for _, c := range editAlphabet {
					if c == r {
						continue
					}
					add(substituteAt(runes, i, c))
				}
			}

			for i := 0; i < len(runes)-1; i++ {
				if runes[i] == runes[i+1] {
					continue
				}
				add(transposeAt(runes, i))
			}
		}

		return alts
	}
}

func deleteAt(runes []rune, i int) string {
	out := make([]rune, 0, len(runes)-1)
	out = append(out, runes[:i]...)
	out = append(out, runes[i+1:]...)
	return string(out)
}

func insertAt(runes []rune, i int, c rune) string {
	out := make([]rune, 0, len(runes)+1)
	out = append(out, runes[:i]...)
	out = append(out, c)
	out = append(out, runes[i:]...)
	return string(out)
}

func substituteAt(runes []rune, i int, c rune) string {
	out := make([]rune, len(runes))
	copy(out, runes)
	out[i] = c
	return string(out)
}

func transposeAt(runes []rune, i int) string {
	out := make([]rune, len(runes))
	copy(out, runes)
	out[i], out[i+1] = out[i+1], out[i]
	return string(out)
}
