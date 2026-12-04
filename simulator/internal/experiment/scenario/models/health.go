package models

import (
	"time"
)

// HealthCheckConfig overrides the run-wide backend probe policy.
// Omitted values use defaults; explicit zero values fail validation.
type HealthCheckConfig struct {
	Interval         *time.Duration `json:"intervalNanoseconds,omitempty"`
	Timeout          *time.Duration `json:"timeoutNanoseconds,omitempty"`
	FailureThreshold *int           `json:"failureThreshold,omitempty"`
	SuccessThreshold *int           `json:"successThreshold,omitempty"`
}
