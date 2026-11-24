package balancer

import (
	"errors"

	"load-balancer/algorithms"
	"load-balancer/model"
	"load-balancer/server"
	"load-balancer/telemetry"
)

// backendWeights keeps the user's declaration apart from the weight used for routing.
// Manual weights apply the declaration unchanged; both omitted values default to 1.
type backendWeights struct {
	declared  algorithms.Weight
	effective algorithms.Weight
}

// BackendView pairs server counters with LB-owned weights and probe observations.
// For example, declared 0 remains visible even while existing routes stay active.
type BackendView struct {
	State           model.ServerState
	DeclaredWeight  algorithms.Weight
	EffectiveWeight algorithms.Weight
	Probe           ProbeObservation
	ResourceReport  telemetry.Observation
}

// SetBackendManualWeight applies a checked declaration to new mapping choices.
// For example, zero stops new assignments but leaves existing TCP routes pinned.
func (lb *LoadBalancer) SetBackendManualWeight(
	backend *server.Server,
	weight algorithms.Weight,
) error {
	return lb.SetBackendWeights(backend, weight, weight)
}

// SetBackendWeights commits the declaration and applied value together.
func (lb *LoadBalancer) SetBackendWeights(
	backend *server.Server,
	declared, effective algorithms.Weight,
) error {
	check := lb.health[backend]
	if lb.closed || check == nil {
		return errors.New("balancer: cannot set weight for an unregistered backend")
	}

	check.weights = backendWeights{declared: declared, effective: effective}
	return nil
}
