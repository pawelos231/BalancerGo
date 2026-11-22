package algorithms

import "errors"

// ShortestExpectedDelay compares (LB mappings + the new mapping) / effective weight.
// For example, empty A at weight 0.25 scores 4; B with one mapping at weight 1 scores 2.
type ShortestExpectedDelay struct{}

func (*ShortestExpectedDelay) Pick(_ SelectionContext, candidates []Candidate) (int, error) {
	selected := -1
	for index, candidate := range candidates {
		weight := candidate.Weight.Value()
		hasRoom := candidate.MaxConnections == 0 || candidate.MappedConnections < candidate.MaxConnections
		if weight == 0 || !hasRoom {
			continue
		}
		if selected == -1 {
			selected = index
			continue
		}

		// Convert before adding one, so a maximum uint32 count cannot wrap to zero.
		// Cross multiplication also avoids division by very small positive weights.
		current := candidates[selected]
		candidateLoad := (float64(candidate.MappedConnections) + 1) * current.Weight.Value()
		selectedLoad := (float64(current.MappedConnections) + 1) * weight
		if candidateLoad < selectedLoad {
			selected = index
		}
	}
	if selected == -1 {
		return -1, errors.New("no available backends")
	}
	return selected, nil
}
