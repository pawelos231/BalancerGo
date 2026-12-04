package balancer

import "time"

// LBMode labels the configured forwarding mode; the label alone does not implement a path.
type LBMode string

const (
	LBModeNAT  LBMode = "NAT"
	LBModeSNAT LBMode = "SNAT"
	LBModeDSR  LBMode = "DSR"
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
