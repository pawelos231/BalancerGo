package simulation

import (
	"load-balancer/model"
	"load-balancer/scenario"
)

func configuredRateLimits(config scenario.NormalizedProtectionConfig) model.RateLimitsConfig {
	return model.RateLimitsConfig{
		IP:     configuredRateLimit(config.RateLimits.IP),
		Global: configuredRateLimit(config.RateLimits.Global),
	}
}

func configuredRateLimit(config scenario.NormalizedRateLimitConfig) model.RateLimitConfig {
	if !config.Enabled {
		return model.RateLimitConfig{}
	}
	return model.RateLimitConfig{
		PacketsPerSecond: config.PacketsPerSecond,
		BurstPackets:     config.BurstPackets,
	}
}
