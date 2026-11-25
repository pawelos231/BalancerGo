package server

import "load-balancer/model"

// SetHandshakeLimit changes future reservations; zero permits unlimited pending handshakes.
func (s *Server) SetHandshakeLimit(limit uint32) {
	if !s.Killed {
		s.MaxHalfOpen = limit
	}
}

func (s *Server) handshakeLimitFull() bool {
	return s.MaxHalfOpen > 0 && s.HalfOpenConnections >= s.MaxHalfOpen
}

// The balancer owns drain and observed-health policy for new-flow selection.
func (s *Server) canOpenHandshake() bool {
	return !s.Killed && s.Active && !s.handshakeLimitFull() &&
		(s.MaxConnections == 0 || s.ActiveConnections < s.MaxConnections)
}

// Only a valid new SYN refused solely by the backlog contributes this drop cause.
func (s *Server) recordRejectedSYN(model.Packet) {
	if s.Killed || !s.Active || !s.handshakeLimitFull() ||
		(s.MaxConnections != 0 && s.ActiveConnections >= s.MaxConnections) {
		return
	}
	s.admission.stats.DroppedPackets++
	s.admission.stats.HandshakeLimitDroppedPackets++
}
