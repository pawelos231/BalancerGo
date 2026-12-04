package server

import "load-balancer/internal/host"

// CollectResourceReport charges collection and serialization as one ordinary host job.
// The receiver runs after that CPU cost and reads HostStats before sending measurements.
func (s *Server) CollectResourceReport(
	receiver host.WorkReceiver,
	kind host.WorkKind,
	token host.WorkToken,
) bool {
	if receiver == nil {
		panic("server: resource collection receiver is required")
	}
	if s.Killed || !s.Active {
		return false
	}
	request := s.reportWork.Put(resourceReportWork{receiver: receiver, kind: kind, token: token})
	if !s.processor.SubmitTask(s, resourceReportCPUWork, request) {
		s.reportWork.Take(request)
		return false
	}
	return true
}
