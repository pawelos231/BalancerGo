package resolution

import (
	"fmt"

	"load-balancer/internal/control-plane"
	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/experiment/scenario/validators"
)

// normalizeLatencyFeedback resolves concrete parameters for the selected feedback policy.
func normalizeLatencyFeedback(input *models.LatencyFeedbackConfig) (models.NormalizedLatencyFeedbackConfig, error) {
	defaults := controlplane.DefaultLatencyFeedbackConfig()
	resolved := models.NormalizedLatencyFeedbackConfig{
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
		return models.NormalizedLatencyFeedbackConfig{}, fmt.Errorf("%sreferenceNanoseconds: must be positive", path)
	}
	if err := validators.ValidateFeedbackGains(resolved.Smoothing, resolved.MinimumFactor, path); err != nil {
		return models.NormalizedLatencyFeedbackConfig{}, err
	}
	return resolved, nil
}
