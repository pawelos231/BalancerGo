package scenario

import (
	"fmt"
	"time"

	"load-balancer/model"
)

// HealthCheckConfig overrides the run-wide backend probe policy.
// Omitted values use defaults; explicit zero values fail validation.
type HealthCheckConfig struct {
	Interval         *time.Duration `json:"intervalNanoseconds,omitempty"`
	Timeout          *time.Duration `json:"timeoutNanoseconds,omitempty"`
	FailureThreshold *int           `json:"failureThreshold,omitempty"`
	SuccessThreshold *int           `json:"successThreshold,omitempty"`
}

// normalizeHealthChecks fills omitted values and checks that probes cannot overlap.
func normalizeHealthChecks(input *HealthCheckConfig) (NormalizedHealthCheckConfig, error) {
	defaults := model.DefaultHealthCheckConfig()
	resolved := NormalizedHealthCheckConfig{
		Interval: defaults.Interval, Timeout: defaults.Timeout,
		FailureThreshold: defaults.FailureThreshold, SuccessThreshold: defaults.SuccessThreshold,
	}
	if input != nil {
		if input.Interval != nil {
			resolved.Interval = *input.Interval
		}
		if input.Timeout != nil {
			resolved.Timeout = *input.Timeout
		}
		if input.FailureThreshold != nil {
			resolved.FailureThreshold = *input.FailureThreshold
		}
		if input.SuccessThreshold != nil {
			resolved.SuccessThreshold = *input.SuccessThreshold
		}
	}
	if resolved.Interval <= 0 {
		return NormalizedHealthCheckConfig{}, fmt.Errorf("fixed.healthChecks.intervalNanoseconds: must be positive")
	}
	if resolved.Timeout <= 0 {
		return NormalizedHealthCheckConfig{}, fmt.Errorf("fixed.healthChecks.timeoutNanoseconds: must be positive")
	}
	if resolved.Timeout > resolved.Interval {
		return NormalizedHealthCheckConfig{}, fmt.Errorf(
			"fixed.healthChecks.timeoutNanoseconds: must not exceed intervalNanoseconds so probes do not overlap",
		)
	}
	if resolved.FailureThreshold <= 0 {
		return NormalizedHealthCheckConfig{}, fmt.Errorf("fixed.healthChecks.failureThreshold: must be positive")
	}
	if resolved.SuccessThreshold <= 0 {
		return NormalizedHealthCheckConfig{}, fmt.Errorf("fixed.healthChecks.successThreshold: must be positive")
	}
	return resolved, nil
}
