package validators

import (
	"sort"

	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/randomness"
)

// ValidateRandomProfiles checks every definition, including unused profiles.
// Definitions remain exact; only explicitly bound runtime fields prepare samplers.
func ValidateRandomProfiles(profiles map[string]randomness.Profile) error {
	names := make([]string, 0, len(profiles))
	for name := range profiles {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		path := models.DocumentMapPath("fixed.randomProfiles", name)
		if err := ValidateID(name, path); err != nil {
			return err
		}
		if err := randomness.ValidateProfile(profiles[name]); err != nil {
			return models.RandomProfileError(path, err)
		}
	}
	return nil
}
