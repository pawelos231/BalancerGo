package measurements_test

import (
	"testing"
	"time"

	"load-balancer/internal/host"
	measurements "load-balancer/internal/control-plane/measurements"
	network "load-balancer/internal/network/links"
)

// Window deltas preserve changing capacity and queues retained above a shrunken limit.
func TestCollectorUsesWindowIntegralsAndKeepsLinkQueuePointValues(t *testing.T) {
	previous := measurements.Counters{
		Host: host.Stats{
			BusyTime: 6, AvailableCoreTime: 10, QueuePacketTime: 10, QueueCapacityTime: 20, FullQueueTime: 2,
			OfferedPackets: 10, ProcessedPackets: 5, QueueDroppedPackets: 1, DiscardedPackets: 1,
		},
		Receive: network.Stats{DeliveredBytes: 100},
		Return:  network.Stats{OfferedPackets: 10, TransmittedBytes: 80, QueueDroppedPackets: 2, LostPackets: 1},
	}
	collector := measurements.NewCollector(10, previous)
	current := measurements.Counters{
		Host: host.Stats{
			Enabled: true, Cores: 7, BusyTime: 14, AvailableCoreTime: 30,
			QueuePacketTime: 30, QueueCapacityTime: 30, FullQueueTime: 8, QueuedPackets: 0, QueueCapacity: 1,
			OfferedPackets: 15, ProcessedPackets: 8, QueueDroppedPackets: 3, DiscardedPackets: 2,
		},
		Receive: network.Stats{DeliveredBytes: 140},
		Return: network.Stats{
			OfferedPackets: 16, TransmittedBytes: 130, QueueDroppedPackets: 5, LostPackets: 2, QueuedPackets: 5,
		},
		ReturnQueueCapacity: 3,
	}
	report, ok := collector.Sample(20, 7, current)
	if !ok || report.Sequence != 7 || report.WindowStart != 10 || report.MeasuredAt != 20 ||
		!report.CPUEnabled || !report.HasCPUUtilization || report.CPUUtilization != 0.4 {
		t.Fatalf("CPU utilization used current cores instead of the window: %+v", report)
	}
	if !report.HasQueueOccupancy || report.MeanQueuedPackets != 2 || report.MeanQueueCapacity != 1 ||
		report.QueueOccupancy != 2 || report.QueueFullTime != 6*time.Nanosecond ||
		report.CPUQueuedPackets != 0 || report.CPUQueueCapacity != 1 ||
		report.ReturnQueuedPackets != 5 || report.ReturnQueueCapacity != 3 {
		t.Fatalf("weighted CPU occupancy was confused with point queue values: %+v", report)
	}
	if report.ReceiveBytes != 40 || report.TransmitBytes != 50 || report.OfferedPackets != 5 ||
		report.ProcessedPackets != 3 || report.CPUQueueDroppedPackets != 2 || report.CPUDiscardedPackets != 1 ||
		report.ReturnOfferedPackets != 6 || report.ReturnQueueDroppedPackets != 3 || report.ReturnLostPackets != 1 {
		t.Fatalf("resource deltas included work before this window: %+v", report)
	}
}

// Missing denominator and measured zero load remain separate states.
func TestCollectorDistinguishesUnavailableDenominatorsFromValidZeroDeltas(t *testing.T) {
	collector := measurements.NewCollector(0, measurements.Counters{})
	current := measurements.Counters{Host: host.Stats{QueuePacketTime: 10, QueuedPackets: 1}}
	unknown, ok := collector.Sample(10, 1, current)
	if !ok || unknown.HasCPUUtilization || unknown.HasQueueOccupancy || unknown.MeanQueuedPackets != 1 {
		t.Fatalf("unavailable capacity was reported as measured zero occupancy: %+v", unknown)
	}
	current.Host.Enabled = true
	current.Host.AvailableCoreTime = 10
	current.Host.QueueCapacityTime = 20
	current.Host.QueuedPackets = 0
	zero, ok := collector.Sample(20, 2, current)
	if !ok || zero.WindowStart != 10 || !zero.HasCPUUtilization || zero.CPUUtilization != 0 ||
		!zero.HasQueueOccupancy || zero.QueueOccupancy != 0 || zero.MeanQueuedPackets != 0 ||
		zero.ReceiveBytes != 0 || zero.TransmitBytes != 0 {
		t.Fatalf("a completed idle window did not retain valid zero measurements: %+v", zero)
	}
}

// Sampling closes a window independently of delivery; same-time reads and resets stay safe.
func TestCollectorAdvancesOnSamplingButNotOnSameTimeAndRebaselinesAfterReset(t *testing.T) {
	counters := func(received uint64) measurements.Counters {
		return measurements.Counters{Receive: network.Stats{DeliveredBytes: received}}
	}
	collector := measurements.NewCollector(0, counters(100))
	if first, ok := collector.Sample(10, 1, counters(110)); !ok || first.ReceiveBytes != 10 {
		t.Fatal("the first window did not close at collection time")
	}
	second, ok := collector.Sample(20, 2, counters(125))
	if !ok || second.WindowStart != 10 || second.ReceiveBytes != 15 {
		t.Fatal("an undelivered sample was included in a later window")
	}
	if _, ok := collector.Sample(20, 3, counters(999)); ok {
		t.Fatal("a same-time sample created a zero-duration window")
	}
	third, ok := collector.Sample(30, 4, counters(130))
	if !ok || third.WindowStart != 20 || third.ReceiveBytes != 5 {
		t.Fatal("a same-time sample advanced the previous counters")
	}
	if _, ok := collector.Sample(40, 5, counters(1)); ok {
		t.Fatal("a reset counter produced an unsigned delta")
	}
	afterReset, ok := collector.Sample(50, 6, counters(4))
	if !ok || afterReset.WindowStart != 40 || afterReset.ReceiveBytes != 3 {
		t.Fatalf("reset did not establish a fresh next window: %+v", afterReset)
	}
	// Offered traffic supplies the rejection denominator and must reset with its resource.
	afterResetCounters := counters(4)
	afterResetCounters.Return.OfferedPackets = 10
	collector = measurements.NewCollector(50, afterResetCounters)
	afterResetCounters.Return.OfferedPackets = 1
	if _, ok := collector.Sample(60, 7, afterResetCounters); ok {
		t.Fatal("a reset offered-packet counter produced a false rejection denominator")
	}
	afterResetCounters.Return.OfferedPackets = 3
	last, ok := collector.Sample(70, 8, afterResetCounters)
	if !ok || last.ReturnOfferedPackets != 2 || last.WindowStart != 60 {
		t.Fatal("offered-packet reset did not establish a fresh sampling window")
	}
}
