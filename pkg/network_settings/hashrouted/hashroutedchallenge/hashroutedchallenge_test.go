package hashroutedchallenge_test

import (
	"slices"
	"testing"

	"github.com/PortobelloAuth/go-opm-core/pkg/match/matchingrules"
	"github.com/PortobelloAuth/go-opm-core/pkg/network_settings"
	"github.com/PortobelloAuth/go-opm-core/pkg/network_settings/hashrouted"
	"github.com/PortobelloAuth/go-opm-core/pkg/network_settings/hashrouted/hashroutedchallenge"
)

func TestNewHashRoutedChallenge(t *testing.T) {
	unsupported := "not-real-network-type"
	bad, err := hashroutedchallenge.New(unsupported)
	if err == nil {
		t.Fatalf("Expected error not found for unsupported network specifier: %s", unsupported)
	}
	if bad != nil {
		t.Fatalf("Expected nil HashRoutedNetworkSettings for unsupported network specifier: %s", unsupported)
	}

	hrctype := "hash-routed-challenge"
	hrc, err := hashroutedchallenge.New(hrctype)
	if err != nil {
		t.Fatalf("Error creating HashRoutedNetworkSettings for network specifier: %s error: %s", hrctype, err)
	}
	if hrc == nil {
		t.Fatalf("Failed to create HashRoutedNetworkSettings for network specifier: %s", hrctype)
	}
}

// TestHashRoutedChallengeAccessors verifies every accessor returns the
// field it fronts. A bare New() leaves them all nil/empty; populating the
// struct must surface each value through its accessor.
func TestHashRoutedChallengeAccessors(t *testing.T) {
	hrctype := "hash-routed-challenge"
	hrc, err := hashroutedchallenge.New(hrctype)
	if err != nil {
		t.Fatalf("Error creating HashRoutedChallengeSettings: %s", err)
	}

	// Defaults: only Type() carries a value out of the box.
	if hrc.Type() != hrctype {
		t.Errorf("Type() = %q, want %q", hrc.Type(), hrctype)
	}
	if hrc.MatchingRules() != nil {
		t.Errorf("MatchingRules() on defaults: expected nil")
	}
	if hrc.RoutingKeys() != nil {
		t.Errorf("RoutingKeys() on defaults: expected nil")
	}
	if hrc.HashFunc() != nil {
		t.Errorf("HashFunc() on defaults: expected nil")
	}
	if hrc.RequestCredentialType() != "" {
		t.Errorf("RequestCredentialType() on defaults: expected empty string, got %q", hrc.RequestCredentialType())
	}
	if hrc.AuthenticationStyle() != "" {
		t.Errorf("AuthenticationStyle() on defaults: expected empty string, got %q", hrc.AuthenticationStyle())
	}
	if hrc.SaltStrategy() != "" {
		t.Errorf("SaltStrategy() on defaults: expected empty string, got %q", hrc.SaltStrategy())
	}
	if hrc.AsymmetricEncryptionType() != "" {
		t.Errorf("AsymmetricEncryptionType() on defaults: expected empty string, got %q", hrc.AsymmetricEncryptionType())
	}
	if hrc.SymmetricEncryptionType() != "" {
		t.Errorf("SymmetricEncryptionType() on defaults: expected empty string, got %q", hrc.SymmetricEncryptionType())
	}

	// Populate every field and verify each accessor returns it.
	wantKeys := []string{"given", "family"}
	hrc.MatchRules = &matchingrules.MatchingRules{}
	hrc.RoutingKeyDemographics = wantKeys
	hrc.HashFn = func(source string, salt []byte) ([]byte, error) { return []byte(source), nil }
	hrc.RequestCredentials = "verifiable-credential"
	hrc.NetAuthenticationStyle = "oauth2-client-credentials"
	hrc.RoutingSaltStrategy = "rotating"
	hrc.AsymEncryptionType = "ecdh"
	hrc.SymEncryptionType = "aes-256-gcm"

	if hrc.MatchingRules() != hrc.MatchRules {
		t.Errorf("MatchingRules() did not return the MatchRules field")
	}
	if !slices.Equal(hrc.RoutingKeys(), wantKeys) {
		t.Errorf("RoutingKeys() = %v, want %v", hrc.RoutingKeys(), wantKeys)
	}
	if hrc.HashFunc() == nil {
		t.Fatalf("HashFunc() returned nil after HashFn was set")
	}
	hashed, err := hrc.HashFunc()("source", nil)
	if err != nil {
		t.Errorf("HashFunc() returned by accessor errored: %s", err)
	}
	if string(hashed) != "source" {
		t.Errorf("HashFunc() produced %q, want %q", hashed, "source")
	}
	if hrc.RequestCredentialType() != hrc.RequestCredentials {
		t.Errorf("RequestCredentialType() = %q, want %q", hrc.RequestCredentialType(), hrc.RequestCredentials)
	}
	if hrc.AuthenticationStyle() != hrc.NetAuthenticationStyle {
		t.Errorf("AuthenticationStyle() = %q, want %q", hrc.AuthenticationStyle(), hrc.NetAuthenticationStyle)
	}
	if hrc.SaltStrategy() != hrc.RoutingSaltStrategy {
		t.Errorf("SaltStrategy() = %q, want %q", hrc.SaltStrategy(), hrc.RoutingSaltStrategy)
	}
	if hrc.AsymmetricEncryptionType() != hrc.AsymEncryptionType {
		t.Errorf("AsymmetricEncryptionType() = %q, want %q", hrc.AsymmetricEncryptionType(), hrc.AsymEncryptionType)
	}
	if hrc.SymmetricEncryptionType() != hrc.SymEncryptionType {
		t.Errorf("SymmetricEncryptionType() = %q, want %q", hrc.SymmetricEncryptionType(), hrc.SymEncryptionType)
	}
}

// TestRegistryReturnsHashRoutedInterface verifies the bridge opm-services
// depends on: the registry hands back a NetworkSettings that consumers can
// type-assert to the full hash-routed interface and read settings through.
func TestRegistryReturnsHashRoutedInterface(t *testing.T) {
	hrctype := "hash-routed-challenge"
	ns, err := network_settings.New(hrctype)
	if err != nil {
		t.Fatalf("Error creating NetworkSettings for %s: %s", hrctype, err)
	}
	hr, ok := ns.(hashrouted.HashRoutedNetworkSettings)
	if !ok {
		t.Fatalf("NetworkSettings for %s does not implement HashRoutedNetworkSettings", hrctype)
	}
	if hr.Type() != hrctype {
		t.Errorf("Type() = %q, want %q", hr.Type(), hrctype)
	}
}
