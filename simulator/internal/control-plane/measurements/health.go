package measurements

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

// ProbePurpose keeps independent probe owners from resolving each other's attempts.
type ProbePurpose uint8

const (
	HealthProbe ProbePurpose = iota
	LatencyProbe
)

// ControlProbeTimeout bounds controller latency attempts independently of
// health-check deadlines, reporting cadence and measurement freshness.
const ControlProbeTimeout = time.Second

// Probe is a backend control datagram, separate from TCP connections.
// Purpose selects its owner; ID correlates that owner's request and reply.
type Probe struct {
	ID      uint64
	Purpose ProbePurpose
}

// ProbeWireSizeBytes models 64 bytes on each request and each reply, including
// control headers. It consumes physical link capacity without carrying payload.
const ProbeWireSizeBytes = 64
