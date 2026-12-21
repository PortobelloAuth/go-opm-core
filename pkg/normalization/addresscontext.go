package normalization

import "github.com/PortobelloAuth/go-opm-core/pkg/normalization/address/addresstypes"

// Demographics context keys read by the address normalization.
const (
	AddressCityKey   = "city"
	AddressRegionKey = "region"
	AddressPostalKey = "postal"
)

// contextualAddress adds WithContext to an address normalization so a bare
// street line can be normalized with the city, region and postal code from the
// demographics context, the same way placeholder checks read them.
type contextualAddress struct {
	addresstypes.AddressNormalization
}

// WithContext returns a Normalization for a street line. When the input has no
// last line of its own, the city, region and postal code are read from the context under
// AddressCityKey, AddressRegionKey and AddressPostalKey, the address is normalized
// as parts, and the normalized street line is returned. When the input already
// carries a last line it is normalized whole and the context is unused.
func (c *contextualAddress) WithContext(cfn ContextFunc) Normalization {
	return &Applicable{Fn: func(input string) (string, error) {
		parsed, err := c.ParseAddress(input)
		if err != nil {
			return "", err
		}
		if parsed.City != "" || parsed.Region != "" || parsed.Postal != "" {
			return c.Apply(input)
		}
		parsed.City, _ = cfn(AddressCityKey)
		parsed.Region, _ = cfn(AddressRegionKey)
		parsed.Postal, _ = cfn(AddressPostalKey)
		normalized, err := c.ApplyAddress(parsed)
		if err != nil {
			return "", err
		}
		return normalized.StreetLine(), nil
	}}
}
