package simulation

import (
	"load-balancer/internal/control-plane/measurements"
	network "load-balancer/internal/network/links"
)

// connectProbes shares the backend's existing physical paths with TCP traffic.
// Expiry affects the LB result, while every surviving copy still pays network and CPU costs.
func (s *World) connectProbes(backend *runtimeBackend) {
	srv := backend.server
	srv.SetProbeSender(func(probe measurements.Probe) {
		if !backend.present {
			return
		}
		delivery := network.ArrivalDelivery{
			Receiver: &probeDelivery{world: s, backend: backend, server: srv, probe: probe},
			Kind:     probeReplyReturnArrival,
		}
		backend.returnLink.TransmitArrival(measurements.ProbeWireSizeBytes, network.NotCapable, delivery)
	})
	if err := s.lb.SetBackendProbeSender(srv, func(probe measurements.Probe) {
		if !backend.present {
			return
		}
		delivery := network.ArrivalDelivery{
			Receiver: &probeDelivery{world: s, backend: backend, server: srv, probe: probe},
			Kind:     probeRequestArrival,
		}
		backend.output.TransmitArrival(measurements.ProbeWireSizeBytes, network.NotCapable, delivery)
	}); err != nil {
		panic(err) // The backend was registered immediately before its typed transport.
	}
}
