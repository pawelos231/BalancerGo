package balancer

import (
	"load-balancer/internal/control-plane/measurements"
	"load-balancer/nodes/server"
)

// SubmitControlProbe shares probe CPU, transport and forwarding impairments with
// health checks. The caller owns latency attempt identity, timing and results.
func (lb *LoadBalancer) SubmitControlProbe(srv *server.Server, probe measurements.Probe) bool {
	check := lb.health.Get(srv)
	if lb.closed || check == nil || probe.Purpose != measurements.LatencyProbe {
		return false
	}
	return lb.cpu.SubmitProbe(balancerProbeSendWork, probeWorkContext{
		server: srv, check: check, probe: probe,
	})
}

// SetControlProbeReplyObserver receives latency replies after shared packet CPU
// service and backend lifetime validation. Duplicate and late replies still pay
// CPU; the caller decides whether they resolve an attempt. Nil removes the observer.
// The callback runs on the engine owner and may retire a backend or stop the LB.
func (lb *LoadBalancer) SetControlProbeReplyObserver(observer func(*server.Server, measurements.Probe)) {
	lb.controlProbeObserver = observer
}
