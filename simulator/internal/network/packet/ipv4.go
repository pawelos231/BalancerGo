package packet

import (
	"encoding/json"
	"fmt"
	"net/netip"
)

// IPv4 stores four address octets in a uint32: 192.168.1.2 becomes 0xc0a80102.
// Zero represents the unspecified address 0.0.0.0.
type IPv4 uint32

// IPv4FromOctets puts the first octet in the highest byte and the fourth in the lowest.
func IPv4FromOctets(first, second, third, fourth byte) IPv4 {
	return IPv4(uint32(first)<<24 | uint32(second)<<16 | uint32(third)<<8 | uint32(fourth))
}

// ParseIPv4 reads a dotted IPv4 address; hostnames, IPv6 and prefixes are rejected.
func ParseIPv4(text string) (IPv4, error) {
	address, err := netip.ParseAddr(text)
	if err != nil {
		return 0, fmt.Errorf("invalid IPv4 address %q: %w", text, err)
	}
	if !address.Is4() {
		return 0, fmt.Errorf("address %q must be IPv4", text)
	}

	octets := address.As4()
	return IPv4FromOctets(octets[0], octets[1], octets[2], octets[3]), nil
}

// MustParseIPv4 reads a known address during setup and panics on invalid input.
func MustParseIPv4(text string) IPv4 {
	address, err := ParseIPv4(text)
	if err != nil {
		panic(err)
	}
	return address
}

// Octets extracts bytes from highest to lowest; 0xc0a80102 yields {192, 168, 1, 2}.
func (address IPv4) Octets() [4]byte {
	return [4]byte{
		byte(address >> 24),
		byte(address >> 16),
		byte(address >> 8),
		byte(address),
	}
}

// IsUnspecified reports whether the address is 0.0.0.0.
func (address IPv4) IsUnspecified() bool {
	return address == 0
}

// String formats the address when text is needed, for example in reports or hashes.
func (address IPv4) String() string {
	return netip.AddrFrom4(address.Octets()).String()
}

// MarshalJSON keeps addresses readable as dotted strings at JSON boundaries.
func (address IPv4) MarshalJSON() ([]byte, error) {
	return json.Marshal(address.String())
}

// UnmarshalJSON accepts dotted IPv4 strings; null leaves an existing value unchanged.
func (address *IPv4) UnmarshalJSON(data []byte) error {
	var text *string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	if text == nil {
		return nil
	}

	parsed, err := ParseIPv4(*text)
	if err != nil {
		return err
	}
	*address = parsed
	return nil
}
