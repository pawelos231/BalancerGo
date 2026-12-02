package model

import (
	"encoding/json"
	"fmt"
)

// TCPState stores one connection stage in a byte; these values are not bit flags.
// Zero means no state was reported yet. JSON and String keep the readable names.
type TCPState uint8

const (
	tcpStateUnset  TCPState = iota // No state reported; serialized as an empty name.
	TCPClosed                      // Connection is inactive.
	TCPSynSent                     // Sent SYN; waiting for SYN+ACK.
	TCPSynReceived                 // Sent SYN+ACK; waiting for ACK.
	TCPEstablished                 // Ready to exchange data.
	TCPFinWait1                    // Sent FIN; waiting for its ACK.
	TCPFinWait2                    // Our FIN was acknowledged; waiting for peer FIN.
	TCPCloseWait                   // Received peer FIN; we can still send data.
	TCPClosing                     // Both sent FIN; ours still needs an ACK.
	TCPLastAck                     // Replied to peer FIN with FIN; waiting for our FIN's ACK.
	TCPTimeWait                    // Keep state to ACK duplicate FINs.
)

// Names are shared once, rather than storing a string header in every connection.
var tcpStateNames = [...]string{
	tcpStateUnset:  "",
	TCPClosed:      "closed",
	TCPSynSent:     "synSent",
	TCPSynReceived: "synReceived",
	TCPEstablished: "established",
	TCPFinWait1:    "finWait1",
	TCPFinWait2:    "finWait2",
	TCPCloseWait:   "closeWait",
	TCPClosing:     "closing",
	TCPLastAck:     "lastAck",
	TCPTimeWait:    "timeWait",
}

// String returns the readable state, for example TCPSynSent becomes "synSent".
func (state TCPState) String() string {
	if int(state) >= len(tcpStateNames) {
		return ""
	}
	return tcpStateNames[state]
}

// MarshalJSON keeps names in snapshots instead of exposing internal numbers.
func (state TCPState) MarshalJSON() ([]byte, error) {
	if int(state) >= len(tcpStateNames) {
		return nil, fmt.Errorf("invalid TCP state identifier %d", state)
	}
	return json.Marshal(state.String())
}

// UnmarshalJSON reads a state name; null leaves the current state unchanged.
func (state *TCPState) UnmarshalJSON(data []byte) error {
	var name *string
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	}
	if name == nil {
		return nil
	}

	for index, known := range tcpStateNames {
		if *name == known {
			*state = TCPState(index)
			return nil
		}
	}
	return fmt.Errorf("unknown TCP state name %q", *name)
}
