package scenario

import (
	"fmt"

	"load-balancer/model"
)

// ProtectionConfig contains optional backend admission settings.
type ProtectionConfig struct {
	RateLimits     *RateLimitsConfig    `json:"rateLimits,omitempty"`
	HandshakeLimit *uint32              `json:"handshakeLimit,omitempty"` // Nil uses 100; zero removes the limit.
	SYNCookies     *model.SYNCookieMode `json:"synCookies,omitempty"`
}

// RateLimitsConfig independently enables per-IP and shared backend packet limits.
type RateLimitsConfig struct {
	IP     *RateLimitConfig `json:"ip,omitempty"`
	Global *RateLimitConfig `json:"global,omitempty"`
}

// RateLimitConfig requires both fields when its scope is present; no limits are inferred.
type RateLimitConfig struct {
	PacketsPerSecond *uint32 `json:"packetsPerSecond,omitempty"`
	BurstPackets     *uint32 `json:"burstPackets,omitempty"`
}

// normalizeProtection copies optional raw scopes into detached comparable values.
func normalizeProtection(input *ProtectionConfig, path string) (NormalizedProtectionConfig, error) {
	resolved := NormalizedProtectionConfig{
		HandshakeLimit: model.DefaultHandshakeLimit,
		SYNCookies:     model.SYNCookiesOff,
	}
	if input == nil {
		return resolved, nil
	}
	if input.HandshakeLimit != nil {
		resolved.HandshakeLimit = *input.HandshakeLimit
	}
	if input.SYNCookies != nil {
		if !input.SYNCookies.Valid() {
			return NormalizedProtectionConfig{}, fmt.Errorf("%s.synCookies: must be off or on-overflow", path)
		}
		resolved.SYNCookies = *input.SYNCookies
	}
	if input.RateLimits == nil {
		return resolved, nil
	}
	ip, err := normalizeRateLimit(input.RateLimits.IP, path+".rateLimits.ip")
	if err != nil {
		return NormalizedProtectionConfig{}, err
	}
	global, err := normalizeRateLimit(input.RateLimits.Global, path+".rateLimits.global")
	if err != nil {
		return NormalizedProtectionConfig{}, err
	}
	resolved.RateLimits = NormalizedRateLimitsConfig{IP: ip, Global: global}
	return resolved, nil
}

// normalizeRateLimit enables a present scope only after checking both required values.
func normalizeRateLimit(input *RateLimitConfig, path string) (NormalizedRateLimitConfig, error) {
	if input == nil {
		return NormalizedRateLimitConfig{}, nil
	}
	if input.PacketsPerSecond == nil {
		return NormalizedRateLimitConfig{}, fmt.Errorf("%s.packetsPerSecond: is required when this scope is enabled", path)
	}
	if *input.PacketsPerSecond == 0 {
		return NormalizedRateLimitConfig{}, fmt.Errorf("%s.packetsPerSecond: must be in 1..4294967295", path)
	}
	if input.BurstPackets == nil {
		return NormalizedRateLimitConfig{}, fmt.Errorf("%s.burstPackets: is required when this scope is enabled", path)
	}
	if *input.BurstPackets == 0 {
		return NormalizedRateLimitConfig{}, fmt.Errorf("%s.burstPackets: must be in 1..4294967295", path)
	}
	return NormalizedRateLimitConfig{
		Enabled: true, PacketsPerSecond: *input.PacketsPerSecond, BurstPackets: *input.BurstPackets,
	}, nil
}
