package resolution

import (
	"fmt"
	"math"

	"load-balancer/internal/control-plane"
	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/experiment/scenario/validators"
)

// normalizeLoadFeedback resolves concrete parameters for the selected load policy.
func normalizeLoadFeedback(input *models.LoadFeedbackConfig) (models.NormalizedLoadFeedbackConfig, error) {
	defaults := controlplane.DefaultLoadFeedbackConfig()
	resolved := models.NormalizedLoadFeedbackConfig{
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
		return models.NormalizedLoadFeedbackConfig{}, fmt.Errorf("%stargetPressure: must be finite and in (0,1]", path)
	}
	if err := validators.ValidateFeedbackGains(resolved.Smoothing, resolved.MinimumFactor, path); err != nil {
		return models.NormalizedLoadFeedbackConfig{}, err
	}
	return resolved, nil
}
