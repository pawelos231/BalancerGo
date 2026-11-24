package scenario

import (
	"fmt"
	"math"

	"load-balancer/controlplane"
)

// LoadFeedbackConfig supplies optional pressure target, smoothing and minimum factor settings.
// Null fields use defaults; explicit zero remains a declared value to validate.
type LoadFeedbackConfig struct {
	TargetPressure *float64 `json:"targetPressure,omitempty"`
	Smoothing      *float64 `json:"smoothing,omitempty"`
	MinimumFactor  *float64 `json:"minimumFactor,omitempty"`
}

// normalizeLoadFeedback resolves concrete parameters for the selected load policy.
func normalizeLoadFeedback(input *LoadFeedbackConfig) (NormalizedLoadFeedbackConfig, error) {
	defaults := controlplane.DefaultLoadFeedbackConfig()
	resolved := NormalizedLoadFeedbackConfig{
		TargetPressure: defaults.TargetPressure, Smoothing: defaults.Smoothing, MinimumFactor: defaults.MinimumFactor,
	}
	if input != nil {
		if input.TargetPressure != nil {
			resolved.TargetPressure = *input.TargetPressure
		}
		if input.Smoothing != nil {
			resolved.Smoothing = *input.Smoothing
		}
		if input.MinimumFactor != nil {
			resolved.MinimumFactor = *input.MinimumFactor
		}
	}
	const path = "fixed.controlPlane.loadFeedback."
	if math.IsNaN(resolved.TargetPressure) || math.IsInf(resolved.TargetPressure, 0) ||
		resolved.TargetPressure <= 0 || resolved.TargetPressure > 1 {
		return NormalizedLoadFeedbackConfig{}, fmt.Errorf("%stargetPressure: must be finite and in (0,1]", path)
	}
	if err := validateFeedbackGains(resolved.Smoothing, resolved.MinimumFactor, path); err != nil {
		return NormalizedLoadFeedbackConfig{}, err
	}
	return resolved, nil
}
