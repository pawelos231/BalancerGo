package simulation

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/network/protocols/tcp"
	"load-balancer/internal/randomness"
)

// Unique attack sources share real links and CPU without becoming ordinary transfers.
func TestSYNOnlyMixedLibraryExample(t *testing.T) {
	path := filepath.Join("..", "..", "..", "..", "examples", "syn-flood", "syn-only-mixed.json")
	document, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	definition, err := scenario.DecodeDocument(document)
	if err != nil {
		t.Fatal(err)
	}
	world := newTimelineWorld(t, definition)
	for _, at := range []time.Duration{time.Second, 2500 * time.Millisecond, 3 * time.Second, 15 * time.Second} {
		advanceTimelinePolicy(t, world, at)
		info := world.Info()
		t.Logf("at=%s sources=%d scheduled=%d transfers=%d planned-transfers=%d complete=%d",
			at, info.CreatedClients, info.ScheduledClients, info.CreatedTransferClients,
			info.ScheduledTransferClients, info.CompletedStreams)
		world.VisitBackends(func(backend BackendObservation) {
			t.Logf("  backend=%s half-open=%d active=%d packets=%d payload=%d",
				backend.State.ID, backend.State.HalfOpenConnections, backend.State.ActiveConnections,
				backend.State.NumberOfHandledPackets, backend.State.ReceivedPayloadBytes)
			if at == 2500*time.Millisecond && backend.State.HalfOpenConnections != 100 {
				t.Fatal("the SYN burst did not fill the existing backend half-open backlog")
			}
		})
		if info.ScheduledTransferClients != 20 ||
			(at == 3*time.Second && (info.CreatedClients != 1007 || info.ScheduledClients != 1020)) {
			t.Fatal("stopping attack arrivals changed the legitimate transfer quota or retained unborn attack slots")
		}
	}
	attacks := 0
	for _, runtime := range world.clients {
		if runtime.Config.SourceMode != scenariomodels.SourceSYNOnly {
			continue
		}
		attacks++
		state := runtime.Client.GetState()
		if runtime.ToInput.Stats().OfferedPackets != 1 || runtime.Client.IsHandshakeCompleted() ||
			state.Connection.State != tcp.TCPClosed || state.RetrySyn != 0 || state.RetryData != 0 ||
			state.AcknowledgedPayloadBytes != 0 {
			t.Fatalf("SYN source created ordinary protocol work: %s %+v", runtime.ID, state)
		}
	}
	info := world.Info()
	if attacks != 1000 || info.CreatedClients != 1020 || info.CreatedTransferClients != 20 ||
		info.CompletedStreams != 20 || info.CompletedPayloadBytes != 20*64000 ||
		info.LoadBalancerHost.ProcessedPackets < 1000 || info.LoadBalancerHost.BusyTime <= 0 {
		t.Fatalf("mixed workload lost ordinary progress or physical attack work: %+v", info)
	}
	world.VisitBackends(func(backend BackendObservation) {
		if backend.State.HalfOpenConnections != 0 || backend.State.Host.ProcessedPackets < 500 ||
			backend.State.Host.BusyTime <= 0 || !backend.Probe.ObservedHealthy {
			t.Fatal("backend cleanup, physical CPU accounting or independent health changed")
		}
	})
	world.Stop()
	if world.Info().ClosedClients != 20 || world.Info().ActiveSources != 0 || world.Info().PendingEvents != 0 {
		t.Fatal("whole-world stop counted attack shutdowns as ordinary closes or retained work")
	}
}

// A source mode edit preserves an already sampled arrival; each birth freezes its own mode.
func TestSourceModeChangesOnlyFutureBirthsAndRetainsPendingGap(t *testing.T) {
	definition := baseScenario()
	definition.Fixed.RandomProfiles = map[string]randomness.Profile{
		"arrival": workloadConstant(randomness.UnitNanoseconds, "10000000"),
	}
	makeState := func(mode scenariomodels.ClientSourceMode, bytes int) scenariomodels.StateConfig {
		state := baseScenario().States["0"]
		state.Workload.ClientGroups = []scenariomodels.ClientGroup{{
			ID: "clients", Count: 4, SourceMode: &mode,
			ClientGapProfile: scenarioRuntimeValue("arrival"),
		}}
		if mode == scenariomodels.SourceTCP {
			state.Workload.ClientGroups[0].Stream.Bytes = &bytes
		}
		return state
	}
	definition.States["0"] = makeState(scenariomodels.SourceTCP, 7)
	definition.States["5000000"] = makeState(scenariomodels.SourceSYNOnly, 0)
	definition.States["15000000"] = makeState(scenariomodels.SourceTCP, 9)
	world := newTimelineWorld(t, definition)
	advanceTimelinePolicy(t, world, 0)
	group := world.clientGroups["clients"]
	pending := group.ArrivalEventID
	advanceTimelinePolicy(t, world, 5*time.Millisecond)
	if group.ArrivalEventID != pending || group.pendingArrivalGap != 10*time.Millisecond ||
		world.createdClients != 1 || world.scheduledTransferClients != 1 {
		t.Fatal("switching to SYN-only replanned a pending birth or reserved unborn ordinary transfers")
	}
	advanceTimelinePolicy(t, world, 10*time.Millisecond)
	pending = group.ArrivalEventID
	advanceTimelinePolicy(t, world, 15*time.Millisecond)
	if group.ArrivalEventID != pending || world.scheduledTransferClients != 3 {
		t.Fatal("returning to TCP replanned a birth or counted an earlier SYN as a transfer")
	}
	advanceTimelinePolicy(t, world, 40*time.Millisecond)
	for index, expected := range []struct {
		mode  scenariomodels.ClientSourceMode
		bytes int
	}{
		{scenariomodels.SourceTCP, 7},
		{scenariomodels.SourceSYNOnly, 0},
		{scenariomodels.SourceTCP, 9},
		{scenariomodels.SourceTCP, 9},
	} {
		config := world.clients[index].Config
		if config.SourceMode != expected.mode || config.Stream.Bytes != expected.bytes {
			t.Fatalf("birth %d changed mode or stream: %+v", index, config)
		}
	}
	if world.createdTransferClients != 3 || world.scheduledClients != 4 || world.scheduledTransferClients != 3 {
		t.Fatal("mixed births lost ordinary-only and all-source quota accounting")
	}
}

// Ordinary-only stop, removal and budget edits retain their original source/transfer equivalence.
func TestOrdinarySourceTransferCountsStayEquivalentAcrossTimelineEdits(t *testing.T) {
	for _, example := range []struct {
		name    string
		initial int
		count   int
		at      string
		remove  bool
		born    int
	}{
		{"stop", 3, 0, "50000000", false, 1},
		{"remove", 3, 0, "50000000", true, 1},
		{"shrink", 3, 1, "150000000", false, 2},
		{"grow", 1, 3, "50000000", false, 3},
	} {
		t.Run(example.name, func(t *testing.T) {
			definition := timelineDefinition()
			initial := definition.States["0"]
			initial.Workload.ClientGroups[0].Count = example.initial
			initial.Workload.ClientGroups[0].ClientGap = 100 * time.Millisecond
			definition.States["0"] = initial
			next := timelineDefinition().States["0"]
			next.Workload.ClientGroups[0].Count = example.count
			next.Workload.ClientGroups[0].ClientGap = 100 * time.Millisecond
			if example.remove {
				next.Workload.ClientGroups = nil
			}
			definition.States[example.at] = next
			world := newTimelineWorld(t, definition)
			advanceTimelinePolicy(t, world, 400*time.Millisecond)
			info := world.Info()
			if info.CreatedClients != example.born || info.ScheduledClients != example.born ||
				info.CreatedTransferClients != info.CreatedClients || info.ScheduledTransferClients != info.ScheduledClients {
				t.Fatalf("ordinary source and transfer counts diverged: %+v", info)
			}
		})
	}
}

// SYN-only births skip inherited TCP workload samplers.
func TestSYNOnlyBirthSkipsAllWorkloadSamplingAndAllowsImmediateBurst(t *testing.T) {
	definition := timelineDefinition()
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Workload.ClientGroups[0].Count = 3
		state.Workload.ClientGroups[0].SourceMode = scenarioRuntimeValue(scenariomodels.SourceSYNOnly)
	})
	world := newTimelineWorld(t, definition)
	// Invalid sampler names here would panic if startClient sampled ordinary workload.
	world.clientGroups["clients"].Config.Stream = scenariomodels.StreamConfig{
		BytesProfile: "not-bound", HoldOpenProfile: "not-bound", DisconnectAfterProfile: "not-bound",
	}
	advanceTimelinePolicy(t, world, 0)
	if world.createdClients != 3 || world.createdTransferClients != 0 || world.scheduledTransferClients != 0 {
		t.Fatal("zero-gap SYN births did not form an immediate source-only burst")
	}
	for _, runtime := range world.clients {
		if runtime.ToInput.Stats().OfferedPackets != 1 {
			t.Fatal("an immediate SYN birth emitted more than one packet")
		}
	}
	if err := world.StopClient(world.clients[0].ID); err != nil {
		t.Fatal(err)
	}
	if world.Info().ActiveSources != 2 || world.Info().ClosedClients != 0 {
		t.Fatal("stopping one attack source changed ordinary close counts or retained an active source")
	}
}
