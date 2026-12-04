package simulation

import (
	measurements "load-balancer/internal/control-plane/measurements"
	network "load-balancer/internal/network/links"
	"load-balancer/nodes/server"
)

const (
	probeRequestArrival network.ArrivalEventKind = iota + 1
	probeReplyReturnArrival
	probeReplyIngressArrival
	resourceReportReturnArrival
	resourceReportIngressArrival
)

// Every physical copy retains the same immutable message and backend lifetime.
// Moving to another hop never consumes or replaces that shared delivery state.
type probeDelivery struct {
	world   *World
	backend *runtimeBackend
	server  *server.Server
	probe   measurements.Probe
}

// HandleArrival sends the probe to its next hop or hands it to the original endpoint.
func (delivery *probeDelivery) HandleArrival(kind network.ArrivalEventKind, _ bool) {
	s, backend := delivery.world, delivery.backend
	switch kind {
	case probeRequestArrival:
		if backend.present {
			delivery.server.HandleProbeIf(delivery.probe, func() bool { return backend.present })
		}
	case probeReplyReturnArrival:
		if backend.present {
			arrival := network.ArrivalDelivery{
				Receiver: delivery, Kind: probeReplyIngressArrival,
			}
			s.backendIngress.TransmitArrival(measurements.ProbeWireSizeBytes, network.NotCapable, arrival)
		}
	case probeReplyIngressArrival:
		if backend.present {
			s.lb.HandleProbeReply(delivery.server, delivery.probe)
		}
	default:
		panic("simulation: unknown probe arrival kind")
	}
}

type resourceReportDelivery struct {
	report  measurements.Report
	world   *World
	backend *runtimeBackend
}

// HandleArrival forwards the frozen report through ingress, then gives it to the LB.
func (delivery *resourceReportDelivery) HandleArrival(kind network.ArrivalEventKind, _ bool) {
	s, backend := delivery.world, delivery.backend
	switch kind {
	case resourceReportReturnArrival:
		if backend.present {
			arrival := network.ArrivalDelivery{
				Receiver: delivery, Kind: resourceReportIngressArrival,
			}
			s.backendIngress.TransmitArrival(measurements.ReportWireSizeBytes, network.NotCapable, arrival)
		}
	case resourceReportIngressArrival:
		if backend.present {
			s.lb.HandleResourceReport(backend.server, delivery.report)
		}
	default:
		panic("simulation: unknown resource report arrival kind")
	}
}
