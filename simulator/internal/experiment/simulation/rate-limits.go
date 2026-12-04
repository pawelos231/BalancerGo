package simulation

import (
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/nodes/server"
)

func configuredRateLimits(config scenariomodels.NormalizedProtectionConfig) server.RateLimitsConfig {
	return server.RateLimitsConfig{
		IP:     configuredRateLimit(config.RateLimits.IP),
		Global: configuredRateLimit(config.RateLimits.Global),
	}
}

func configuredRateLimit(config scenariomodels.NormalizedRateLimitConfig) server.RateLimitConfig {
	if !config.Enabled {
		return server.RateLimitConfig{}
	}
	return server.RateLimitConfig{
		PacketsPerSecond: config.PacketsPerSecond,
		BurstPackets:     config.BurstPackets,
	}
}
