// Package factory validates settings and selects a congestion-control algorithm.
// Algorithms depend only on the shared contracts, keeping selection out of that package.
package factory

import (
	"load-balancer/internal/network/protocols/tcp"

	congestioncontrol "load-balancer/internal/network/protocols/tcp/congestion-control"
	"load-balancer/internal/network/protocols/tcp/congestion-control/bbr"
	"load-balancer/internal/network/protocols/tcp/congestion-control/cubic"
	"load-balancer/internal/network/protocols/tcp/congestion-control/new-reno"
	"load-balancer/internal/network/protocols/tcp/congestion-control/none"
	"load-balancer/internal/network/protocols/tcp/congestion-control/reno"
	"load-balancer/internal/network/protocols/tcp/congestion-control/tahoe"
)

// New selects one congestion-control algorithm before a connection starts.
// Invalid settings panic before a transport connection starts.
func New(config tcp.CongestionConfig) congestioncontrol.Policy {
	return NewWithMSS(config, tcp.DefaultMSSBytes)
}

// NewWithMSS uses the connection's payload limit for window growth and recovery.
// For example, four segments at MSS=1460 start with a 5840-byte window.
func NewWithMSS(config tcp.CongestionConfig, mssBytes int) congestioncontrol.Policy {
	if !tcp.ValidMSSBytes(mssBytes) {
		panic("tcp: MSS is outside the supported IPv4 payload range")
	}
	segmentBytes := uint64(mssBytes)

	// Accept only the supported congestion-control modes.
	validMode := config.Mode.Valid()

	// Start with at least one segment, without exceeding the byte limit.
	maximumInitialSegments := tcp.MaxCongestionWindowBytes / segmentBytes
	validInitialWindow := config.InitialWindowSegments >= 1 &&
		uint64(config.InitialWindowSegments) <= maximumInitialSegments

	// Bound the actual window, including recovery inflation, when a ceiling is set.
	validMaximumWindow := config.MaximumWindowSegments >= 0 &&
		uint64(config.MaximumWindowSegments) <= maximumInitialSegments
	if config.Mode == tcp.CongestionNone && config.MaximumWindowSegments != 0 {
		validMaximumWindow = false
	}

	// Keep the slow-start threshold between two segments and the byte limit.
	minimumThresholdBytes := 2 * segmentBytes
	validThreshold := config.InitialSlowStartThresholdBytes >= minimumThresholdBytes &&
		config.InitialSlowStartThresholdBytes <= tcp.MaxCongestionWindowBytes

	// Mode none must leave fast retransmit disabled.
	validRetransmit := !config.FastRetransmit ||
		config.Mode != tcp.CongestionNone

	if !validMode || !validInitialWindow || !validMaximumWindow || !validThreshold || !validRetransmit {
		panic("tcp: invalid congestion configuration")
	}

	switch config.Mode {
	case tcp.CongestionReno:
		return reno.New(config, mssBytes)
	case tcp.CongestionNewReno:
		return newreno.New(config, mssBytes)
	case tcp.CongestionTahoe:
		return tahoe.New(config, mssBytes)
	case tcp.CongestionCubic:
		return cubic.New(config, mssBytes)
	case tcp.CongestionBBR:
		return bbr.New(config, mssBytes)
	default:
		return none.New()
	}
}
