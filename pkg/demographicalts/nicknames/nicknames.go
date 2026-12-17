package nicknames

import (
	"fmt"
	"strings"

	"github.com/poetic-systems/nicknames"

	"github.com/PortobelloAuth/go-opm-core/pkg/demographicalts"
	"github.com/PortobelloAuth/go-opm-core/pkg/normalization/fold"
)

var folder *fold.Fold

func init() {
	var err error
	// we're using the fold normalization so that we only have 1 implementation
	// of diacritic folding in the project (not counting diacritic transliteration and
	// Pub28-specified substitution.)
	folder, err = fold.New("fold")
	if err != nil {
		panic(err)
	}

	demographicalts.Register("nicknames", func(s string) (demographicalts.DemographicAlternativesFn, error) {
		return DemographicAlternatives, nil
	})
}

func DemographicAlternatives(dv string, baselabel string, l int) []demographicalts.DemographicAlternative {
	a := make([]demographicalts.DemographicAlternative, 0)
	a = append(a, demographicalts.DemographicAlternative{
		Label: baselabel,
		Text:  dv,
		Score: 0,
	})

	lower := strings.ToLower(dv)
	folded, err := folder.Apply(lower)
	if err == nil {
		allnicknames := nicknames.GetNicknames(folded)
		nicklabel := fmt.Sprintf("%s|nicknames", baselabel)

		added := map[string]bool{}
		for _, nick := range allnicknames {
			// TODO: determine if we need to run normalizations on each nick name
			_, found := added[nick]
			if !found {
				added[nick] = true
				a = append(a, demographicalts.DemographicAlternative{
					Label:    nicklabel,
					MayMatch: []string{baselabel, nicklabel},
					Text:     nick,
					Score:    0,
				})
			}
		}
	}

	return a
}
