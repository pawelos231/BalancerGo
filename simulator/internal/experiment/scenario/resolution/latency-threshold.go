package resolution

import (
	"fmt"

	"load-balancer/internal/control-plane"
	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/experiment/scenario/validators"
)

// normalizeLatencyThreshold resolves only the selected policy's parameters.
func normalizeLatencyThreshold(input *models.LatencyThresholdConfig) (models.NormalizedLatencyThresholdConfig, error) {
	defaults := controlplane.DefaultLatencyThresholdConfig()
	resolved := models.NormalizedLatencyThresholdConfig{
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
		return models.NormalizedLatencyThresholdConfig{}, fmt.Errorf("%slowNanoseconds: must be nonnegative", path)
	}
	if resolved.High <= resolved.Low {
		return models.NormalizedLatencyThresholdConfig{}, fmt.Errorf("%shighNanoseconds: must be greater than lowNanoseconds", path)
	}
	if err := validators.ValidateThresholdSamplesAndFactor(resolved.HighSamples, resolved.LowSamples, resolved.ReducedFactor, path); err != nil {
		return models.NormalizedLatencyThresholdConfig{}, err
	}
	return resolved, nil
}
