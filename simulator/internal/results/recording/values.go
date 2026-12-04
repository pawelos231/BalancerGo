package recording

import (
	"math"
	"strconv"

	"load-balancer/internal/host"
	"load-balancer/internal/experiment/simulation"
	network "load-balancer/internal/network/links"
)

func uintText(value uint64) string { return strconv.FormatUint(value, 10) }

// Network counters describe the endpoint's attached paths. These scopes may
// overlap: do not add endpoint loss counters to get a global physical loss total.
func networkValues(to, from network.Stats) map[string]string {
	values := map[string]string{
		"txBytes":               uintText(to.TransmittedBytes),
		"rxBytes":               uintText(from.DeliveredBytes),
		"offeredPacketsNetwork": uintText(to.OfferedPackets + from.OfferedPackets),
		"droppedPacketsNetwork": uintText(to.QueueDroppedPackets + to.LostPackets + from.QueueDroppedPackets + from.LostPackets),
		"queuePackets":          strconv.Itoa(to.QueuedPackets + from.QueuedPackets),
	}
	if !to.QueueWaitOverflow && !from.QueueWaitOverflow && math.MaxUint64-to.QueueWaitNanoseconds >= from.QueueWaitNanoseconds {
		values["networkQueueWaitNanoseconds"] = uintText(to.QueueWaitNanoseconds + from.QueueWaitNanoseconds)
	}
	return values
}

func addHostValues(values map[string]string, state host.Stats) {
	values["offeredPacketsCPU"] = uintText(state.PacketJobsOffered)
	values["droppedPacketsCPU"] = uintText(state.PacketJobsDropped)
	values["cpuUtilization"] = strconv.FormatInt(int64(math.Round(state.Utilization()*100)), 10)
	if !state.PacketQueueWaitOverflow {
		values["cpuQueueWaitNanoseconds"] = uintText(state.PacketQueueWaitNanoseconds)
	}
}

func clientValues(client simulation.ClientObservation) map[string]string {
	values := networkValues(client.ToLoadBalancer, client.FromLoadBalancer)
	values["confirmedPayloadBytes"] = uintText(client.State.AcknowledgedPayloadBytes)
	values["cwndBytes"] = uintText(client.State.Congestion.CongestionWindowBytes)
	values["cwndBlockedNanoseconds"] = strconv.FormatInt(client.State.SenderWaits.CwndBlockedNanoseconds, 10)
	values["rwndBlockedNanoseconds"] = strconv.FormatInt(client.State.SenderWaits.RwndBlockedNanoseconds, 10)
	values["workloadGapWaitNanoseconds"] = strconv.FormatInt(client.State.SenderWaits.WorkloadGapWaitNanoseconds, 10)
	values["dataACKPendingNanoseconds"] = strconv.FormatInt(client.State.SenderWaits.DataACKPendingNanoseconds, 10)
	return values
}

func backendValues(backend simulation.BackendObservation) map[string]string {
	values := networkValues(backend.ToLoadBalancer, backend.FromLoadBalancer)
	addHostValues(values, backend.State.Host)
	values["dataACKPacketsSent"] = uintText(backend.State.ACK.SentACKCount)
	values["receivedDataPackets"] = uintText(backend.State.ReceivedDataPackets)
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
		if output.QueueWaitOverflow || link.Stats.QueueWaitOverflow || math.MaxUint64-output.QueueWaitNanoseconds < link.Stats.QueueWaitNanoseconds {
			output.QueueWaitOverflow = true
		} else {
			output.QueueWaitNanoseconds += link.Stats.QueueWaitNanoseconds
		}
	})
	values := networkValues(output, ingress)
	addHostValues(values, info.LoadBalancerHost)
	values["activeClients"] = strconv.Itoa(info.ActiveSources)
	values["egressBandwidthBlockedNanoseconds"] = strconv.FormatInt(int64(info.Forwarding.BudgetWait), 10)
	return values
}
