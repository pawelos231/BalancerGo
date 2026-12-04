package packet_test

import (
	"encoding/json"
	packetmodel "load-balancer/internal/network/packet"
	"testing"
)

// A connection uses one protocol: TCP and UDP are valid, but TCP|UDP is not.
func TestProtocolNamesAndValidation(t *testing.T) {
	for _, example := range []struct {
		protocol packetmodel.Protocol
		name     string
		valid    bool
	}{
		{packetmodel.ProtocolUnknown, "", false},
		{packetmodel.TCP, "TCP", true},
		{packetmodel.UDP, "UDP", true},
		{packetmodel.TCP | packetmodel.UDP, "", false},
		{packetmodel.Protocol(255), "", false},
	} {
		if example.protocol.String() != example.name || example.protocol.Valid() != example.valid {
			t.Fatalf("protocol %d: name=%q, valid=%v", example.protocol, example.protocol.String(), example.protocol.Valid())
		}
	}
}

// Compact identifiers still appear as names in a serialized key, then round-trip.
func TestClientKeyProtocolJSONKeepsNames(t *testing.T) {
	for _, protocol := range []packetmodel.Protocol{packetmodel.ProtocolUnknown, packetmodel.TCP, packetmodel.UDP} {
		key := packetmodel.ClientKey{
			SrcIP: packetmodel.MustParseIPv4("192.0.2.1"), SrcPort: 40000, Protocol: protocol,
		}
		encoded, err := json.Marshal(key)
		if err != nil {
			t.Fatal(err)
		}

		// For example, TCP remains "TCP" rather than becoming 1 or a control character.
		var document struct{ Protocol string }
		if err := json.Unmarshal(encoded, &document); err != nil || document.Protocol != protocol.String() {
			t.Fatalf("protocol JSON=%s, err=%v", encoded, err)
		}

		var decoded packetmodel.ClientKey
		if err := json.Unmarshal(encoded, &decoded); err != nil || decoded != key {
			t.Fatalf("round-trip key=%+v, err=%v", decoded, err)
		}
	}
}

// Unknown names and numeric JSON cannot create an invalid protocol identifier.
func TestProtocolJSONRejectsUnsupportedValues(t *testing.T) {
	for _, encoded := range []string{`"TEST"`, `"tcp"`, `1`, `3`, `255`, `true`} {
		protocol := packetmodel.TCP
		if err := json.Unmarshal([]byte(encoded), &protocol); err == nil || protocol != packetmodel.TCP {
			t.Fatalf("invalid input %s changed protocol to %d, err=%v", encoded, protocol, err)
		}
	}

	if _, err := json.Marshal(packetmodel.TCP | packetmodel.UDP); err == nil {
		t.Fatal("combined protocol identifiers were serialized")
	}

	// JSON null keeps an existing value, matching the previous string behavior.
	protocol := packetmodel.TCP
	if err := json.Unmarshal([]byte(`null`), &protocol); err != nil || protocol != packetmodel.TCP {
		t.Fatalf("null changed protocol to %d, err=%v", protocol, err)
	}
}
