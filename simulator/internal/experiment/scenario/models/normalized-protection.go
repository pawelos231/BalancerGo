package models

import (
	"encoding/json"

	"load-balancer/internal/network/protocols/tcp"
)

// NormalizedProtectionConfig owns the concrete backend limits without optional pointers.
type NormalizedProtectionConfig struct {
	RateLimits     NormalizedRateLimitsConfig `json:"rateLimits"`
	HandshakeLimit uint32                     `json:"handshakeLimit"`
	SYNCookies     tcp.SYNCookieMode          `json:"synCookies"`
}

// NormalizedRateLimitsConfig keeps independently enabled scopes comparable by value.
type NormalizedRateLimitsConfig struct {
	IP     NormalizedRateLimitConfig `json:"ip"`
	Global NormalizedRateLimitConfig `json:"global"`
}

// NormalizedRateLimitConfig separates a disabled scope from its checked positive limits.
type NormalizedRateLimitConfig struct {
	Enabled          bool   `json:"-"`
	PacketsPerSecond uint32 `json:"packetsPerSecond"`
	BurstPackets     uint32 `json:"burstPackets"`
}

// MarshalJSON exposes disabled scopes as null and enabled scopes as their two native fields.
func (config NormalizedRateLimitConfig) MarshalJSON() ([]byte, error) {
	if !config.Enabled {
		return []byte("null"), nil
	}
	return json.Marshal(struct {
		PacketsPerSecond uint32 `json:"packetsPerSecond"`
		BurstPackets     uint32 `json:"burstPackets"`
	}{PacketsPerSecond: config.PacketsPerSecond, BurstPackets: config.BurstPackets})
}
