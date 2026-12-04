package balancer

import (
	"load-balancer/internal/host"
	"load-balancer/internal/control-plane"
	"load-balancer/nodes/server"
)

// SubmitControlDecision shares the ordinary LB CPU without creating packet or mapping state.
func (lb *LoadBalancer) SubmitControlDecision(
	receiver host.WorkReceiver,
	kind host.WorkKind,
	token host.WorkToken,
) bool {
	if lb.closed {
		return false
	}
	return lb.cpu.SubmitControl(balancerControlDecisionWork, receiver, kind, token)
}

// VisitControlBackends reads owner-maintained values without querying physical resources.
func (lb *LoadBalancer) VisitControlBackends(visit func(controlplane.Backend)) {
	for _, backend := range lb.servers {
		value, _ := lb.ControlBackend(backend)
		visit(value)
	}
}

// ControlBackend reads one registered lifetime without querying physical resources.
func (lb *LoadBalancer) ControlBackend(backend *server.Server) (controlplane.Backend, bool) {
	check := lb.health.Get(backend)
	if lb.closed || check == nil {
		return controlplane.Backend{}, false
	}
	return controlplane.Backend{
		ID: backend.ID, NodeLifetime: check.NodeLifetime, BaseRevision: check.BaseRevision,
		BaseWeight: check.Weights.Base.Value(), ProposedWeight: check.Weights.Proposed.Value(),
		AppliedWeight: check.AppliedWeight(), Draining: check.Draining,
		Probe: check.Observation(), ResourceReport: check.ResourceReport,
	}, true
}
