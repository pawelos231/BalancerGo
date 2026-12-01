package simulation

import (
	"load-balancer/model"
	"load-balancer/network"
)

// connectProbes shares the backend's existing physical paths with TCP traffic.
// Expiry affects the LB result, while every surviving copy still pays network and CPU costs.
func (s *World) connectProbes(backend *runtimeBackend) {
	srv := backend.server
	srv.SetProbeSender(func(probe model.Probe) {
		if !backend.present {
			return
		}
		delivery := network.ArrivalDelivery{
			Receiver: &probeDelivery{world: s, backend: backend, server: srv, probe: probe},
			Kind:     probeReplyReturnArrival,
		}
		backend.returnLink.TransmitArrival(model.ProbeWireSizeBytes, network.NotCapable, delivery)
	})
	if err := s.lb.SetBackendProbeSender(srv, func(probe model.Probe) {
		if !backend.present {
			return
		}
		delivery := network.ArrivalDelivery{
			Receiver: &probeDelivery{world: s, backend: backend, server: srv, probe: probe},
			Kind:     probeRequestArrival,
		}
		backend.output.TransmitArrival(model.ProbeWireSizeBytes, network.NotCapable, delivery)
	}); err != nil {
		panic(err) // The backend was registered immediately before its typed transport.
	}
}
