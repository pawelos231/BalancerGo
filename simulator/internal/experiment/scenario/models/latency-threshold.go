package models

import (
	"time"
)

// LatencyThresholdConfig supplies optional RTT boundaries and consecutive sample counts.
// Null fields use defaults; an explicit zero remains a declared value to validate.
type LatencyThresholdConfig struct {
	High          *time.Duration `json:"highNanoseconds,omitempty"`
	Low           *time.Duration `json:"lowNanoseconds,omitempty"`
	HighSamples   *int           `json:"highSamples,omitempty"`
	LowSamples    *int           `json:"lowSamples,omitempty"`
	ReducedFactor *float64       `json:"reducedFactor,omitempty"`
}
