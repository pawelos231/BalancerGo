package validators

import (
	"fmt"

	"load-balancer/internal/experiment/scenario/models"
)

// ValidateControlPlaneAlgorithm checks that adaptive weights affect new routing choices.
func ValidateControlPlaneAlgorithm(config models.NormalizedControlPlaneConfig, algorithm, path string) error {
	if config.Policy == "static" {
		return nil
	}
	switch algorithm {
	case "weightedRoundRobin", "weightedLeastConnections", "shortestExpectedDelay", "neverQueue":
		return nil
	default:
		return fmt.Errorf(
			"%s: %s requires weightedRoundRobin, weightedLeastConnections, shortestExpectedDelay or neverQueue",
			path, config.Policy,
		)
	}
}
