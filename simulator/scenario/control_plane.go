package scenario

import (
	"fmt"
	"time"
)

// ControlPlaneConfig supplies optional run-wide policy and decision settings.
// Omitted or null fields use defaults; a zero decision interval selects fresh receipts.
type ControlPlaneConfig struct {
	Policy           *string                 `json:"policy,omitempty"`
	ReportInterval   *time.Duration          `json:"reportIntervalNanoseconds,omitempty"`
	DecisionClock    *string                 `json:"decisionClock,omitempty"`
	DecisionInterval *time.Duration          `json:"decisionIntervalNanoseconds,omitempty"`
	FreshnessWindow  *time.Duration          `json:"freshnessWindowNanoseconds,omitempty"`
	LatencyThreshold *LatencyThresholdConfig `json:"latencyThreshold,omitempty"`
	LoadThreshold    *LoadThresholdConfig    `json:"loadThreshold,omitempty"`
	LatencyFeedback  *LatencyFeedbackConfig  `json:"latencyFeedback,omitempty"`
	LoadFeedback     *LoadFeedbackConfig     `json:"loadFeedback,omitempty"`
}

// normalizeControlPlane fills defaults and checks the selected decision clock's timing.
func normalizeControlPlane(input *ControlPlaneConfig) (NormalizedControlPlaneConfig, error) {
	resolved := NormalizedControlPlaneConfig{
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
		return NormalizedControlPlaneConfig{}, fmt.Errorf(
			"fixed.controlPlane.policy: must be static, latency-threshold, load-threshold, latency-feedback or load-feedback",
		)
	}
	if resolved.ReportInterval <= 0 {
		return NormalizedControlPlaneConfig{}, fmt.Errorf("fixed.controlPlane.reportIntervalNanoseconds: must be positive")
	}
	if resolved.DecisionClock != "virtual" && resolved.DecisionClock != "real" {
		return NormalizedControlPlaneConfig{}, fmt.Errorf("fixed.controlPlane.decisionClock: must be virtual or real")
	}
	if resolved.DecisionInterval < 0 {
		return NormalizedControlPlaneConfig{}, fmt.Errorf("fixed.controlPlane.decisionIntervalNanoseconds: must be nonnegative")
	}
	if resolved.DecisionClock == "real" && resolved.DecisionInterval == 0 {
		return NormalizedControlPlaneConfig{}, fmt.Errorf(
			"fixed.controlPlane.decisionIntervalNanoseconds: must be positive with the real decision clock",
		)
	}
	if resolved.FreshnessWindow <= 0 {
		return NormalizedControlPlaneConfig{}, fmt.Errorf("fixed.controlPlane.freshnessWindowNanoseconds: must be positive")
	}
	if input != nil {
		if input.LatencyThreshold != nil && resolved.Policy != "latency-threshold" {
			return NormalizedControlPlaneConfig{}, fmt.Errorf(
				"fixed.controlPlane.latencyThreshold: requires the latency-threshold policy",
			)
		}
		if input.LoadThreshold != nil && resolved.Policy != "load-threshold" {
			return NormalizedControlPlaneConfig{}, fmt.Errorf(
				"fixed.controlPlane.loadThreshold: requires the load-threshold policy",
			)
		}
		if input.LatencyFeedback != nil && resolved.Policy != "latency-feedback" {
			return NormalizedControlPlaneConfig{}, fmt.Errorf(
				"fixed.controlPlane.latencyFeedback: requires the latency-feedback policy",
			)
		}
		if input.LoadFeedback != nil && resolved.Policy != "load-feedback" {
			return NormalizedControlPlaneConfig{}, fmt.Errorf(
				"fixed.controlPlane.loadFeedback: requires the load-feedback policy",
			)
		}
	}
	switch resolved.Policy {
	case "latency-threshold":
		parameters, err := normalizeLatencyThreshold(input.LatencyThreshold)
		if err != nil {
			return NormalizedControlPlaneConfig{}, err
		}
		resolved.LatencyThreshold = &parameters
	case "load-threshold":
		parameters, err := normalizeLoadThreshold(input.LoadThreshold)
		if err != nil {
			return NormalizedControlPlaneConfig{}, err
		}
		resolved.LoadThreshold = &parameters
	case "latency-feedback":
		parameters, err := normalizeLatencyFeedback(input.LatencyFeedback)
		if err != nil {
			return NormalizedControlPlaneConfig{}, err
		}
		resolved.LatencyFeedback = &parameters
	case "load-feedback":
		parameters, err := normalizeLoadFeedback(input.LoadFeedback)
		if err != nil {
			return NormalizedControlPlaneConfig{}, err
		}
		resolved.LoadFeedback = &parameters
	}
	return resolved, nil
}

// validateControlPlaneAlgorithm checks that adaptive weights affect new routing choices.
func validateControlPlaneAlgorithm(config NormalizedControlPlaneConfig, algorithm, path string) error {
	if config.Policy == "static" {
		return nil
	}
	switch algorithm {
	case "weightedRoundRobin", "weightedLeastConnections", "shortestExpectedDelay", "neverQueue":
		return nil
	default:
		return fmt.Errorf(
			"%s: %s requires weightedRoundRobin, weightedLeastConnections, shortestExpectedDelay or neverQueue",
			path, config.Policy,
		)
	}
}
