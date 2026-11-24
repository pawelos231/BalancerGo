package scenario

import (
	"fmt"
	"time"
)

// ControlPlaneConfig supplies optional run-wide policy and decision settings.
// Omitted or null fields use defaults; a zero decision interval selects fresh receipts.
type ControlPlaneConfig struct {
	Policy           *string        `json:"policy,omitempty"`
	ReportInterval   *time.Duration `json:"reportIntervalNanoseconds,omitempty"`
	DecisionClock    *string        `json:"decisionClock,omitempty"`
	DecisionInterval *time.Duration `json:"decisionIntervalNanoseconds,omitempty"`
	FreshnessWindow  *time.Duration `json:"freshnessWindowNanoseconds,omitempty"`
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
	if resolved.Policy != "static" {
		return NormalizedControlPlaneConfig{}, fmt.Errorf("fixed.controlPlane.policy: must be static")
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
	return resolved, nil
}
