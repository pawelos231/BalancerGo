package balancer

import (
	"errors"

	"load-balancer/algorithms"
	"load-balancer/server"
)

// backendWeights keeps the user's declaration apart from the weight used for routing.
// Manual weights apply the declaration unchanged; both omitted values default to 1.
type backendWeights struct {
	declared  algorithms.Weight
	effective algorithms.Weight
}

// SetBackendManualWeight applies a checked declaration to new mapping choices.
// For example, zero stops new assignments but leaves existing TCP routes pinned.
func (lb *LoadBalancer) SetBackendManualWeight(
	backend *server.Server,
	weight algorithms.Weight,
) error {
	check := lb.health[backend]
	if lb.closed || check == nil {
		return errors.New("balancer: cannot set weight for an unregistered backend")
	}

	check.weights = backendWeights{declared: weight, effective: weight}
	return nil
}
