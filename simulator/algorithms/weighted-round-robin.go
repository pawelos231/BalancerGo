package algorithms

import (
	"errors"
	"sync"
)

// WeightedRoundRobin spreads new mappings in proportion to the eligible weights.
// For example, weights 0.25 and 0.75 select indexes 1, 0, 1, 1 in each cycle.
// Its zero value is ready to use.
type WeightedRoundRobin struct {
	mu    sync.Mutex
	cycle []weightedRoundRobinState
}

type weightedRoundRobinState struct {
	id              string
	weight          float64
	selectionCredit float64 // Accumulated weight owed; the greatest credit gets the next mapping.
}

func (rr *WeightedRoundRobin) Pick(_ SelectionContext, candidates []Candidate) (int, error) {
	rr.mu.Lock()
	defer rr.mu.Unlock()

	eligible := make([]int, 0, len(candidates))
	for index, candidate := range candidates {
		hasWeight := candidate.Weight.Value() > 0
		hasRoom := candidate.MaxConnections == 0 || candidate.MappedConnections < candidate.MaxConnections
		if hasWeight && hasRoom {
			eligible = append(eligible, index)
		}
	}
	if len(eligible) == 0 {
		rr.cycle = nil
		return -1, errors.New("no available backends")
	}

	// Credits belong to this eligible ID/order/weight set. A changed set starts
	// a fresh cycle; mapping counts alone do not change an eligible set.
	changed := len(rr.cycle) != len(eligible)
	if !changed {
		for position, index := range eligible {
			candidate := candidates[index]
			state := rr.cycle[position]
			if state.id != candidate.ID || state.weight != candidate.Weight.Value() {
				changed = true
				break
			}
		}
	}
	if changed {
		rr.cycle = make([]weightedRoundRobinState, len(eligible))
		for position, index := range eligible {
			candidate := candidates[index]
			rr.cycle[position] = weightedRoundRobinState{
				id:     candidate.ID,
				weight: candidate.Weight.Value(),
			}
		}
	}

	total := 0.0
	selected := 0
	for position := range rr.cycle {
		state := &rr.cycle[position]
		state.selectionCredit += state.weight
		total += state.weight
		// Strict comparison keeps candidate order when credits tie.
		if state.selectionCredit > rr.cycle[selected].selectionCredit {
			selected = position
		}
	}
	rr.cycle[selected].selectionCredit -= total
	return eligible[selected], nil
}
