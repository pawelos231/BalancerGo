package source

// FloatSampler is prepared without consuming randomness and uses a caller-owned stream.
type FloatSampler interface{ Sample(RNG) float64 }

// QuantileSampler exposes the prepared inverse without drawing randomness.
// QuantileBounds returns an enclosing range over reachable midpoint fractions
// and a probability allowance for floating interpolation. It evaluates two bounds.
type QuantileSampler interface {
	FloatSampler
	Quantile(float64) float64
	QuantileBounds() (lower, upper, probabilityError float64)
}

// IntegerSampler returns whole base units without losing large integers through float64.
type IntegerSampler interface{ Sample(RNG) int64 }
