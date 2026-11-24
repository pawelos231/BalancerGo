package balancer

import (
	"time"

	"load-balancer/server"
)

// ProbeObservation is a detached summary of one backend's observed health.
// Counts describe created attempts and resolved results, rather than physical packet copies.
type ProbeObservation struct {
	ObservedHealthy   bool
	AttemptCount      uint64
	ReplyCount        uint64 // Timely replies that resolved a pending attempt.
	TimeoutCount      uint64
	LastAttemptAt     time.Duration
	LastResultAt      time.Duration
	LastReplyAt       time.Duration
	LastResponseTime  time.Duration
	ResponseTimeTotal time.Duration // Sum of valid response times; divide by ReplyCount for the mean.
	HasResponse       bool          // Distinguishes no successful observation from a valid zero-time reply.
}

// ProbeObservation returns only values; missing and retired backends have no observation.
func (lb *LoadBalancer) ProbeObservation(srv *server.Server) (ProbeObservation, bool) {
	check := lb.health[srv]
	if lb.closed || check == nil {
		return ProbeObservation{}, false
	}
	return check.observation(), true
}

// SetProbeObserver receives each resolved result after health and counters are consistent.
// The callback runs on the engine owner and may retire a backend or stop the LB; nil removes it.
func (lb *LoadBalancer) SetProbeObserver(observer func(string, ProbeObservation)) {
	lb.probeObserver = observer
}

// Reuse existing attempt identity and timing state instead of keeping duplicate counters.
func (check *healthCheck) observation() ProbeObservation {
	return ProbeObservation{
		ObservedHealthy:   check.healthy,
		AttemptCount:      check.serial,
		ReplyCount:        check.replyCount,
		TimeoutCount:      check.timeoutCount,
		LastAttemptAt:     check.probeStartedAt,
		LastResultAt:      check.lastResultAt,
		LastReplyAt:       check.lastReplyAt,
		LastResponseTime:  check.lastResponseTime,
		ResponseTimeTotal: check.responseTimeTotal,
		HasResponse:       check.replyCount != 0,
	}
}
