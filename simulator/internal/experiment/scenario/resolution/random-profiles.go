package resolution

import (
	"math"

	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/randomness"
	"load-balancer/internal/randomness/source"
)

// A CPU binding is checked in every state, including resources born later.
func validateHostProfile(
	config models.NormalizedHostConfig,
	profiles map[string]randomness.Profile,
	preparedSamplers map[string]source.IntegerSampler,
	path string,
) error {
	return prepareIntegerBinding(
		config.PacketProcessingTimeProfile, randomness.UnitNanoseconds, 0, math.MaxInt64,
		profiles, preparedSamplers, path+".packetProcessingTimeProfile",
	)
}
