package algorithms

import (
	packetmodel "load-balancer/internal/network/packet"
)

// SelectionContext identifies the new client -> LB flow being assigned.
// A source-based algorithm can use FlowKey.SrcIP; flow hashing can use all five fields.
type SelectionContext struct {
	FlowKey packetmodel.ClientKey
}

// Candidate contains settings and mapping counts known to the load balancer.
// MappedConnections counts LB mappings, independently of backend TCP connections.
type Candidate struct {
	// ID stays the same when filtering changes the candidate's index.
	ID                string
	Weight            Weight // Effective weight; the zero value means the default 1.
	MaxConnections    uint32 // Zero means unlimited.
	MappedConnections uint32
}

// Algorithm chooses a backend; the simulation owner calls it from one goroutine.
// Each simulation keeps its own algorithm instance, so no internal locks are needed.
type Algorithm interface {
	// Pick returns an index in the supplied candidate order; it must not reorder the slice.
	// The LB excludes unhealthy/draining backends and zero effective weights before selection.
	// If no candidate can accept a new mapping, return -1 and an error.
	Pick(SelectionContext, []Candidate) (int, error)
}
