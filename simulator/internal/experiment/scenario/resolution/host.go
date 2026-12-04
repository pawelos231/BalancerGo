package resolution

import (
	"fmt"
	"time"

	"load-balancer/internal/host"
	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/experiment/scenario/validators"
)

// DefaultHostConfig retains instant packet handling until CPU cost is enabled.
func DefaultHostConfig() models.NormalizedHostConfig {
	defaults := host.DefaultConfig()
	return models.NormalizedHostConfig{
		Cores:                defaults.Cores,
		PacketProcessingTime: defaults.PacketProcessingTime,
		QueueCapacity:        defaults.QueueCapacity,
	}
}

// normalizeHost keeps an explicit zero queue or disabled CPU cost.
func normalizeHost(config models.HostConfig, duration time.Duration, path string) (models.NormalizedHostConfig, error) {
	resolved := DefaultHostConfig()
	if config.Cores != nil {
		resolved.Cores = *config.Cores
	}
	if config.PacketProcessingTime != nil {
		resolved.PacketProcessingTime = *config.PacketProcessingTime
	}
	if config.PacketProcessingTimeProfile != nil {
		if config.PacketProcessingTime != nil {
			return models.NormalizedHostConfig{}, fmt.Errorf("%s.packetProcessingTimeProfile: cannot be combined with packetProcessingTimeNanoseconds", path)
		}
		if err := validators.ValidateID(*config.PacketProcessingTimeProfile, path+".packetProcessingTimeProfile"); err != nil {
			return models.NormalizedHostConfig{}, err
		}
		resolved.PacketProcessingTimeProfile = *config.PacketProcessingTimeProfile
	}
	if config.QueueCapacity != nil {
		resolved.QueueCapacity = *config.QueueCapacity
	}
	if config.Availability != nil {
		if err := validators.ValidateCPUAvailability(*config.Availability, resolved.Cores, path+".availability"); err != nil {
			return models.NormalizedHostConfig{}, err
		}
		resolved.Availability = *config.Availability
	}

	if resolved.Cores < 1 || resolved.Cores > models.MaxHostCores {
		return models.NormalizedHostConfig{}, fmt.Errorf("%s.cores: must be in 1..%d", path, models.MaxHostCores)
	}
	if resolved.PacketProcessingTime < 0 {
		return models.NormalizedHostConfig{}, fmt.Errorf("%s.packetProcessingTimeNanoseconds: must be nonnegative", path)
	}
	if resolved.QueueCapacity < 0 || resolved.QueueCapacity > models.MaxHostQueueCapacity {
		return models.NormalizedHostConfig{}, fmt.Errorf("%s.queueCapacity: must be in 0..%d", path, models.MaxHostQueueCapacity)
	}
	resource := host.Config{
		AvailabilityEnabled:         resolved.Availability.Enabled(),
		Cores:                       resolved.Cores,
		PacketProcessingTime:        resolved.PacketProcessingTime,
		PacketProcessingTimeProfile: resolved.PacketProcessingTimeProfile,
		QueueCapacity:               resolved.QueueCapacity,
	}
	if err := resource.Validate(duration); err != nil {
		return models.NormalizedHostConfig{}, fmt.Errorf("%s: %w", path, err)
	}
	return resolved, nil
}
