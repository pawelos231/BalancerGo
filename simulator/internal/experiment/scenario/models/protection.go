package models

import (
	"load-balancer/internal/network/protocols/tcp"
)

// ProtectionConfig contains optional backend admission settings.
type ProtectionConfig struct {
	RateLimits     *RateLimitsConfig  `json:"rateLimits,omitempty"`
	HandshakeLimit *uint32            `json:"handshakeLimit,omitempty"` // Nil uses 100; zero removes the limit.
	SYNCookies     *tcp.SYNCookieMode `json:"synCookies,omitempty"`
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
