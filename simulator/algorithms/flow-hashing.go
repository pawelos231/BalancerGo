package algorithms

// FlowHashing keeps one five-tuple on one stable-ID backend pool.
// Different ports from one source can select different backends.
type FlowHashing struct{}

func (*FlowHashing) Pick(context SelectionContext, candidates []Candidate) (int, error) {
	hash, err := flowHash(context.FlowKey)
	if err != nil {
		return -1, err
	}
	return pickHashedBackend(hash, candidates)
}
