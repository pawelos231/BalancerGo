package validators

import (
	"fmt"
	"math"
)

// ValidateFeedbackGains checks the shared smoothing and minimum scaling limits.
func ValidateFeedbackGains(smoothing, minimumFactor float64, path string) error {
	if math.IsNaN(smoothing) || math.IsInf(smoothing, 0) || smoothing <= 0 || smoothing > 1 {
		return fmt.Errorf("%ssmoothing: must be finite and in (0,1]", path)
	}
	if math.IsNaN(minimumFactor) || math.IsInf(minimumFactor, 0) || minimumFactor < 0 || minimumFactor > 1 {
		return fmt.Errorf("%sminimumFactor: must be finite and in 0..1", path)
	}
	return nil
}
