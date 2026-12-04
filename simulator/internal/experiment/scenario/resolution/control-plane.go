package resolution

import (
	"fmt"
	"time"

	"load-balancer/internal/experiment/scenario/models"
)

// normalizeControlPlane fills defaults and checks the selected decision clock's timing.
func normalizeControlPlane(input *models.ControlPlaneConfig) (models.NormalizedControlPlaneConfig, error) {
	resolved := models.NormalizedControlPlaneConfig{
		Policy:          "static",
		ReportInterval:  time.Second,
		DecisionClock:   "virtual",
		FreshnessWindow: 5 * time.Second,
	}
	if input != nil {
		if input.Policy != nil {
			resolved.Policy = *input.Policy
		}
		if input.ReportInterval != nil {
			resolved.ReportInterval = *input.ReportInterval
		}
		if input.DecisionClock != nil {
			resolved.DecisionClock = *input.DecisionClock
		}
		if input.DecisionInterval != nil {
			resolved.DecisionInterval = *input.DecisionInterval
		}
		if input.FreshnessWindow != nil {
			resolved.FreshnessWindow = *input.FreshnessWindow
		}
	}
	switch resolved.Policy {
	case "static", "latency-threshold", "load-threshold", "latency-feedback", "load-feedback":
	default:
		return models.NormalizedControlPlaneConfig{}, fmt.Errorf(
			"fixed.controlPlane.policy: must be static, latency-threshold, load-threshold, latency-feedback or load-feedback",
		)
	}
	if resolved.ReportInterval <= 0 {
		return models.NormalizedControlPlaneConfig{}, fmt.Errorf("fixed.controlPlane.reportIntervalNanoseconds: must be positive")
	}
	if resolved.DecisionClock != "virtual" && resolved.DecisionClock != "real" {
		return models.NormalizedControlPlaneConfig{}, fmt.Errorf("fixed.controlPlane.decisionClock: must be virtual or real")
	}
	if resolved.DecisionInterval < 0 {
		return models.NormalizedControlPlaneConfig{}, fmt.Errorf("fixed.controlPlane.decisionIntervalNanoseconds: must be nonnegative")
	}
	if resolved.DecisionClock == "real" && resolved.DecisionInterval == 0 {
		return models.NormalizedControlPlaneConfig{}, fmt.Errorf(
			"fixed.controlPlane.decisionIntervalNanoseconds: must be positive with the real decision clock",
		)
	}
	if resolved.FreshnessWindow <= 0 {
		return models.NormalizedControlPlaneConfig{}, fmt.Errorf("fixed.controlPlane.freshnessWindowNanoseconds: must be positive")
	}
	if input != nil {
		if input.LatencyThreshold != nil && resolved.Policy != "latency-threshold" {
			return models.NormalizedControlPlaneConfig{}, fmt.Errorf(
				"fixed.controlPlane.latencyThreshold: requires the latency-threshold policy",
			)
		}
		if input.LoadThreshold != nil && resolved.Policy != "load-threshold" {
			return models.NormalizedControlPlaneConfig{}, fmt.Errorf(
				"fixed.controlPlane.loadThreshold: requires the load-threshold policy",
			)
		}
		if input.LatencyFeedback != nil && resolved.Policy != "latency-feedback" {
			return models.NormalizedControlPlaneConfig{}, fmt.Errorf(
				"fixed.controlPlane.latencyFeedback: requires the latency-feedback policy",
			)
		}
		if input.LoadFeedback != nil && resolved.Policy != "load-feedback" {
			return models.NormalizedControlPlaneConfig{}, fmt.Errorf(
				"fixed.controlPlane.loadFeedback: requires the load-feedback policy",
			)
		}
	}
	switch resolved.Policy {
	case "latency-threshold":
		parameters, err := normalizeLatencyThreshold(input.LatencyThreshold)
		if err != nil {
			return models.NormalizedControlPlaneConfig{}, err
		}
		resolved.LatencyThreshold = &parameters
	case "load-threshold":
		parameters, err := normalizeLoadThreshold(input.LoadThreshold)
		if err != nil {
			return models.NormalizedControlPlaneConfig{}, err
		}
		resolved.LoadThreshold = &parameters
	case "latency-feedback":
		parameters, err := normalizeLatencyFeedback(input.LatencyFeedback)
		if err != nil {
			return models.NormalizedControlPlaneConfig{}, err
		}
		resolved.LatencyFeedback = &parameters
	case "load-feedback":
		parameters, err := normalizeLoadFeedback(input.LoadFeedback)
		if err != nil {
			return models.NormalizedControlPlaneConfig{}, err
		}
		resolved.LoadFeedback = &parameters
	}
	return resolved, nil
}
