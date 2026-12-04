package packet_test

import (
	"encoding/json"
	packetmodel "load-balancer/internal/network/packet"
	"testing"
)

// The integer uses the familiar left-to-right octet order regardless of host byte order.
func TestIPv4PacksAndExtractsOctets(t *testing.T) {
	address := packetmodel.IPv4FromOctets(192, 168, 1, 2)
	if address != packetmodel.IPv4(0xc0a80102) {
		t.Fatalf("address=%#x; want 0xc0a80102", uint32(address))
	}
	if got := address.Octets(); got != [4]byte{192, 168, 1, 2} {
		t.Fatalf("octets=%v; want [192 168 1 2]", got)
	}
	if address.String() != "192.168.1.2" {
		t.Fatalf("address text=%q", address.String())
	}
}

// Parsing and formatting preserve every octet, including zero and the highest value.
func TestIPv4TextRoundTrip(t *testing.T) {
	for _, text := range []string{"0.0.0.0", "0.0.0.1", "192.168.1.2", "255.255.255.255"} {
		address, err := packetmodel.ParseIPv4(text)
		if err != nil || address.String() != text {
			t.Fatalf("parse %q: address=%s, err=%v", text, address, err)
		}
		if address.IsUnspecified() != (text == "0.0.0.0") {
			t.Fatalf("unexpected unspecified state for %s", address)
		}
	}
}

// Only complete dotted IPv4 addresses are accepted at the text boundary.
func TestIPv4RejectsOtherAddressFormats(t *testing.T) {
	for _, text := range []string{
		"", "lb.local", "2001:db8::1", "::ffff:192.0.2.1",
		"192.0.2.1/24", "192.0.2", "256.0.0.1", "192.0.2.1 ",
	} {
		if _, err := packetmodel.ParseIPv4(text); err == nil {
			t.Fatalf("accepted invalid IPv4 input %q", text)
		}
	}
}

// A compact key still writes dotted IP strings, then reads back the same numbers.
func TestIPv4JSONKeepsDottedAddresses(t *testing.T) {
	key := packetmodel.ClientKey{
		SrcIP: packetmodel.MustParseIPv4("192.0.2.1"),
		DstIP: packetmodel.MustParseIPv4("198.18.0.1"),
	}
	encoded, err := json.Marshal(key)
	if err != nil {
		t.Fatal(err)
	}

	var document struct{ SrcIP, DstIP string }
	if err := json.Unmarshal(encoded, &document); err != nil ||
		document.SrcIP != "192.0.2.1" || document.DstIP != "198.18.0.1" {
		t.Fatalf("key JSON=%s, err=%v", encoded, err)
	}

	var decoded packetmodel.ClientKey
	if err := json.Unmarshal(encoded, &decoded); err != nil || decoded != key {
		t.Fatalf("round-trip key=%+v, err=%v", decoded, err)
	}
}

// Invalid JSON must not replace an existing address, for example with a truncated integer.
func TestIPv4JSONRejectsInvalidValues(t *testing.T) {
	original := packetmodel.MustParseIPv4("192.0.2.1")
	for _, input := range []string{`1`, `3232235778`, `true`, `""`, `"lb.local"`, `"::1"`} {
		address := original
		if err := json.Unmarshal([]byte(input), &address); err == nil || address != original {
			t.Fatalf("invalid input %s changed address to %s, err=%v", input, address, err)
		}
	}

	address := original
	if err := json.Unmarshal([]byte(`null`), &address); err != nil || address != original {
		t.Fatalf("null changed address to %s, err=%v", address, err)
	}
}
