package validators

import (
	"fmt"
	"time"

	"load-balancer/internal/experiment/scenario/models"
)

// validatePeriod rejects zero-time recurring phases and conflicting scalar/profile forms.
func validatePeriod(value time.Duration, reference, path string) error {
	if reference != "" {
		if value != 0 {
			return fmt.Errorf("%s: choose a scalar duration or a random profile", path)
		}
		return ValidateID(reference, path+"Profile")
	}
	if value <= 0 {
		return fmt.Errorf("%s: duration must be positive", path)
	}
	return nil
}

func ValidateCPUAvailability(config models.CPUAvailabilityConfig, cores int, path string) error {
	if config.LimitedCores < 0 || config.LimitedCores > cores {
		return fmt.Errorf("%s.limitedCores: must be in 0..%d", path, cores)
	}
	if err := validatePeriod(config.AvailableFor, config.AvailableForProfile, path+".availableFor"); err != nil {
		return err
	}
	return validatePeriod(config.LimitedFor, config.LimitedForProfile, path+".limitedFor")
}

func ValidateBackendAvailability(config models.BackendAvailabilityConfig, path string) error {
	if config.Group != "" {
		if err := ValidateID(config.Group, path+".group"); err != nil {
			return err
		}
	}
	if err := validatePeriod(config.UpFor, config.UpForProfile, path+".upFor"); err != nil {
		return err
	}
	return validatePeriod(config.DownFor, config.DownForProfile, path+".downFor")
}
