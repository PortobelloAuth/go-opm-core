package normalization_test

import (
	"testing"

	"github.com/PortobelloAuth/go-opm-core/pkg/normalization"
)

func TestAddressWithContext(t *testing.T) {
	n, err := normalization.New("address")
	if err != nil {
		t.Fatal(err)
	}
	cn, ok := n.(normalization.ContextualNormalization)
	if !ok {
		t.Fatal("address normalization is not contextual")
	}
	ctx := func(k string) (string, bool) {
		v, ok := map[string]string{"city": "St Cloud", "region": "MN", "postal": "56301"}[k]
		return v, ok
	}
	cases := []struct{ name, input, want string }{
		{"street line uses context", "915 2nd Street N", "915 2ND ST N"},
		{"full address ignores context", "123 Main Street Apt. 23 Norfolk, Virginia 23510", "123 MAIN ST # 23\nNORFOLK VA 23510"},
	}
	for _, tc := range cases {
		got, err := cn.WithContext(ctx).Apply(tc.input)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got != tc.want {
			t.Errorf("%s: got %q want %q", tc.name, got, tc.want)
		}
	}
}
