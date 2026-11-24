package telemetry

import "time"

// ProbeObservation is a detached summary of one backend's observed health.
// Counts describe created attempts and resolved results, rather than physical packet copies.
type ProbeObservation struct {
	ObservedHealthy     bool
	AttemptCount        uint64
	ReplyCount          uint64 // Timely replies that resolved a pending attempt.
	TimeoutCount        uint64
	LastAttemptAt       time.Duration
	LastResultAt        time.Duration
	LastReplyAt         time.Duration
	LastResultSucceeded bool // Meaningful after at least one reply or timeout.
	LastResponseTime    time.Duration
	ResponseTimeTotal   time.Duration // Sum of valid response times; divide by ReplyCount for the mean.
	HasResponse         bool          // Distinguishes no successful observation from a valid zero-time reply.
}
