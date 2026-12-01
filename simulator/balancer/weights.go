package balancer

import (
	"errors"
	"fmt"

	"load-balancer/algorithms"
	"load-balancer/model"
	"load-balancer/server"
	"load-balancer/telemetry"
)

// backendWeights separates the declaration, nominal source and controller request.
// A backend starts with the default 1 at each stage.
type backendWeights struct {
	declared algorithms.Weight
	base     algorithms.Weight
	proposed algorithms.Weight
}

// BackendView pairs server counters with LB-owned weights and probe observations.
// For example, declared 0 remains visible even while existing routes stay active.
type BackendView struct {
	State          model.ServerState
	ResourceReport telemetry.Observation
	Probe          telemetry.ProbeObservation
	DeclaredWeight algorithms.Weight
	NodeLifetime   uint64
	BaseWeight     float64 // Nominal manual or automatic source.
	ProposedWeight float64 // Last validated controller request.
	AppliedWeight  float64 // Proposed value after observed health and drain.
}

// SetBackendManualWeight applies a checked declaration to new mapping choices.
// For example, zero stops new assignments but leaves existing TCP routes pinned.
func (lb *LoadBalancer) SetBackendManualWeight(
	backend *server.Server,
	weight algorithms.Weight,
) error {
	return lb.SetBackendBaseWeights(backend, weight, weight)
}

// SetBackendBaseWeights records source metadata; a numeric base change resets its proposal.
func (lb *LoadBalancer) SetBackendBaseWeights(
	backend *server.Server,
	declared, base algorithms.Weight,
) error {
	check := lb.health[backend]
	if lb.closed || check == nil {
		return errors.New("balancer: cannot set weight for an unregistered backend")
	}

	previousBase := check.weights.base.Value()
	baseChanged := base.Value() != previousBase
	if baseChanged {
		check.baseRevision++
	}
	proposalStillAtBase := check.weights.proposed.Value() == previousBase
	// Refresh default/explicit metadata too when the controller still uses the base.
	if baseChanged || proposalStillAtBase {
		check.weights.proposed = base
	}
	check.weights.declared, check.weights.base = declared, base
	return nil
}

// ProposedWeight identifies the backend lifetime observed by one controller decision.
type ProposedWeight struct {
	BackendID    string
	NodeLifetime uint64
	Weight       float64
}

// ApplyProposedWeights validates the complete decision before changing any backend.
func (lb *LoadBalancer) ApplyProposedWeights(proposals []ProposedWeight) error {
	if lb.closed {
		return errors.New("balancer: cannot apply weights after shutdown")
	}
	byID := make(map[string]*healthCheck, len(lb.servers))
	for _, backend := range lb.servers {
		byID[backend.ID] = lb.health[backend]
	}
	checks := make([]*healthCheck, len(proposals))
	weights := make([]algorithms.Weight, len(proposals))
	seen := make(map[string]bool, len(proposals))
	for index, proposal := range proposals {
		check := byID[proposal.BackendID]
		if check == nil || check.nodeLifetime != proposal.NodeLifetime {
			return fmt.Errorf("balancer: unknown backend lifetime %s", proposal.BackendID)
		}
		if seen[proposal.BackendID] {
			return fmt.Errorf("balancer: duplicate weight proposal for %s", proposal.BackendID)
		}
		weight, err := algorithms.NewWeight(proposal.Weight)
		if err != nil {
			return fmt.Errorf("balancer: backend %s: %w", proposal.BackendID, err)
		}
		if weight.Value() == check.weights.base.Value() {
			weight = check.weights.base
		}
		seen[proposal.BackendID] = true
		checks[index], weights[index] = check, weight
	}
	for index, check := range checks {
		check.weights.proposed = weights[index]
	}
	return nil
}

// appliedWeight masks the retained proposal while health or drain excludes new routes.
func (check *healthCheck) appliedWeight() float64 {
	if !check.healthy || check.draining {
		return 0
	}
	return check.weights.proposed.Value()
}
