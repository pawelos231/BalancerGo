package balancer

import (
	"load-balancer/controlplane"
	"load-balancer/host"
	"load-balancer/server"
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
	forward := lb.controlWork.Put(controlWorkContext{receiver: receiver, kind: kind, token: token})
	if !lb.processor.SubmitTask(lb, balancerControlDecisionWork, forward) {
		lb.controlWork.Take(forward)
		return false
	}
	return true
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
	check := lb.health[backend]
	if lb.closed || check == nil {
		return controlplane.Backend{}, false
	}
	return controlplane.Backend{
		ID: backend.ID, NodeLifetime: check.nodeLifetime, BaseRevision: check.baseRevision,
		BaseWeight: check.weights.base.Value(), ProposedWeight: check.weights.proposed.Value(),
		AppliedWeight: check.appliedWeight(), Draining: check.draining,
		Probe: check.observation(), ResourceReport: check.resourceReport,
	}, true
}
