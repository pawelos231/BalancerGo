package randomness

import (
	"load-balancer/internal/randomness/source"
)

// RNG supplies uniform full-width words from a caller-owned stream.
type RNG = source.RNG
