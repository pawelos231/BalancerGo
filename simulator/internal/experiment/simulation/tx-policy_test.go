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
	definition := baseScenario()
	definition.Fixed.LoadBalancer.EgressPolicy = "drr"
	world := newTimelineWorld(t, definition)
	if err := runWorld(context.Background(), world); err != nil {
		t.Fatal(err)
	}
	info := world.Info()
	if info.CompletedStreams != 2 || info.Forwarding.Policy != network.TXDRR || info.Forwarding.QueuedPackets != 0 {
		t.Fatalf("DRR run = %+v", info)
	}
}
