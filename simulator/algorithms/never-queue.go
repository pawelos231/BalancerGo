package algorithms

// NeverQueue prefers the first eligible backend with no LB mappings.
// When all are occupied, it uses Shortest Expected Delay's weighted estimate.
type NeverQueue struct{}

func (*NeverQueue) Pick(context SelectionContext, candidates []Candidate) (int, error) {
	for index, candidate := range candidates {
		// Zero mappings fit any positive limit; a zero limit means unlimited.
		if candidate.Weight.Value() > 0 && candidate.MappedConnections == 0 {
			return index, nil
		}
	}
	return (&ShortestExpectedDelay{}).Pick(context, candidates)
}
