package algorithms

import (
	"errors"
	"net/netip"
)

// SourceHashing sends the same source IP to the same stable-ID backend pool.
// If that backend is full, the next backend in sorted ID order gets the new flow.
type SourceHashing struct{}

func (*SourceHashing) Pick(context SelectionContext, candidates []Candidate) (int, error) {
	address, err := netip.ParseAddr(context.FlowKey.SrcIP)
	if err != nil || address.Zone() != "" {
		return -1, errors.New("source hashing requires a valid unzoned source IP")
	}
	// Canonical text makes 192.0.0.1 and ::ffff:192.0.0.1 share the same source.
	key := address.Unmap().String()
	return pickHashedBackend(hashStrings("source-v1", key), candidates)
}
