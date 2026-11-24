package server

import "load-balancer/model"

// SetProbeSender connects the reply path independently from TCP traffic.
func (s *Server) SetProbeSender(sender func(model.Probe)) { s.probeSender = sender }

// HandleProbe shares the backend CPU with TCP without creating transport state.
func (s *Server) HandleProbe(probe model.Probe) {
	s.HandleProbeIf(probe, nil)
}

// HandleProbeIf rechecks the backend lifetime after waiting for CPU service.
// Drain, observed health and probe expiry do not prevent a reachable host replying.
func (s *Server) HandleProbeIf(probe model.Probe, valid func() bool) {
	if s.Killed || !s.Active {
		return
	}
	s.processor.Submit(func() {
		if s.Killed || !s.Active || (valid != nil && !valid()) {
			return
		}
		if s.probeSender != nil {
			s.probeSender(probe)
		}
	})
}
