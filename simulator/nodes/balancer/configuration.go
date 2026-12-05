package balancer

import "time"

// LBMode identifies a fixed forwarding profile; World installs its packet paths.
type LBMode string

const (
	LBModeNAT    LBMode = "NAT"
	LBModeDSR    LBMode = "DSR"
	LBModeTunnel LBMode = "TUNNEL"
)

// LB idle limits are separate from transport retransmission timers.
const (
	DefaultLBHalfOpenIdleTimeout    = 5 * time.Second
	DefaultLBEstablishedIdleTimeout = 50 * time.Second
	DefaultLBClosingIdleTimeout     = 120 * time.Second
	DefaultLBResetIdleTimeout       = 10 * time.Second
)

// ChaosConfig adds an LB-local forwarding delay and packet-drop probability.
type ChaosConfig struct {
	Latency        time.Duration
	PacketDropRate float64
}
