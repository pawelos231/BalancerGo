package algorithms

import "errors"

// LeastConnections sends the next new flow to the backend with the fewest LB mappings.
// Half-open and closing mappings count too; ties keep the supplied backend order.
type LeastConnections struct{}

func (*LeastConnections) Pick(_ SelectionContext, candidates []Candidate) (int, error) {
	selected := -1
	for index, candidate := range candidates {
		hasWeight := candidate.Weight.Value() > 0
		hasRoom := candidate.MaxConnections == 0 || candidate.MappedConnections < candidate.MaxConnections
		if !hasWeight || !hasRoom {
			continue
		}

		// Equal counts leave the earlier candidate selected; positive weights do not change LC.
		if selected == -1 || candidate.MappedConnections < candidates[selected].MappedConnections {
			selected = index
		}
	}

	if selected == -1 {
		return -1, errors.New("no available backends")
	}
	return selected, nil
}
