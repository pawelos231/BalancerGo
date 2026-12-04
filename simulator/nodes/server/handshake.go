package server

import (
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
)

// SetHandshakeLimit changes future reservations; zero permits unlimited pending handshakes.
func (s *Server) SetHandshakeLimit(limit uint32) {
	if !s.Killed {
		s.MaxHalfOpen = limit
	}
}

func (s *Server) handshakeLimitFull() bool {
	return s.MaxHalfOpen > 0 && s.HalfOpenConnections >= s.MaxHalfOpen
}

// Overflow challenges are allowed only when the backlog is the sole admission constraint.
func (s *Server) canOpenOverflowHandshake() bool {
	return !s.Killed && s.Active && s.handshakeLimitFull() &&
		(s.MaxConnections == 0 || s.ActiveConnections < s.MaxConnections)
}

// SetSYNCookieKey installs the deterministic backend-lifetime key before any traffic.
func (s *Server) SetSYNCookieKey(key [32]byte) { s.transport.SetSYNCookieKey(key) }

// SetSYNCookies changes stateless overflow admission without resetting rate buckets.
func (s *Server) SetSYNCookies(mode tcp.SYNCookieMode) { s.transport.SetSYNCookies(mode) }

// The balancer owns drain and observed-health policy for new-flow selection.
func (s *Server) canOpenHandshake() bool {
	return !s.Killed && s.Active && !s.handshakeLimitFull() &&
		(s.MaxConnections == 0 || s.ActiveConnections < s.MaxConnections)
}

// Only a valid new SYN refused solely by the backlog contributes this drop cause.
func (s *Server) recordRejectedSYN(packetmodel.Packet) {
	if s.Killed || !s.Active || !s.handshakeLimitFull() ||
		(s.MaxConnections != 0 && s.ActiveConnections >= s.MaxConnections) {
		return
	}
	s.admission.stats.DroppedPackets++
	s.admission.stats.HandshakeLimitDroppedPackets++
}
