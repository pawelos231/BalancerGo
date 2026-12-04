package models

import (
	"time"
)

// BandwidthProcessConfig changes available bandwidth once per virtual period.
// A packet already transmitting keeps the rate captured at its start.
type BandwidthProcessConfig struct {
	ValueProfile    string        `json:"valueProfile"`
	Interval        time.Duration `json:"intervalNanoseconds"`
	IntervalProfile string        `json:"intervalProfile,omitempty"`
}

// LossProcessConfig alternates good and bad periods, each with its own loss rate.
// This creates bursts of losses instead of drawing a new rate for every packet.
type LossProcessConfig struct {
	GoodLossRate        float64       `json:"goodLossRate"`
	BadLossRate         float64       `json:"badLossRate"`
	GoodDuration        time.Duration `json:"goodDurationNanoseconds"`
	GoodDurationProfile string        `json:"goodDurationProfile,omitempty"`
	BadDuration         time.Duration `json:"badDurationNanoseconds"`
	BadDurationProfile  string        `json:"badDurationProfile,omitempty"`
}

// DuplicationConfig creates at most one additional physical packet per original.
// Delay postpones its admission into the same queue; the copy consumes bandwidth.
type DuplicationConfig struct {
	Probability  float64       `json:"probability"`
	Delay        time.Duration `json:"delayNanoseconds"`
	DelayProfile string        `json:"delayProfile,omitempty"`
}

// NetworkProfileSelection samples one profile index when an endpoint is born.
// For profiles ["slow", "fast"], a sampled zero selects "slow" for both directions.
type NetworkProfileSelection struct {
	Distribution string   `json:"distribution"`
	Profiles     []string `json:"profiles"`
}

// Prepared choices stay private and immutable, so normalized links remain comparable.
type initialNetworkProfiles struct {
	names        []string
	choices      []DirectionalLinks
	distribution string
}
