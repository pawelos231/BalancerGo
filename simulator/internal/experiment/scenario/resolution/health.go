package resolution

import (
	"fmt"

	"load-balancer/internal/control-plane/measurements"
	"load-balancer/internal/experiment/scenario/models"
)

// normalizeHealthChecks fills omitted values and checks that probes cannot overlap.
func normalizeHealthChecks(input *models.HealthCheckConfig) (models.NormalizedHealthCheckConfig, error) {
	defaults := measurements.DefaultHealthCheckConfig()
	resolved := models.NormalizedHealthCheckConfig{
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
		return models.NormalizedHealthCheckConfig{}, fmt.Errorf("fixed.healthChecks.intervalNanoseconds: must be positive")
	}
	if resolved.Timeout <= 0 {
		return models.NormalizedHealthCheckConfig{}, fmt.Errorf("fixed.healthChecks.timeoutNanoseconds: must be positive")
	}
	if resolved.Timeout > resolved.Interval {
		return models.NormalizedHealthCheckConfig{}, fmt.Errorf(
			"fixed.healthChecks.timeoutNanoseconds: must not exceed intervalNanoseconds so probes do not overlap",
		)
	}
	if resolved.FailureThreshold <= 0 {
		return models.NormalizedHealthCheckConfig{}, fmt.Errorf("fixed.healthChecks.failureThreshold: must be positive")
	}
	if resolved.SuccessThreshold <= 0 {
		return models.NormalizedHealthCheckConfig{}, fmt.Errorf("fixed.healthChecks.successThreshold: must be positive")
	}
	return resolved, nil
}
