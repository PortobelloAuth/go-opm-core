package hashrouted

import (
	"github.com/poetic-systems/poem-core/pkg/hashing"
	"github.com/poetic-systems/poem-core/pkg/match/matchingrules"
)

type HashRoutedNetworkSettings interface {
	Type() string
	MatchingRules() *matchingrules.MatchingRules
	RoutingKeys() []string
	HashFunc() hashing.HashFunc
	RequestCredentialType() string
	AuthenticationStyle() string
	SaltStrategy() string
	AsymmetricEncryptionType() string
	SymmetricEncryptionType() string
}
