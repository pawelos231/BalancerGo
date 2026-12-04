// Package connections owns registered clients, pinned routes and the LB's view
// of TCP activity, independently of endpoint TCP.
package connections

import (
	"time"

	packetmodel "load-balancer/internal/network/packet"
)

// TimeoutConfig chooses how long each kind of idle mapping stays in the LB.
// Zero disables cleanup for that phase; these limits are independent of endpoint TCP.
type TimeoutConfig struct {
	HalfOpen    time.Duration
	Established time.Duration
	Closing     time.Duration
	Reset       time.Duration
}

// Phase describes the connection flags observed by the LB.
type Phase uint8

const (
	HalfOpen    Phase = iota // SYN observed; waiting for a client ACK.
	Established              // Client ACK or DATA+ACK observed.
	Closing                  // FIN observed in either direction.
	Reset                    // RST observed in either direction.
)

// State holds only the LB's phase and last observed activity.
// It does not track the endpoint's sequence numbers or TCP timers.
type State struct {
	LastActivity time.Duration
	Phase        Phase
}

// Observe refreshes a matched flow and follows flags, without checking TCP byte positions.
func (connection *State) Observe(pkt *packetmodel.Packet, fromServer bool, now time.Duration) {
	if !SupportedPacket(pkt, fromServer) {
		return
	}

	connection.LastActivity = now

	if pkt.Flag&packetmodel.FlagRST != 0 {
		connection.Phase = Reset
		return
	}
	if connection.Phase == Reset {
		return
	}

	// ACKs and delayed SYNs can refresh closing traffic, but cannot reopen the mapping.
	if pkt.Flag&packetmodel.FlagFIN != 0 {
		connection.Phase = Closing
		return
	}
	if connection.Phase == Closing {
		return
	}

	// DATA+ACK also completes observation when the standalone handshake ACK was lost.
	if !fromServer && pkt.Flag&packetmodel.FlagSYN == 0 && pkt.Flag&packetmodel.FlagACK != 0 {
		connection.Phase = Established
	}
}

// SupportedPacket defines the packet shapes this simplified L4 observer understands.
// TCP receivers independently decide whether the sequence numbers are acceptable.
func SupportedPacket(pkt *packetmodel.Packet, fromServer bool) bool {
	if pkt == nil || pkt.Key == nil || pkt.Key.Protocol != packetmodel.TCP || pkt.Size < 0 {
		return false
	}
	// ECE/CWR are endpoint signaling; they do not change this mapping's phase.
	baseFlags := pkt.Flag &^ (packetmodel.FlagECE | packetmodel.FlagCWR)
	switch baseFlags {
	case packetmodel.FlagSYN:
		return !fromServer && pkt.Size == 0
	case packetmodel.FlagSYN | packetmodel.FlagACK:
		return fromServer && pkt.Size == 0
	case packetmodel.FlagACK, packetmodel.FlagPSH | packetmodel.FlagACK:
		return true
	case packetmodel.FlagFIN | packetmodel.FlagACK, packetmodel.FlagRST, packetmodel.FlagRST | packetmodel.FlagACK:
		return pkt.Size == 0
	default:
		return false
	}
}

// Expired uses LB-owned activity and state; it never asks whether the client is alive.
func (connection *State) Expired(now time.Duration, timeouts TimeoutConfig) bool {
	timeout := timeouts.HalfOpen
	switch connection.Phase {
	case Established:
		timeout = timeouts.Established
	case Closing:
		timeout = timeouts.Closing
	case Reset:
		timeout = timeouts.Reset
	}
	return timeout > 0 && now-connection.LastActivity >= timeout
}
