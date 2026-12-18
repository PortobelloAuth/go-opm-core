package network_settings_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/PortobelloAuth/go-opm-core/pkg/network_settings"
	"github.com/PortobelloAuth/go-opm-core/pkg/network_settings/hashrouted"
	_ "github.com/PortobelloAuth/go-opm-core/pkg/network_settings/hashrouted/hashroutedchallenge"
)

func TestNewNetworkSettings(t *testing.T) {
	unsupported := "not-real-network-type"
	bad, err := network_settings.New(unsupported)
	if err == nil {
		t.Fatalf("Expected error not found for unsupported network specifier: %s", unsupported)
	}
	if bad != nil {
		t.Fatalf("Expected nil NetworkSettings for unsupported network specifier: %s", unsupported)
	}

	hrctype := "hash-routed-challenge"
	hrc, err := network_settings.New(hrctype)
	if err != nil {
		t.Fatalf("Error creating NetworkSettings for network specifier: %s error: %s", hrctype, err)
	}
	if hrc == nil {
		t.Fatalf("Failed to create NetworkSettings for network specifier: %s", hrctype)
	}
}

// TestUnmarshallJSON verifies the config-loading path: JSON describing a
// network type must come back with its Settings field populated, readable
// through the hash-routed interface.
func TestUnmarshallJSON(t *testing.T) {
	data := []byte(`{"type":"hash-routed-challenge","routingkeydemographics":["given","family"]}`)

	var tns network_settings.TypedNetworkSettings
	if err := json.Unmarshal(data, &tns); err != nil {
		t.Fatalf("Error unmarshalling network settings JSON: %s", err)
	}
	if tns.Type != "hash-routed-challenge" {
		t.Errorf("Type = %q, want %q", tns.Type, "hash-routed-challenge")
	}
	if tns.Settings == nil || *tns.Settings == nil {
		t.Fatalf("Settings was not populated by UnmarshalJSON")
	}
	hr, ok := (*tns.Settings).(hashrouted.HashRoutedNetworkSettings)
	if !ok {
		t.Fatalf("Unmarshalled settings do not implement HashRoutedNetworkSettings")
	}
	wantKeys := []string{"given", "family"}
	if !slices.Equal(hr.RoutingKeys(), wantKeys) {
		t.Errorf("RoutingKeys() = %v, want %v", hr.RoutingKeys(), wantKeys)
	}

	bad := []byte(`{"type":"not-real-network-type"}`)
	var badTns network_settings.TypedNetworkSettings
	if err := json.Unmarshal(bad, &badTns); err == nil {
		t.Fatalf("Expected error unmarshalling unsupported network type, got none")
	}
}
