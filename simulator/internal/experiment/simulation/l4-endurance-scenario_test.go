package simulation

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
)

// Keep the entire day's schedule, but send one small transfer per group.
// The library preset's billion-packet workload must not run in ordinary tests.
func TestEnduranceScenarioAppliesTheFullDayWithSmallSmokeTraffic(t *testing.T) {
	path := filepath.Join("..", "..", "..", "..", "examples", "reference", "l4-endurance-day.json")
	document, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	definition, err := scenario.DecodeDocument(document)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := scenario.Compile(definition)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Fixed().Execution.Duration != 24*time.Hour || plan.TotalClients() != 28_840 {
		t.Fatal("the endurance preset must reserve its complete 24-hour workload")
	}

	// Reduce data and births, preserving every topology change and its virtual timestamp.
	definition.Fixed.Execution.MaxEvents = 10_000_000
	definition.Fixed.Workload.Defaults.Bytes = 4096
	for at, state := range definition.States {
		for index := range state.Workload.ClientGroups {
			group := &state.Workload.ClientGroups[index]
			group.Count = min(group.Count, 1)
			group.Stream.Bytes = scenarioRuntimeValue(4096)
		}
		definition.States[at] = state
	}
	world := newTimelineWorld(t, definition)

	// Physical availability and drain are distinct: drain first, power down later.
	for _, phase := range []struct {
		at                                time.Duration
		declared, available, acceptingNew int
		bandwidth                         int64
	}{
		{0, 8, 8, 8, 250_000_000},
		{6 * time.Hour, 12, 12, 12, 250_000_000},
		{8*time.Hour + 15*time.Minute, 13, 13, 12, 250_000_000},
		{9*time.Hour + 15*time.Minute, 13, 12, 12, 250_000_000},
		{10 * time.Hour, 13, 12, 12, 125_000_000},
		{10*time.Hour + 15*time.Minute, 13, 12, 12, 250_000_000},
		{12 * time.Hour, 13, 12, 4, 250_000_000},
		{12*time.Hour + 5*time.Minute, 13, 4, 4, 250_000_000},
		{14 * time.Hour, 13, 8, 8, 250_000_000},
		{18 * time.Hour, 13, 8, 8, 250_000_000},
		{18*time.Hour + 15*time.Minute, 13, 7, 7, 250_000_000},
		{18*time.Hour + 25*time.Minute, 13, 8, 8, 250_000_000},
		{23 * time.Hour, 13, 8, 8, 250_000_000},
		{24*time.Hour - time.Nanosecond, 13, 8, 8, 250_000_000},
		{24 * time.Hour, 13, 8, 8, 250_000_000},
	} {
		if err := world.Advance(context.Background(), phase.at); err != nil {
			t.Fatalf("advance to %s: %v", phase.at, err)
		}

		declared, available, acceptingNew := 0, 0, 0
		world.VisitBackends(func(backend BackendObservation) {
			declared++
			if backend.State.Active {
				available++
				if !backend.State.Draining {
					acceptingNew++
				}
			}
		})
		if declared != phase.declared || available != phase.available || acceptingNew != phase.acceptingNew {
			t.Fatalf("at %s: declared/available/not-draining = %d/%d/%d, want %d/%d/%d",
				phase.at, declared, available, acceptingNew,
				phase.declared, phase.available, phase.acceptingNew)
		}

		configuration, _ := world.CurrentConfiguration()
		if configuration.LoadBalancer.Ingress.BandwidthBitsPerSecond != phase.bandwidth ||
			configuration.LoadBalancer.ForwardingBitsPerSecond != phase.bandwidth {
			t.Fatalf("at %s: shared RX/TX budgets did not become %d bit/s", phase.at, phase.bandwidth)
		}
		// The horizon starts new periodic probes. Check settled data immediately before that boundary.
		if phase.at == 24*time.Hour-time.Nanosecond {
			if world.Info().Forwarding.QueuedPackets != 0 {
				t.Fatal("the final settling hour left packets waiting at the load balancer")
			}
			world.VisitLinks(func(link LinkObservation) {
				if link.Stats.QueuedPackets != 0 {
					t.Fatalf("the final settling hour left packets waiting on %s", link.ID)
				}
			})
		}
	}

	// There are 23 hourly groups, eight bursts and one short-connection generator.
	info := world.Info()
	if info.CreatedClients != 32 || info.CompletedStreams != 32 ||
		info.ClosedClients != 32 || info.Payload.AcknowledgedBytes != 32*4096 {
		t.Fatalf("small day: created %d, completed %d, closed %d, acknowledged %d bytes",
			info.CreatedClients, info.CompletedStreams, info.ClosedClients, info.Payload.AcknowledgedBytes)
	}
}
