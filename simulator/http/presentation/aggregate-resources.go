package presentation

import (
	"load-balancer/http/contract"
	"load-balancer/internal/experiment/simulation"
	"load-balancer/internal/host"
	"load-balancer/nodes/server"
)

// Results needs these host-level measurements in every sample. CPU settings
// and per-packet diagnostics still belong to the selected resource's inspection.
func aggregateHostMetrics(state host.Stats) []nodeMetric {
	// A bypassed CPU with no recorded work has no utilization measurement.
	// Keep earlier CPU history when a timeline later disables processing cost.
	if !state.Enabled && state.BusyTime == 0 && state.BusyCores == 0 &&
		state.QueuedPackets == 0 && state.QueueDroppedPackets == 0 {
		return nil
	}

	return []nodeMetric{
		{"hostUtilization", "CPU utilization (virtual run mean)", "ratio", decimalMetric(state.Utilization()), false},
		{"hostBusyTimeSeconds", "Cumulative occupied core time", "s", decimalMetric(state.BusyTime.Seconds()), false},
		{"hostAvailableCoreTimeSeconds", "Cumulative available core time", "s", decimalMetric(state.AvailableCoreTime.Seconds()), false},
		{"hostQueuedPackets", "Packets waiting for CPU", "packets", integerMetric(state.QueuedPackets), false},
		{"hostQueueDroppedPackets", "CPU queue drops", "packets", integerMetric(state.QueueDroppedPackets), false},
	}
}

// A backend contributes one fixed-size summary. The client list is deliberately
// empty; selecting this backend loads only the requested client page.
func appendAggregateServer(frame *contract.SimulationSnapshot, document *contract.TopologyDocument, state server.State) {
	document.Servers = append(document.Servers, contract.ServerDefinition{
		ID: state.ID, Name: state.Name, Address: state.Address, Port: state.Port,
	})
	frame.Servers = append(frame.Servers, contract.TelemetryServer{
		MaxHalfOpen:             state.MaxHalfOpen,
		PeakHalfOpenConnections: state.PeakHalfOpenConnections,
		Admission:               admissionStats(state.Admission),
		ID:                      state.ID, Active: state.Active,
		ActiveConnections: state.ActiveConnections, HalfOpenConnections: state.HalfOpenConnections,
		LatencyP95Milli: state.LatencyP95Milli, NumberOfHandledPackets: state.NumberOfHandledPackets,
		ReceivedPayloadBytes: state.ReceivedPayloadBytes, CpuUsage: float32(state.CpuUsage),
		Clients: []contract.TelemetryClient{},
	})
}

// The two input FIFO totals remain small regardless of the physical client
// count and preserve the queue/drop history shown by Results charts.
func appendAggregateIngress(frame *contract.SimulationSnapshot, document *contract.TopologyDocument, ingress simulation.IngressObservation) {
	frame.Topology.Ingress = &contract.TelemetryIngress{Stats: topologyStats(ingress.Stats)}
	document.Ingress = &contract.TopologyIngressDefinition{Config: topologyConfig(ingress.Config)}
	for _, input := range ingress.Inputs {
		frame.Topology.Ingress.Queues = append(frame.Topology.Ingress.Queues, contract.TelemetryInputQueue{
			ID: input.ID, Stats: topologyStats(input.Stats),
		})
		document.Ingress.Queues = append(document.Ingress.Queues, contract.TopologyInputQueueDefinition{
			ID: input.ID, Side: input.Side, Label: ingressLabel(input.Side), Capacity: input.Capacity,
		})
	}
}
