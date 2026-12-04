package measurements

import (
	"time"

	"load-balancer/internal/host"
	network "load-balancer/internal/network/links"
)

// Counters are local cumulative measurements; managed RX supplies delivered bytes only.
type Counters struct {
	Host                host.Stats
	Receive             network.Stats
	Return              network.Stats
	ReturnQueueCapacity int
}

// Collector retains one baseline, independently from report transmission or delivery.
type Collector struct {
	previous Counters
	at       time.Duration
}

// NewCollector starts a window when collection is enabled for this resource lifetime.
func NewCollector(at time.Duration, counters Counters) Collector {
	return Collector{at: at, previous: counters}
}

// Sample advances the baseline at actual collection time, even when no report can be delivered.
// A reset starts a new window instead of interpreting unsigned subtraction as traffic.
func (collector *Collector) Sample(at time.Duration, sequence uint64, current Counters) (Report, bool) {
	if at <= collector.at {
		return Report{}, false
	}
	previous, start := collector.previous, collector.at
	collector.previous, collector.at = current, at
	if countersWentBackwards(current, previous) {
		return Report{}, false
	}
	window := float64(at - start)
	busy := current.Host.BusyTime - previous.Host.BusyTime
	available := current.Host.AvailableCoreTime - previous.Host.AvailableCoreTime
	queueArea := current.Host.QueuePacketTime - previous.Host.QueuePacketTime
	capacityArea := current.Host.QueueCapacityTime - previous.Host.QueueCapacityTime
	report := Report{
		Sequence:    sequence,
		WindowStart: start,
		MeasuredAt:  at,

		// CPU uses elapsed work and queue integrals, including unfinished waits.
		CPUEnabled:             current.Host.Enabled,
		HasCPUUtilization:      available > 0,
		MeanQueuedPackets:      queueArea / window,
		MeanQueueCapacity:      capacityArea / window,
		HasQueueOccupancy:      capacityArea > 0,
		QueueFullTime:          current.Host.FullQueueTime - previous.Host.FullQueueTime,
		CPUQueuedPackets:       current.Host.QueuedPackets,
		CPUQueueCapacity:       current.Host.QueueCapacity,
		OfferedPackets:         current.Host.OfferedPackets - previous.Host.OfferedPackets,
		ProcessedPackets:       current.Host.ProcessedPackets - previous.Host.ProcessedPackets,
		CPUQueueDroppedPackets: current.Host.QueueDroppedPackets - previous.Host.QueueDroppedPackets,
		CPUDiscardedPackets:    current.Host.DiscardedPackets - previous.Host.DiscardedPackets,

		// Wire counters are deltas; return-queue depth is the current point value.
		ReceiveBytes:              current.Receive.DeliveredBytes - previous.Receive.DeliveredBytes,
		TransmitBytes:             current.Return.TransmittedBytes - previous.Return.TransmittedBytes,
		ReturnQueuedPackets:       current.Return.QueuedPackets,
		ReturnQueueCapacity:       current.ReturnQueueCapacity,
		ReturnOfferedPackets:      current.Return.OfferedPackets - previous.Return.OfferedPackets,
		ReturnQueueDroppedPackets: current.Return.QueueDroppedPackets - previous.Return.QueueDroppedPackets,
		ReturnLostPackets:         current.Return.LostPackets - previous.Return.LostPackets,
	}
	if available > 0 {
		report.CPUUtilization = min(1, float64(busy)/float64(available))
	}
	if capacityArea > 0 {
		report.QueueOccupancy = queueArea / capacityArea
	}
	return report, true
}

// A resource reset needs a new baseline before any window delta is meaningful.
func countersWentBackwards(current, previous Counters) bool {
	timeReset := current.Host.BusyTime < previous.Host.BusyTime ||
		current.Host.AvailableCoreTime < previous.Host.AvailableCoreTime ||
		current.Host.QueuePacketTime < previous.Host.QueuePacketTime ||
		current.Host.QueueCapacityTime < previous.Host.QueueCapacityTime ||
		current.Host.FullQueueTime < previous.Host.FullQueueTime
	packetReset := current.Host.OfferedPackets < previous.Host.OfferedPackets ||
		current.Host.ProcessedPackets < previous.Host.ProcessedPackets ||
		current.Host.QueueDroppedPackets < previous.Host.QueueDroppedPackets ||
		current.Host.DiscardedPackets < previous.Host.DiscardedPackets
	networkReset := current.Receive.DeliveredBytes < previous.Receive.DeliveredBytes ||
		current.Return.OfferedPackets < previous.Return.OfferedPackets ||
		current.Return.TransmittedBytes < previous.Return.TransmittedBytes ||
		current.Return.QueueDroppedPackets < previous.Return.QueueDroppedPackets ||
		current.Return.LostPackets < previous.Return.LostPackets
	return timeReset || packetReset || networkReset
}
