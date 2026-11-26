package server

import "load-balancer/host"

// CollectResourceReport charges collection and serialization as one ordinary host job.
// The callback runs after that CPU cost and must freeze its measurements before sending.
func (s *Server) CollectResourceReport(valid func() bool, collect func(host.Stats)) bool {
	if collect == nil {
		panic("server: resource collection callback is required")
	}
	if s.Killed || !s.Active {
		return false
	}
	return s.processor.SubmitTask(func() {
		if s.Killed || !s.Active || (valid != nil && !valid()) {
			return
		}
		collect(s.processor.Stats())
	})
}
