package server

import (
	"time"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
)

// MaxRateLimitIPs bounds source-IP token state independently of the offered packet count.
const MaxRateLimitIPs = 65536

const rateLimitPruneEvent engine.EventKind = 1

type tokenBucket struct {
	tokens    float64
	updatedAt time.Duration
}

func fullBucket(config RateLimitConfig, now time.Duration) tokenBucket {
	return tokenBucket{tokens: float64(config.BurstPackets), updatedAt: now}
}

func (bucket tokenBucket) available(config RateLimitConfig, now time.Duration) float64 {
	refill := float64(now-bucket.updatedAt) / float64(time.Second) * float64(config.PacketsPerSecond)
	return min(float64(config.BurstPackets), bucket.tokens+refill)
}

type ipRateBucket struct {
	bucket   tokenBucket
	lastSeen time.Duration // Includes rejected IP checks; refill time stays in bucket.
}

type admissionControl struct {
	stats  AdmissionStats
	global tokenBucket
	config RateLimitsConfig
	ips    map[packetmodel.IPv4]ipRateBucket
	prune  engine.EventID
}

// SetRateLimits resets only changed scopes; unrelated settings preserve tokens and counters.
func (s *Server) SetRateLimits(config RateLimitsConfig) {
	if !config.IP.Valid() || !config.Global.Valid() {
		panic("server: rate limits need a positive packet rate and burst together")
	}
	if s.Killed {
		return
	}
	state := &s.admission
	if state.config.Global != config.Global {
		state.global = fullBucket(config.Global, s.engine.Now())
	}
	if state.config.IP != config.IP {
		s.engine.Cancel(state.prune)
		state.prune = 0
		state.ips = nil
	}
	state.config = config
}

// AdmissionStats returns a detached counter value, without token state or live map references.
func (s *Server) AdmissionStats() AdmissionStats {
	stats := s.admission.stats
	cookies := s.transport.GetSYNCookieStats()
	stats.SYNCookieChallengesSent = cookies.ChallengesSent
	stats.SYNCookieAcceptedConnections = cookies.AcceptedConnections
	stats.SYNCookieValidationDroppedPackets = cookies.ValidationDroppedPackets
	stats.DroppedPackets += cookies.ValidationDroppedPackets
	stats.TrackedIPCount = len(s.admission.ips)
	return stats
}

// admitTCP checks both scopes before charging either bucket or allocating source-IP state.
func (s *Server) admitTCP(ip packetmodel.IPv4) bool {
	state := &s.admission
	now := s.engine.Now()
	global := state.config.Global
	globalTokens := state.global.available(global, now)
	if global.Enabled() && globalTokens < 1 {
		state.stats.DroppedPackets++
		state.stats.GlobalRateLimitDroppedPackets++
		return false
	}
	ipConfig := state.config.IP
	var source ipRateBucket
	if ipConfig.Enabled() {
		var exists bool
		source, exists = state.ips[ip]
		if !exists {
			if len(state.ips) >= MaxRateLimitIPs {
				state.stats.DroppedPackets++
				state.stats.IPStateLimitDroppedPackets++
				return false
			}
			source.bucket = fullBucket(ipConfig, now)
		}
		source.lastSeen = now
		tokens := source.bucket.available(ipConfig, now)
		if tokens < 1 {
			state.ips[ip] = source
			state.stats.DroppedPackets++
			state.stats.IPRateLimitDroppedPackets++
			return false
		}
		source.bucket = tokenBucket{tokens: tokens - 1, updatedAt: now}
	}
	if global.Enabled() {
		state.global = tokenBucket{tokens: globalTokens - 1, updatedAt: now}
	}
	if ipConfig.Enabled() {
		if state.ips == nil {
			state.ips = make(map[packetmodel.IPv4]ipRateBucket)
		}
		state.ips[ip] = source
		s.planRateLimitPrune()
	}
	return true
}

// Only fully refilled, idle entries can be forgotten without granting extra permits.
func (s *Server) planRateLimitPrune() {
	state := &s.admission
	if state.prune != 0 || len(state.ips) == 0 {
		return
	}
	state.prune = s.engine.ScheduleAfter(time.Second, s, rateLimitPruneEvent)
}

func (s *Server) HandleEvent(id engine.EventID, kind engine.EventKind) {
	state := &s.admission
	if id == 0 || kind != rateLimitPruneEvent || state.prune != id {
		return
	}
	state.prune = 0
	now := s.engine.Now()
	for ip, source := range state.ips {
		if now-source.lastSeen >= time.Second &&
			source.bucket.available(state.config.IP, now) == float64(state.config.IP.BurstPackets) {
			delete(state.ips, ip)
		}
	}
	s.planRateLimitPrune()
}

func (s *Server) DiscardEvent(id engine.EventID, kind engine.EventKind) {
	if id != 0 && kind == rateLimitPruneEvent && s.admission.prune == id {
		s.admission.prune = 0
	}
}

func (s *Server) stopRateLimits() {
	s.engine.Cancel(s.admission.prune)
	s.admission.prune = 0
	s.admission.ips = nil
}
