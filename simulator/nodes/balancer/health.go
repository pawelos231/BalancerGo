package balancer

import (
	"load-balancer/internal/control-plane/measurements"
	backendstate "load-balancer/nodes/balancer/internal/backend"
	"load-balancer/nodes/server"
)

// SetHealthCheckConfig installs probe settings before backend registration.
func (lb *LoadBalancer) SetHealthCheckConfig(config measurements.HealthCheckConfig) {
	lb.health.SetConfig(config)
}

// SetBackendProbeSender binds the network path used by one backend's probes.
func (lb *LoadBalancer) SetBackendProbeSender(srv *server.Server, send func(measurements.Probe)) error {
	return lb.health.SetSender(srv, send)
}

// QueueHealthProbe puts a scheduled probe on the CPU shared with packet forwarding.
func (lb *LoadBalancer) QueueHealthProbe(srv *server.Server, check *backendstate.Check, probe measurements.Probe) {
	lb.cpu.SubmitProbe(balancerProbeSendWork, probeWorkContext{
		server: srv, check: check, probe: probe,
	})
}

// ResolvedHealthProbe reports a result after the health owner has updated its state.
func (lb *LoadBalancer) ResolvedHealthProbe(srv *server.Server, check *backendstate.Check) {
	if observer := lb.probeObserver; observer != nil {
		observer(srv.ID, check.Observation())
	}
}

// HandleProbeReply charges the same CPU as TCP, including duplicate or late replies.
func (lb *LoadBalancer) HandleProbeReply(srv *server.Server, probe measurements.Probe) {
	check := lb.health.Get(srv)
	if lb.closed || check == nil {
		return
	}
	lb.cpu.SubmitProbe(balancerProbeReplyWork, probeWorkContext{
		server: srv, check: check, probe: probe,
	})
}
