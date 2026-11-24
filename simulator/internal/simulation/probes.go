package simulation

import "load-balancer/model"

// connectProbes shares the backend's existing physical paths with TCP traffic.
// Expiry affects the LB result, while every surviving copy still pays network and CPU costs.
func (s *World) connectProbes(backend *runtimeBackend) {
	srv := backend.server
	srv.SetProbeSender(func(probe model.Probe) {
		if !backend.present {
			return
		}
		backend.returnLink.Transmit(model.ProbeWireSizeBytes, func() {
			if !backend.present {
				return
			}
			s.backendIngress.Transmit(model.ProbeWireSizeBytes, func() {
				if backend.present {
					s.lb.HandleProbeReply(srv, probe)
				}
			})
		})
	})
	if err := s.lb.SetBackendProbeSender(srv, func(probe model.Probe) {
		if !backend.present {
			return
		}
		backend.output.Transmit(model.ProbeWireSizeBytes, func() {
			if backend.present {
				srv.HandleProbeIf(probe, func() bool { return backend.present })
			}
		})
	}); err != nil {
		panic(err) // The backend was registered immediately before its typed transport.
	}
}
