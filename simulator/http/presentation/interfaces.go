package presentation

import (
	"load-balancer/http/contract"
	"load-balancer/internal/experiment/simulation"
	network "load-balancer/internal/network/links"
)

func interfaceProfile(world *simulation.World) string {
	if world.InterfaceProfile() == "separate" {
		return "separate"
	}
	return ""
}

func mapInterfaces[T any](observation *simulation.InterfacesObservation,
	resource func(string, simulation.InterfaceResourceObservation) T,
) *contract.Interfaces[T] {
	if observation == nil {
		return nil
	}
	return &contract.Interfaces[T]{
		Client: contract.InterfaceDirections[T]{
			RX: resource("Client interface RX", observation.Client.RX),
			TX: resource("Client interface TX", observation.Client.TX),
		},
		Backend: contract.InterfaceDirections[T]{
			RX: resource("Backend interface RX", observation.Backend.RX),
			TX: resource("Backend interface TX", observation.Backend.TX),
		},
	}
}

func interfaceDefinitions(world *simulation.World) *contract.Interfaces[contract.InterfaceDefinition] {
	return mapInterfaces(world.Interfaces(), func(_ string, value simulation.InterfaceResourceObservation) contract.InterfaceDefinition {
		return contract.InterfaceDefinition{Config: topologyConfig(value.Config)}
	})
}

func interfaceTelemetry(world *simulation.World) *contract.Interfaces[contract.InterfaceTelemetry] {
	return mapInterfaces(world.Interfaces(), func(_ string, value simulation.InterfaceResourceObservation) contract.InterfaceTelemetry {
		return contract.InterfaceTelemetry{Stats: interfaceStats(value.Stats)}
	})
}

func topologyInterfaces(world *simulation.World) *contract.Interfaces[contract.TopologyInterfaceResource] {
	return mapInterfaces(world.Interfaces(), func(_ string, value simulation.InterfaceResourceObservation) contract.TopologyInterfaceResource {
		return contract.TopologyInterfaceResource{Config: topologyConfig(value.Config), Stats: interfaceStats(value.Stats)}
	})
}

func reportInterfaces(world *simulation.World) *contract.Interfaces[contract.LinkResult] {
	return mapInterfaces(world.Interfaces(), func(name string, value simulation.InterfaceResourceObservation) contract.LinkResult {
		return contract.LinkResult{
			Name: name, Config: reportConfig(value.Config), LinkStats: reportStats(value.Stats),
			QueueWaitNanoseconds: value.Stats.QueueWaitNanoseconds, QueueWaitOverflow: value.Stats.QueueWaitOverflow,
		}
	})
}

func interfaceStats(value network.Stats) contract.TopologyLinkStats {
	stats := topologyStats(value)
	stats.QueueWaitNanoseconds = value.QueueWaitNanoseconds
	stats.QueueWaitOverflow = value.QueueWaitOverflow
	stats.TransmittedBytes = value.TransmittedBytes
	return stats
}

// The separate profile has no shared physical ingress bandwidth. Keep that
// legacy metric only in the profile where its single-resource meaning applies.
func interfaceMetrics(world *simulation.World, metrics []nodeMetric) []nodeMetric {
	if world.InterfaceProfile() != "separate" {
		return metrics
	}
	retained := metrics[:0]
	for _, metric := range metrics {
		if metric.key != "ingressBitsPerSecond" && metric.key != "ingressDeliveredPackets" && metric.key != "ingressDeliveredBytes" {
			retained = append(retained, metric)
		}
	}
	return retained
}
