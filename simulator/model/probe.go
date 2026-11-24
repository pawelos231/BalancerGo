package model

// Probe is a backend health control datagram, separate from TCP connections.
// Its ID correlates the request and reply without creating a client mapping.
type Probe struct {
	ID uint64
}

// ProbeWireSizeBytes models 64 bytes on each request and each reply, including
// control headers. It consumes physical link capacity without carrying payload.
const ProbeWireSizeBytes = 64
