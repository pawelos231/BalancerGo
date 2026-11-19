package scenario

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"load-balancer/randomness"
	"load-balancer/randomness/source"
)

// validateRandomProfiles checks every definition, including unused profiles.
// Definitions remain exact; only explicitly bound runtime fields prepare samplers.
func validateRandomProfiles(profiles map[string]randomness.Profile) error {
	names := make([]string, 0, len(profiles))
	for name := range profiles {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		path := documentMapPath("fixed.randomProfiles", name)
		if err := validateID(name, path); err != nil {
			return err
		}
		if err := randomness.ValidateProfile(profiles[name]); err != nil {
			return randomProfileError(path, err)
		}
	}
	return nil
}

// A CPU binding is checked in every state, including resources born later.
func validateHostProfile(
	config NormalizedHostConfig,
	profiles map[string]randomness.Profile,
	preparedSamplers map[string]source.IntegerSampler,
	path string,
) error {
	return prepareIntegerBinding(
		config.PacketProcessingTimeProfile, randomness.UnitNanoseconds, 0, math.MaxInt64,
		profiles, preparedSamplers, path+".packetProcessingTimeProfile",
	)
}

// randomProfileError replaces the standalone codec's root with the scenario location.
func randomProfileError(path string, err error) error {
	return fmt.Errorf("%s%s", path, strings.TrimPrefix(err.Error(), "profile"))
}
