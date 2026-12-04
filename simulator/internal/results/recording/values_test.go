package recording

import (
	"math"
	"testing"

	"load-balancer/internal/host"
	network "load-balancer/internal/network/links"
)

func TestDiagnosticValuesOmitOverflowAndUsePacketOnlyCPUCounts(t *testing.T) {
	values := networkValues(network.Stats{QueueWaitNanoseconds: math.MaxUint64}, network.Stats{QueueWaitNanoseconds: 1})
	if _, exists := values["networkQueueWaitNanoseconds"]; exists {
		t.Fatal("network wait overflow was recorded as a wrapped value")
	}
	addHostValues(values, host.Stats{
		OfferedPackets: 100, QueueDroppedPackets: 10, PacketJobsOffered: 70, PacketJobsDropped: 3,
		PacketQueueWaitOverflow: true,
	})
	if values["offeredPacketsCPU"] != "70" || values["droppedPacketsCPU"] != "3" {
		t.Fatalf("nonpacket jobs entered packet counters: %+v", values)
	}
	if _, exists := values["cpuQueueWaitNanoseconds"]; exists {
		t.Fatal("CPU wait overflow was recorded as a wrapped value")
	}
}
