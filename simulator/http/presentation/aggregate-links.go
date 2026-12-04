package presentation

import (
	"load-balancer/internal/experiment/simulation"
	network "load-balancer/internal/network/links"
)

// aggregateLink sums traffic counters across independent links. Their configured
// bitrates are reported as a range, never as one shared physical transmitter.
type aggregateLink struct {
	stats            network.Stats
	count            int
	minimumBandwidth int64
	maximumBandwidth int64
}

func (aggregate *aggregateLink) add(link simulation.LinkObservation) {
	bandwidth := link.Config.BandwidthBitsPerSecond
	if aggregate.count == 0 || bandwidth < aggregate.minimumBandwidth {
		aggregate.minimumBandwidth = bandwidth
	}
	aggregate.maximumBandwidth = max(aggregate.maximumBandwidth, bandwidth)
	aggregate.count++

	stats := link.Stats
	total := &aggregate.stats
	total.OfferedPackets += stats.OfferedPackets
	total.OfferedBytes += stats.OfferedBytes
	total.AcceptedPackets += stats.AcceptedPackets
	total.AcceptedBytes += stats.AcceptedBytes
	total.QueueDroppedPackets += stats.QueueDroppedPackets
	total.QueueDroppedBytes += stats.QueueDroppedBytes
	total.ECNMarkedPackets += stats.ECNMarkedPackets
	total.ECNMarkedBytes += stats.ECNMarkedBytes
	total.CongestionDroppedPackets += stats.CongestionDroppedPackets
	total.CongestionDroppedBytes += stats.CongestionDroppedBytes
	total.TransmittedBytes += stats.TransmittedBytes
	total.LostPackets += stats.LostPackets
	total.LostBytes += stats.LostBytes
	total.DeliveredPackets += stats.DeliveredPackets
	total.DeliveredBytes += stats.DeliveredBytes
	total.QueuedPackets += stats.QueuedPackets
	total.TravellingPackets += stats.TravellingPackets
	total.DuplicatedPackets += stats.DuplicatedPackets
	total.DuplicatedBytes += stats.DuplicatedBytes
	total.Transmitting = total.Transmitting || stats.Transmitting
	total.BadLossPeriod = total.BadLossPeriod || stats.BadLossPeriod
}

// These values describe the selected direction of a group arrow. In particular,
// queued packets are a sum across member FIFOs, not occupancy of one shared FIFO.
func (aggregate aggregateLink) metrics() []nodeMetric {
	return []nodeMetric{
		{"linkCount", "Independent physical links", "links", integerMetric(aggregate.count), false},
		{"offeredPackets", "Packets offered across member links", "packets", integerMetric(aggregate.stats.OfferedPackets), false},
		{"transmittedBytes", "Wire bytes transmitted across member links", "bytes", integerMetric(aggregate.stats.TransmittedBytes), false},
		{"deliveredPackets", "Packets delivered across member links", "packets", integerMetric(aggregate.stats.DeliveredPackets), false},
		{"deliveredBytes", "Wire bytes delivered across member links", "bytes", integerMetric(aggregate.stats.DeliveredBytes), false},
		{"queuedPackets", "Packets waiting across member FIFOs", "packets", integerMetric(aggregate.stats.QueuedPackets), false},
		{"queueDroppedPackets", "Packets dropped by member queues", "packets", integerMetric(aggregate.stats.QueueDroppedPackets), false},
		{"lostPackets", "Randomly lost packets across member links", "packets", integerMetric(aggregate.stats.LostPackets), false},
		{"ecnMarkedPackets", "CE-marked packets across member links", "packets", integerMetric(aggregate.stats.ECNMarkedPackets), false},
	}
}
