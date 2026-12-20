// Package institutionaladdress provides a placeholder check that matches
// street addresses of known institutions (nursing homes, shelters,
// correctional facilities, ...) using
// github.com/poetic-systems/institutionaladdress. The table and its
// collectors live in that module; this package only adapts its Lookup to
// the placeholder.PlaceholderCheck interface.
package institutionaladdress

import (
	"github.com/PortobelloAuth/go-opm-core/pkg/normalization"
	"github.com/PortobelloAuth/go-opm-core/pkg/normalization/placeholder"
	"github.com/poetic-systems/institutionaladdress"
)

// Check matches a street line that is a known institutional address. The
// input is the street line; city, state and ZIP are read from the
// demographics context using CityKey, StateKey and ZipKey. Types, when
// non-zero, restricts matches to those institution types.
type Check struct {
	CityKey  string
	StateKey string
	ZipKey   string
	Types    institutionaladdress.Type
	ctx      normalization.ContextFunc
}

func (c *Check) Matches(input string) bool {
	if c.ctx == nil {
		return false
	}
	city, _ := c.ctx(c.CityKey)
	state, _ := c.ctx(c.StateKey)
	zip, _ := c.ctx(c.ZipKey)
	if len(zip) > 5 {
		zip = zip[:5]
	}
	m, ok := institutionaladdress.Lookup(input, city, state, zip)
	return ok && (c.Types == 0 || m.Types&c.Types != 0)
}

func (c *Check) WithContext(cfn normalization.ContextFunc) placeholder.PlaceholderCheck {
	with := &Check{
		CityKey:  c.CityKey,
		StateKey: c.StateKey,
		ZipKey:   c.ZipKey,
		Types:    c.Types,
		ctx:      cfn,
	}
	return &placeholder.FnCheck{
		Fn: with.Matches,
	}
}
