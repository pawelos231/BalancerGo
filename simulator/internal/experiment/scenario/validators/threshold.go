package validators

import (
	"fmt"
	"math"

	"load-balancer/internal/control-plane"
)

// ValidateThresholdSamplesAndFactor checks common threshold streak and scaling limits.
func ValidateThresholdSamplesAndFactor(highSamples, lowSamples int, factor float64, path string) error {
	if highSamples < 1 || highSamples > controlplane.MaxThresholdSamples {
		return fmt.Errorf("%shighSamples: must be between 1 and %d", path, controlplane.MaxThresholdSamples)
	}
	if lowSamples < 1 || lowSamples > controlplane.MaxThresholdSamples {
		return fmt.Errorf("%slowSamples: must be between 1 and %d", path, controlplane.MaxThresholdSamples)
	}
	if math.IsNaN(factor) || math.IsInf(factor, 0) || factor < 0 || factor > 1 {
		return fmt.Errorf("%sreducedFactor: must be finite and in 0..1", path)
	}
	return nil
}
