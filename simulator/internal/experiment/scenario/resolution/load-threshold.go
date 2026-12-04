package resolution

import (
	"fmt"
	"math"

	"load-balancer/internal/control-plane"
	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/experiment/scenario/validators"
)

// normalizeLoadThreshold resolves pressure thresholds only for the selected policy.
func normalizeLoadThreshold(input *models.LoadThresholdConfig) (models.NormalizedLoadThresholdConfig, error) {
	defaults := controlplane.DefaultLoadThresholdConfig()
	resolved := models.NormalizedLoadThresholdConfig{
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
	const path = "fixed.controlPlane.loadThreshold."
	if math.IsNaN(resolved.Low) || math.IsInf(resolved.Low, 0) || resolved.Low < 0 || resolved.Low >= 1 {
		return models.NormalizedLoadThresholdConfig{}, fmt.Errorf("%slow: must be finite and in [0,1)", path)
	}
	if math.IsNaN(resolved.High) || math.IsInf(resolved.High, 0) || resolved.High <= resolved.Low || resolved.High > 1 {
		return models.NormalizedLoadThresholdConfig{}, fmt.Errorf("%shigh: must be finite, greater than low and at most 1", path)
	}
	if err := validators.ValidateThresholdSamplesAndFactor(resolved.HighSamples, resolved.LowSamples, resolved.ReducedFactor, path); err != nil {
		return models.NormalizedLoadThresholdConfig{}, err
	}
	return resolved, nil
}
