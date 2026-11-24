package model

import "time"

// HealthCheckConfig controls periodic backend probes in virtual time.
// Timeout may equal Interval; the previous attempt expires before the next starts.
type HealthCheckConfig struct {
	Interval         time.Duration
	Timeout          time.Duration
	FailureThreshold int
	SuccessThreshold int
}

// DefaultHealthCheckConfig observes backend failures and recovery through repeated probes.
func DefaultHealthCheckConfig() HealthCheckConfig {
	return HealthCheckConfig{
		Interval: 2 * time.Second, Timeout: time.Second,
		FailureThreshold: 3, SuccessThreshold: 2,
	}
}

// Valid requires useful thresholds and prevents overlapping probe attempts.
func (config HealthCheckConfig) Valid() bool {
	return config.Interval > 0 && config.Timeout > 0 && config.Timeout <= config.Interval &&
		config.FailureThreshold > 0 && config.SuccessThreshold > 0
}
