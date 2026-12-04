package resolution

import (
	"fmt"

	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/network/protocols/tcp"
)

// normalizeProtection copies optional raw scopes into detached comparable values.
func normalizeProtection(input *models.ProtectionConfig, path string) (models.NormalizedProtectionConfig, error) {
	resolved := models.NormalizedProtectionConfig{
		HandshakeLimit: tcp.DefaultHandshakeLimit,
		SYNCookies:     tcp.SYNCookiesOff,
	}
	if input == nil {
		return resolved, nil
	}
	if input.HandshakeLimit != nil {
		resolved.HandshakeLimit = *input.HandshakeLimit
	}
	if input.SYNCookies != nil {
		if !input.SYNCookies.Valid() {
			return models.NormalizedProtectionConfig{}, fmt.Errorf("%s.synCookies: must be off or on-overflow", path)
		}
		resolved.SYNCookies = *input.SYNCookies
	}
	if input.RateLimits == nil {
		return resolved, nil
	}
	ip, err := normalizeRateLimit(input.RateLimits.IP, path+".rateLimits.ip")
	if err != nil {
		return models.NormalizedProtectionConfig{}, err
	}
	global, err := normalizeRateLimit(input.RateLimits.Global, path+".rateLimits.global")
	if err != nil {
		return models.NormalizedProtectionConfig{}, err
	}
	resolved.RateLimits = models.NormalizedRateLimitsConfig{IP: ip, Global: global}
	return resolved, nil
}

// normalizeRateLimit enables a present scope only after checking both required values.
func normalizeRateLimit(input *models.RateLimitConfig, path string) (models.NormalizedRateLimitConfig, error) {
	if input == nil {
		return models.NormalizedRateLimitConfig{}, nil
	}
	if input.PacketsPerSecond == nil {
		return models.NormalizedRateLimitConfig{}, fmt.Errorf("%s.packetsPerSecond: is required when this scope is enabled", path)
	}
	if *input.PacketsPerSecond == 0 {
		return models.NormalizedRateLimitConfig{}, fmt.Errorf("%s.packetsPerSecond: must be in 1..4294967295", path)
	}
	if input.BurstPackets == nil {
		return models.NormalizedRateLimitConfig{}, fmt.Errorf("%s.burstPackets: is required when this scope is enabled", path)
	}
	if *input.BurstPackets == 0 {
		return models.NormalizedRateLimitConfig{}, fmt.Errorf("%s.burstPackets: must be in 1..4294967295", path)
	}
	return models.NormalizedRateLimitConfig{
		Enabled: true, PacketsPerSecond: *input.PacketsPerSecond, BurstPackets: *input.BurstPackets,
	}, nil
}
