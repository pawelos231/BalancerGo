package server

// RateLimitConfig admits packets with a token bucket; its zero value disables a scope.
type RateLimitConfig struct {
	PacketsPerSecond uint32
	BurstPackets     uint32
}

func (config RateLimitConfig) Enabled() bool { return config.PacketsPerSecond != 0 }

// Valid accepts an entirely disabled scope or a positive rate and burst together.
func (config RateLimitConfig) Valid() bool {
	return (config.PacketsPerSecond == 0) == (config.BurstPackets == 0)
}

// RateLimitsConfig applies independent per-source-IP and backend-wide TCP limits.
type RateLimitsConfig struct {
	IP     RateLimitConfig
	Global RateLimitConfig
}

// AdmissionStats reports admission events and exclusive packet-drop causes.
type AdmissionStats struct {
	SYNCookieChallengesSent           uint64
	SYNCookieAcceptedConnections      uint64
	SYNCookieValidationDroppedPackets uint64
	HandshakeLimitDroppedPackets      uint64
	DroppedPackets                    uint64
	GlobalRateLimitDroppedPackets     uint64
	IPRateLimitDroppedPackets         uint64
	IPStateLimitDroppedPackets        uint64
	TrackedIPCount                    int
}
