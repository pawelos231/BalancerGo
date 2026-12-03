package balancer

import (
	"load-balancer/server"
	"load-balancer/telemetry"
)

// ProbeObservation returns only values; missing and retired backends have no observation.
func (lb *LoadBalancer) ProbeObservation(srv *server.Server) (telemetry.ProbeObservation, bool) {
	check := lb.health.Get(srv)
	if lb.closed || check == nil {
		return telemetry.ProbeObservation{}, false
	}
	return check.Observation(), true
}

// SetProbeObserver receives each resolved result after health and counters are consistent.
// The callback runs on the engine owner and may retire a backend or stop the LB; nil removes it.
func (lb *LoadBalancer) SetProbeObserver(observer func(string, telemetry.ProbeObservation)) {
	lb.probeObserver = observer
}
