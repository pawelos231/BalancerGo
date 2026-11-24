package scenario

import (
	"fmt"
	"time"

	"load-balancer/controlplane"
)

// LatencyFeedbackConfig supplies optional RTT reference, smoothing and minimum factor settings.
// Null fields use defaults; explicit zero remains a declared value to validate.
type LatencyFeedbackConfig struct {
	Reference     *time.Duration `json:"referenceNanoseconds,omitempty"`
	Smoothing     *float64       `json:"smoothing,omitempty"`
	MinimumFactor *float64       `json:"minimumFactor,omitempty"`
}

// normalizeLatencyFeedback resolves concrete parameters for the selected feedback policy.
func normalizeLatencyFeedback(input *LatencyFeedbackConfig) (NormalizedLatencyFeedbackConfig, error) {
	defaults := controlplane.DefaultLatencyFeedbackConfig()
	resolved := NormalizedLatencyFeedbackConfig{
		Reference: defaults.Reference, Smoothing: defaults.Smoothing, MinimumFactor: defaults.MinimumFactor,
	}
	if input != nil {
		if input.Reference != nil {
			resolved.Reference = *input.Reference
		}
		if input.Smoothing != nil {
			resolved.Smoothing = *input.Smoothing
		}
		if input.MinimumFactor != nil {
			resolved.MinimumFactor = *input.MinimumFactor
		}
	}
	const path = "fixed.controlPlane.latencyFeedback."
	if resolved.Reference <= 0 {
		return NormalizedLatencyFeedbackConfig{}, fmt.Errorf("%sreferenceNanoseconds: must be positive", path)
	}
	if err := validateFeedbackGains(resolved.Smoothing, resolved.MinimumFactor, path); err != nil {
		return NormalizedLatencyFeedbackConfig{}, err
	}
	return resolved, nil
}
