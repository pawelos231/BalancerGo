package scenario

import (
	"fmt"
	"time"

	"load-balancer/controlplane"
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

// normalizeLatencyThreshold resolves only the selected policy's parameters.
func normalizeLatencyThreshold(input *LatencyThresholdConfig) (NormalizedLatencyThresholdConfig, error) {
	defaults := controlplane.DefaultLatencyThresholdConfig()
	resolved := NormalizedLatencyThresholdConfig{
		High: defaults.High, Low: defaults.Low,
		HighSamples: defaults.HighSamples, LowSamples: defaults.LowSamples, ReducedFactor: defaults.ReducedFactor,
	}
	if input != nil {
		if input.High != nil {
			resolved.High = *input.High
		}
		if input.Low != nil {
			resolved.Low = *input.Low
		}
		if input.HighSamples != nil {
			resolved.HighSamples = *input.HighSamples
		}
		if input.LowSamples != nil {
			resolved.LowSamples = *input.LowSamples
		}
		if input.ReducedFactor != nil {
			resolved.ReducedFactor = *input.ReducedFactor
		}
	}
	const path = "fixed.controlPlane.latencyThreshold."
	if resolved.Low < 0 {
		return NormalizedLatencyThresholdConfig{}, fmt.Errorf("%slowNanoseconds: must be nonnegative", path)
	}
	if resolved.High <= resolved.Low {
		return NormalizedLatencyThresholdConfig{}, fmt.Errorf("%shighNanoseconds: must be greater than lowNanoseconds", path)
	}
	if err := validateThresholdSamplesAndFactor(resolved.HighSamples, resolved.LowSamples, resolved.ReducedFactor, path); err != nil {
		return NormalizedLatencyThresholdConfig{}, err
	}
	return resolved, nil
}
