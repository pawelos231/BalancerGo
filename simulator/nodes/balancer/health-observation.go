package balancer

import (
	measurements "load-balancer/internal/control-plane/measurements"
	"load-balancer/nodes/server"
)

// ProbeObservation returns only values; missing and retired backends have no observation.
func (lb *LoadBalancer) ProbeObservation(srv *server.Server) (measurements.ProbeObservation, bool) {
	check := lb.health.Get(srv)
	if lb.closed || check == nil {
		return measurements.ProbeObservation{}, false
	}
	return check.Observation(), true
}

// SetProbeObserver receives each resolved result after health and counters are consistent.
// The callback runs on the engine owner and may retire a backend or stop the LB; nil removes it.
func (lb *LoadBalancer) SetProbeObserver(observer func(string, measurements.ProbeObservation)) {
	lb.probeObserver = observer
}
