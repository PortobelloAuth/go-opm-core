// Package padalts hides input length behind bucketed alternative counts. It is
// opt-in and isolated: nothing else in poem-core depends on it.
package padalts

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"

	"github.com/poetic-systems/poem-core/pkg/demographicalts"
)

// padSuffix labels decoy alternatives. A decoy's MayMatch is its own label, so a
// decoy is only ever compared with other decoys, and random text never collides.
const padSuffix = "|pad"

// Pad wraps fn so the number of alternatives it returns does not reveal the
// length of the input (poem-core #45). The result is the identity alternative
// first, then the remaining alternatives and random decoys in random order,
// rounded up with decoys to a multiple of bucket.
//
// Decoys are 16 random bytes in hex, hashed like any other alternative. A strong
// hash makes a false match negligible. The cost is bandwidth, and a bucket still
// leaks a coarse length: choose it from the widest field, not per value.
// A value fn returns alone (too short, below threshold) is padded like the rest.
func Pad(fn demographicalts.DemographicAlternativesFn, bucket int) (demographicalts.DemographicAlternativesFn, error) {
	if bucket < 1 {
		return nil, fmt.Errorf("pad bucket must be at least 1, got %d", bucket)
	}
	return func(dv string, name string, limit int) []demographicalts.DemographicAlternative {
		alts := fn(dv, name, limit)
		if len(alts) == 0 {
			return alts
		}
		rest := alts[1:]
		for (1+len(rest))%bucket != 0 {
			rest = append(rest, decoy(name))
		}
		shuffle(rest)
		return append([]demographicalts.DemographicAlternative{alts[0]}, rest...)
	}, nil
}

func decoy(name string) demographicalts.DemographicAlternative {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err) // crypto/rand failure is unrecoverable
	}
	label := name + padSuffix
	return demographicalts.DemographicAlternative{Label: label, MayMatch: []string{label}, Text: hex.EncodeToString(b), Score: 1}
}

func shuffle(a []demographicalts.DemographicAlternative) {
	for i := len(a) - 1; i > 0; i-- {
		j, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			panic(err)
		}
		a[i], a[j.Int64()] = a[j.Int64()], a[i]
	}
}
