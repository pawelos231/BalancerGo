package balancer

import (
	"load-balancer/server"
	"load-balancer/telemetry"
)

// ProbeObservation returns only values; missing and retired backends have no observation.
func (lb *LoadBalancer) ProbeObservation(srv *server.Server) (telemetry.ProbeObservation, bool) {
	check := lb.health[srv]
	if lb.closed || check == nil {
		return telemetry.ProbeObservation{}, false
	}
	return check.observation(), true
}

// SetProbeObserver receives each resolved result after health and counters are consistent.
// The callback runs on the engine owner and may retire a backend or stop the LB; nil removes it.
func (lb *LoadBalancer) SetProbeObserver(observer func(string, telemetry.ProbeObservation)) {
	lb.probeObserver = observer
}

// Reuse existing attempt identity and timing state instead of keeping duplicate counters.
func (check *healthCheck) observation() telemetry.ProbeObservation {
	return telemetry.ProbeObservation{
		ObservedHealthy:     check.healthy,
		AttemptCount:        check.serial,
		ReplyCount:          check.replyCount,
		TimeoutCount:        check.timeoutCount,
		LastAttemptAt:       check.probeStartedAt,
		LastResultAt:        check.lastResultAt,
		LastReplyAt:         check.lastReplyAt,
		LastResultSucceeded: check.lastResultSucceeded,
		LastResponseTime:    check.lastResponseTime,
		ResponseTimeTotal:   check.responseTimeTotal,
		HasResponse:         check.replyCount != 0,
	}
}
