package simulation

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
)

// Run the complete preset: each wave must overflow CPU queues, then allow recovery.
func TestBurstHourScenarioOverloadsBackendsAndRecoversBetweenWaves(t *testing.T) {
	path := filepath.Join("..", "..", "..", "..", "examples", "reference", "l4-burst-hour.json")
	document, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	definition, err := scenario.DecodeDocument(document)
	if err != nil {
		t.Fatal(err)
	}
	world := newTimelineWorld(t, definition)
	advance := func(at time.Duration) {
		t.Helper()
		if err := world.Advance(context.Background(), at); err != nil {
			t.Fatal(err)
		}
	}
	cpuDrops := func() uint64 {
		var total uint64
		world.VisitBackends(func(backend BackendObservation) {
			total += backend.State.Host.QueueDroppedPackets
		})
		return total
	}

	for _, minute := range []int{5, 15, 25, 35, 45, 55} {
		burstAt := time.Duration(minute) * time.Minute
		advance(burstAt - time.Nanosecond)
		before := cpuDrops()

		// At 20 ms, SYNs and initial data overlap; all cores should be occupied.
		advance(burstAt + 20*time.Millisecond)
		world.VisitBackends(func(backend BackendObservation) {
			stats := backend.State.Host
			if stats.BusyCores != stats.Cores || stats.MaxQueuedPackets != 64 {
				t.Fatalf("burst at %d min did not saturate %s: %+v", minute, backend.State.ID, stats)
			}
		})
		if cpuDrops() <= before {
			t.Fatalf("burst at %d min produced no CPU queue drops", minute)
		}

		// Three minutes later, payload and retransmissions must have drained.
		// Add one second so a baseline arrival at the whole minute can finish too.
		advance(burstAt + 3*time.Minute + time.Second)
		world.VisitBackends(func(backend BackendObservation) {
			stats := backend.State.Host
			if stats.BusyCores != 0 || stats.QueuedPackets != 0 {
				t.Fatalf("%s was still processing data between bursts: %+v", backend.State.ID, stats)
			}
		})
		info := world.Info()
		if info.CompletedStreams != info.CreatedClients {
			t.Fatalf("at %s: completed %d of %d transfers", info.Now, info.CompletedStreams, info.CreatedClients)
		}
		t.Logf("burst at %d min: %d CPU drops; queues drained by %s", minute, cpuDrops()-before, info.Now)
	}

	advance(time.Hour)
	info := world.Info()
	if info.CreatedClients != 2232 || info.CompletedStreams != 2232 ||
		info.ClosedClients != 2232 || info.Payload.AcknowledgedBytes != 850_919_424 {
		t.Fatalf("unexpected final transfer totals: %+v", info)
	}

	// Loss belongs to finite backend CPU queues, not a hidden network bottleneck.
	world.VisitLinks(func(link LinkObservation) {
		if link.Stats.QueueDroppedPackets != 0 || link.Stats.LostPackets != 0 {
			t.Fatalf("unexpected network loss on %s: %+v", link.ID, link.Stats)
		}
	})
	if world.Ingress().Stats.QueueDroppedPackets != 0 || info.Forwarding.QueueDroppedPackets != 0 {
		t.Fatal("LB ingress and output queues must remain below their limits")
	}

	// Data recovery must dominate; probes sharing finite CPU queues can also displace SYNs.
	var dataRetries, synRetries uint64
	world.VisitClients(func(client ClientObservation) {
		dataRetries += client.State.Transfer.DataRetransmissions
		synRetries += client.State.Transfer.SynRetransmissions
	})
	if dataRetries <= synRetries {
		t.Fatalf("expected data recovery to dominate SYN retries, got data=%d SYN=%d retries", dataRetries, synRetries)
	}
}
