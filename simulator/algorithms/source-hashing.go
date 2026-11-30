package algorithms

import "errors"

// SourceHashing sends the same source IP to the same stable-ID backend pool.
// If that backend is full, the next backend in sorted ID order gets the new flow.
type SourceHashing struct{}

func (*SourceHashing) Pick(context SelectionContext, candidates []Candidate) (int, error) {
	if context.FlowKey.SrcIP.IsUnspecified() {
		return -1, errors.New("source hashing requires a specified source IPv4 address")
	}
	key := context.FlowKey.SrcIP.String()
	return pickHashedBackend(hashStrings("source-v1", key), candidates)
}
