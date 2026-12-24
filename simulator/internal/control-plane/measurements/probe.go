package measurements

import "time"

// ProbeObservation is a detached summary for one backend and one probe purpose.
// Counts describe created attempts and resolved results, rather than physical packet copies.
// ObservedHealthy belongs only to health checks; latency results never set health.
type ProbeObservation struct {
	AttemptCount        uint64
	ReplyCount          uint64 // Timely replies that resolved a pending attempt.
	TimeoutCount        uint64
	LastAttemptAt       time.Duration
	LastResultAt        time.Duration
	LastReplyAt         time.Duration
	LastResponseTime    time.Duration
	ResponseTimeTotal   time.Duration // Sum of valid response times; divide by ReplyCount for the mean.
	ObservedHealthy     bool
	LastResultSucceeded bool // Meaningful after at least one reply or timeout.
	HasResponse         bool // Distinguishes no successful observation from a valid zero-time reply.
}
