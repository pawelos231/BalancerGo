package models

import (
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
