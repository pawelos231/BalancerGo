package controlplane

// smoothedWeight takes one gradual step from the accepted proposal toward its desired value.
func smoothedWeight(current, desired, smoothing float64) float64 {
	// Start from the smaller endpoint to preserve tiny positive weights.
	if desired < current {
		return desired + (1-smoothing)*(current-desired)
	}
	return current + smoothing*(desired-current)
}
