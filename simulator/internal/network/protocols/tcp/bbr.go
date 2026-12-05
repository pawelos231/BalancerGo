package tcp

import "time"

// BBRState describes the BBRv1 model, separate from physical link capacities.
type BBRState struct {
	Version                  string
	BandwidthBytesPerSecond  float64
	PacingRateBytesPerSecond float64
	MinRTT                   time.Duration
	PacingGain               float64
	RoundCount               uint64
	DeliveredBytes           uint64
	ModelTargetBytes         uint64
	ApplicationLimited       bool
}
