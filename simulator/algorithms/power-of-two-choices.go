package algorithms

import (
	"errors"
	"math/rand"
)

// PowerOfTwoChoices samples two distinct eligible backends and compares their LB mappings.
// The first draw wins a tie. A single eligible backend needs no random draw.
type PowerOfTwoChoices struct {
	RNG *rand.Rand
}

func (algorithm *PowerOfTwoChoices) Pick(_ SelectionContext, candidates []Candidate) (int, error) {
	eligible := make([]int, 0, len(candidates))
	for index, candidate := range candidates {
		hasWeight := candidate.Weight.Value() > 0
		hasRoom := candidate.MaxConnections == 0 || candidate.MappedConnections < candidate.MaxConnections
		if hasWeight && hasRoom {
			eligible = append(eligible, index)
		}
	}
	if len(eligible) == 0 {
		return -1, errors.New("no available backends")
	}
	if len(eligible) == 1 {
		return eligible[0], nil
	}
	if algorithm.RNG == nil {
		algorithm.RNG = rand.New(rand.NewSource(1))
	}

	// Draw from the remaining positions: [0, 1, 2] with first 1 leaves [0, 2].
	firstPosition := algorithm.RNG.Intn(len(eligible))
	secondPosition := algorithm.RNG.Intn(len(eligible) - 1)
	if secondPosition >= firstPosition {
		secondPosition++
	}
	first := eligible[firstPosition]
	second := eligible[secondPosition]
	if candidates[second].MappedConnections < candidates[first].MappedConnections {
		return second, nil
	}
	return first, nil
}
