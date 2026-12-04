package models

import (
	"time"
)

// LatencyFeedbackConfig supplies optional RTT reference, smoothing and minimum factor settings.
// Null fields use defaults; explicit zero remains a declared value to validate.
type LatencyFeedbackConfig struct {
	Reference     *time.Duration `json:"referenceNanoseconds,omitempty"`
	Smoothing     *float64       `json:"smoothing,omitempty"`
	MinimumFactor *float64       `json:"minimumFactor,omitempty"`
}
