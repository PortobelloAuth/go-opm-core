package nicknames_test

import (
	"slices"
	"testing"

	"github.com/PortobelloAuth/go-opm-core/pkg/demographicalts"
)

func TestNicknamesAltsFn(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"Myra", []string{"Myra"}},
		{"James", []string{"James", "jamie", "jem", "jim", "jimmy", "jimmie"}},
		{"Aaron", []string{"Aaron", "erin", "ron", "ronnie"}},
	}

	// get the function
	fn, err := demographicalts.New("nicknames")
	if err != nil {
		t.Fatalf("Error creating demographic alternatives function for nicknames specifier: %s", err)
	}

	for _, tc := range cases {
		out := fn(tc.in, "test", 0)

		if len(out) != len(tc.want) {
			t.Errorf("Unexpected number of results nicknames demographic alternatives function: %d want: %d | %v", len(out), len(tc.want), out)
		}

		checked := make([]string, 0)
		for _, o := range out {
			if !slices.Contains(tc.want, o.Text) {
				t.Errorf("Unexpected text from nicknames demographic alternatives function: %s want one of %v", o.Text, tc.want)
			}

			if slices.Contains(checked, o.Text) {
				t.Errorf("Unexpected repeat text from nicknames demographic alternatives function: %s %v", o.Text, out)
			}
			checked = append(checked, o.Text)
		}
	}
}
