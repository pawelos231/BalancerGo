package recording

import (
	"math"
	"strconv"

	"load-balancer/host"
	"load-balancer/internal/simulation"
	"load-balancer/network"
)

func uintText(value uint64) string { return strconv.FormatUint(value, 10) }

// Network counters describe the endpoint's attached paths. These scopes may
// overlap: do not add endpoint loss counters to get a global physical loss total.
func networkValues(to, from network.Stats) map[string]string {
	return map[string]string{
		"txBytes":               uintText(to.TransmittedBytes),
		"rxBytes":               uintText(from.DeliveredBytes),
		"offeredPacketsNetwork": uintText(to.OfferedPackets + from.OfferedPackets),
		"droppedPacketsNetwork": uintText(to.QueueDroppedPackets + to.LostPackets + from.QueueDroppedPackets + from.LostPackets),
		"queuePackets":          strconv.Itoa(to.QueuedPackets + from.QueuedPackets),
	}
}

func addHostValues(values map[string]string, state host.Stats) {
	values["offeredPacketsCPU"] = uintText(state.OfferedPackets)
	values["droppedPacketsCPU"] = uintText(state.QueueDroppedPackets)
	values["cpuUtilization"] = strconv.FormatInt(int64(math.Round(state.Utilization()*100)), 10)
}

func clientValues(client simulation.ClientObservation) map[string]string {
	values := networkValues(client.ToLoadBalancer, client.FromLoadBalancer)
	values["confirmedPayloadBytes"] = uintText(client.State.AcknowledgedPayloadBytes)
	values["cwndBytes"] = uintText(client.State.Congestion.CongestionWindowBytes)
	return values
}

func backendValues(backend simulation.BackendObservation) map[string]string {
	values := networkValues(backend.ToLoadBalancer, backend.FromLoadBalancer)
	addHostValues(values, backend.State.Host)
	values["dataACKPacketsSent"] = uintText(backend.State.ACK.SentACKCount)
	values["baseWeight"] = strconv.FormatFloat(backend.BaseWeight, 'g', -1, 64)
	values["proposedWeight"] = strconv.FormatFloat(backend.ProposedWeight, 'g', -1, 64)
	values["appliedWeight"] = strconv.FormatFloat(backend.AppliedWeight, 'g', -1, 64)
	return values
}

func (s *Sampler) loadBalancerValues() map[string]string {
	info := s.world.Info()
	ingress := s.world.Ingress().Stats
	var output network.Stats
	s.world.VisitLinks(func(link simulation.LinkObservation) {
		if link.Source != simulation.LoadBalancerNodeID {
			return
		}
		output.TransmittedBytes += link.Stats.TransmittedBytes
		output.OfferedPackets += link.Stats.OfferedPackets
		output.QueueDroppedPackets += link.Stats.QueueDroppedPackets
		output.LostPackets += link.Stats.LostPackets
		output.QueuedPackets += link.Stats.QueuedPackets
	})
	values := networkValues(output, ingress)
	addHostValues(values, info.LoadBalancerHost)
	values["activeClients"] = strconv.Itoa(info.ActiveSources)
	return values
}
