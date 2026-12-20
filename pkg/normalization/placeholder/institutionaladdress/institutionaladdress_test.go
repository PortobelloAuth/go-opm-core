package institutionaladdress_test

import (
	"testing"

	"github.com/PortobelloAuth/go-opm-core/pkg/normalization/placeholder"
	"github.com/PortobelloAuth/go-opm-core/pkg/normalization/placeholder/institutionaladdress"
	ia "github.com/poetic-systems/institutionaladdress"
)

func TestInstitutionalAddressPlaceholder(t *testing.T) {
	// The README example for github.com/poetic-systems/institutionaladdress.
	alderson := map[string]string{"city": "ALDERSON", "state": "WV", "zip": "24910"}
	cases := []struct {
		Label string
		In    string
		Want  string
		Types ia.Type
		Ctx   map[string]string
	}{
		{"README example", "GLEN RAY RD. BOX A", "", 0, alderson},
		{"README example, ZIP+4", "GLEN RAY RD. BOX A", "", 0, map[string]string{"city": "ALDERSON", "state": "WV", "zip": "24910-1234"}},
		{"README example, matching type", "GLEN RAY RD. BOX A", "", ia.TypeFederalCorrectional, alderson},
		{"README example, other type", "GLEN RAY RD. BOX A", "GLEN RAY RD. BOX A", ia.TypeNursingHome, alderson},
		{"README example, wrong ZIP", "GLEN RAY RD. BOX A", "GLEN RAY RD. BOX A", 0, map[string]string{"city": "ALDERSON", "state": "WV", "zip": "24911"}},
		{"README example, no context", "GLEN RAY RD. BOX A", "GLEN RAY RD. BOX A", 0, nil},
		{"Not an institution", "123 Maple Ave", "123 Maple Ave", 0, alderson},
	}

	for _, tc := range cases {
		t.Run(tc.Label, func(t *testing.T) {
			p := placeholder.New("institutionaladdress", []placeholder.PlaceholderCheck{
				&institutionaladdress.Check{CityKey: "city", StateKey: "state", ZipKey: "zip", Types: tc.Types},
			})
			n := p.WithContext(func(s string) (string, bool) {
				v, ok := tc.Ctx[s]
				return v, ok
			})
			got, err := n.Apply(tc.In)
			if err != nil {
				t.Errorf("Error using placeholder normalizer for %q", tc.In)
			}
			if got != tc.Want {
				t.Errorf("'institutionaladdress' placeholder normalizer returned %q; want %q", got, tc.Want)
			}
		})
	}
}
