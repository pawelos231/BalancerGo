package packet

import (
	"encoding/json"
	"fmt"
)

// Protocol stores one transport in a byte; TCP|UDP is invalid.
// These are internal identifiers, not IP protocol numbers.
type Protocol uint8

const (
	ProtocolUnknown Protocol = iota // Unset; not a valid transport.
	TCP
	UDP // Reserved; the UDP transport is not implemented yet.
)

// Valid accepts exactly one known transport, excluding zero and combined values.
func (protocol Protocol) Valid() bool {
	return protocol == TCP || protocol == UDP
}

// String keeps readable names in reports, routing hashes and SYN cookies.
func (protocol Protocol) String() string {
	switch protocol {
	case TCP:
		return "TCP"
	case UDP:
		return "UDP"
	default:
		return ""
	}
}

// MarshalJSON keeps transport names in JSON despite the compact internal value.
func (protocol Protocol) MarshalJSON() ([]byte, error) {
	if protocol != ProtocolUnknown && !protocol.Valid() {
		return nil, fmt.Errorf("invalid protocol identifier %d", protocol)
	}
	return json.Marshal(protocol.String())
}

// UnmarshalJSON reads transport names; an empty name leaves the protocol unset.
func (protocol *Protocol) UnmarshalJSON(data []byte) error {
	var name *string
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	}
	if name == nil {
		return nil
	}

	switch *name {
	case "":
		*protocol = ProtocolUnknown
	case "TCP":
		*protocol = TCP
	case "UDP":
		*protocol = UDP
	default:
		return fmt.Errorf("unknown protocol name %q", *name)
	}
	return nil
}
