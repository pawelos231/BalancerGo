package simulation

import (
	"context"
	"reflect"
	"testing"

	network "load-balancer/internal/network/links"
)

func TestFIFOSelectionAliasesPreserveCompleteRun(t *testing.T) {
	var baseline worldReadings
	for index, policy := range []string{"", "fifo", "default"} {
		definition := baseScenario()
		definition.Fixed.LoadBalancer.EgressPolicy = policy
		world := newTimelineWorld(t, definition)
		if err := runWorld(context.Background(), world); err != nil {
			t.Fatal(err)
		}
		readings := readWorld(world)
		if index == 0 {
			baseline = readings
		} else if !reflect.DeepEqual(readings, baseline) {
			t.Fatalf("policy %q changed FIFO measurements or event ordering", policy)
		}
	}
}

func TestDRRCompletesTCPTransfersThroughBothDirections(t *testing.T) {
	checkTXTransfers(t, network.TXDRR)
}

func TestWFQCompletesTCPTransfersThroughBothDirections(t *testing.T) {
	checkTXTransfers(t, network.TXWFQ)
}

func checkTXTransfers(t *testing.T, policy network.TXPolicy) {
	t.Helper()
	definition := baseScenario()
	definition.Fixed.LoadBalancer.EgressPolicy = string(policy)
	world := newTimelineWorld(t, definition)
	if err := runWorld(context.Background(), world); err != nil {
		t.Fatal(err)
	}
	info := world.Info()
	if info.CompletedStreams != 2 || info.Forwarding.Policy != policy || info.Forwarding.QueuedPackets != 0 {
		t.Fatalf("%s run = %+v", policy, info)
	}
}
