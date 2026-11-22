package algorithms

import "errors"

// WeightedLeastConnections compares LB mapping counts relative to effective weights.
// For example, 2 mappings / 0.5 = 4 loses to 3 / 1 = 3; ties keep backend order.
type WeightedLeastConnections struct{}

func (*WeightedLeastConnections) Pick(_ SelectionContext, candidates []Candidate) (int, error) {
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

		// Compare count/weight by cross multiplication, avoiding division by tiny weights.
		current := candidates[selected]
		candidateLoad := float64(candidate.MappedConnections) * current.Weight.Value()
		selectedLoad := float64(current.MappedConnections) * weight
		if candidateLoad < selectedLoad {
			selected = index
		}
	}

	if selected == -1 {
		return -1, errors.New("no available backends")
	}
	return selected, nil
}
