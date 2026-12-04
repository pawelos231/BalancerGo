package simulation

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/test-support/event-test"
)

// Backend-wide quotas save CPU during a distributed SYN burst; every legitimate transfer remains accounted for.
func TestRateLimitMixedLibraryExample(t *testing.T) {
	document, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "examples", "syn-flood", "rate-limit-mixed.json"))
	if err != nil {
		t.Fatal(err)
	}
	definition, err := scenario.DecodeDocument(document)
	if err != nil {
		t.Fatal(err)
	}
	world := newTimelineWorld(t, definition)
	firstBackend := ""
	for _, at := range []time.Duration{2500 * time.Millisecond, 3 * time.Second, 5 * time.Second, 15 * time.Second} {
		advanceTimelinePolicy(t, world, at)
		info := world.Info()
		t.Logf("at=%s sources=%d ordinary=%d complete=%d", at, info.CreatedClients,
			info.CreatedTransferClients, info.CompletedStreams)
		world.VisitBackends(func(backend BackendObservation) {
			t.Logf("backend=%s admission=%+v CPU=%d halfOpen=%d probe=%+v", backend.State.ID,
				backend.State.Admission, backend.State.Host.ProcessedPackets, backend.State.HalfOpenConnections, backend.Probe)
			if !backend.Probe.ObservedHealthy || backend.Probe.TimeoutCount != 0 ||
				backend.State.Admission.IPRateLimitDroppedPackets != 0 || backend.State.Admission.IPStateLimitDroppedPackets != 0 {
				t.Fatal("the example used a hidden health mask or a different admission cause")
			}
			if at == 3*time.Second && backend.State.HalfOpenConnections != 100 {
				t.Fatal("the example no longer demonstrates that rate quotas can leave a full TCP backlog")
			}
		})
		mapped := world.ClientBackend(world.clients[0].Client.Key())
		if firstBackend != "" && mapped != firstBackend {
			t.Fatal("changing admission quotas moved an existing mapping")
		}
		firstBackend = mapped
		if info.ScheduledTransferClients != 20 {
			t.Fatal("rate limiting changed the legitimate transfer budget")
		}
		if at == 5*time.Second {
			for _, backend := range world.configuration.Backends {
				limits := backend.Protection.RateLimits
				if limits.Global.Enabled || !limits.IP.Enabled {
					t.Fatal("turning the global scope off changed the retained IP scope")
				}
			}
		}
	}
	if world.Info().CreatedClients != 1020 || world.Info().CreatedTransferClients != 20 ||
		world.Info().CompletedStreams != 20 || world.Info().CompletedPayloadBytes != 20*64000 {
		t.Fatal("the finite mixed workload did not retain all sources and complete its ordinary transfers")
	}
	baseline := definition
	baseline.States = make(map[string]scenariomodels.StateConfig, len(definition.States))
	for at, state := range definition.States {
		state.Resources.Backends = append([]scenariomodels.BackendStateConfig(nil), state.Resources.Backends...)
		for index := range state.Resources.Backends {
			state.Resources.Backends[index].Protection = nil
		}
		baseline.States[at] = state
	}
	ordinary := newTimelineWorld(t, baseline)
	advanceTimelinePolicy(t, ordinary, 15*time.Second)
	for id, backend := range world.backends {
		drops := backend.server.AdmissionStats()
		saved := ordinary.backends[id].server.HostStats().ProcessedPackets - backend.server.HostStats().ProcessedPackets
		want := map[string]uint64{"api-0": 338, "api-1": 385}[id]
		if saved != want || drops.DroppedPackets != want+drops.HandshakeLimitDroppedPackets ||
			drops.GlobalRateLimitDroppedPackets != want ||
			drops.TrackedIPCount != 0 || backend.server.HalfOpenConnections != 0 {
			t.Fatalf("the pre-CPU gate did not account for saved work or retained state: %s saved=%d drops=%+v", id, saved, drops)
		}
		t.Logf("backend=%s savedCPUjobs=%d", id, saved)
	}
}

// Configuration priority disables a quota before a packet at that timestamp without replacing the backend.
func TestRateLimitTimelinePreservesUnchangedScopeAndDisablesBeforePacket(t *testing.T) {
	definition := timelineDefinition()
	setProtection := func(state scenariomodels.StateConfig, global uint32) scenariomodels.StateConfig {
		state.Resources.Backends = append([]scenariomodels.BackendStateConfig(nil), state.Resources.Backends...)
		limits := &scenariomodels.RateLimitsConfig{IP: &scenariomodels.RateLimitConfig{
			PacketsPerSecond: scenarioRuntimeValue(uint32(1)), BurstPackets: scenarioRuntimeValue(uint32(1)),
		}}
		if global != 0 {
			limits.Global = &scenariomodels.RateLimitConfig{
				PacketsPerSecond: scenarioRuntimeValue(uint32(1)), BurstPackets: &global,
			}
		}
		state.Resources.Backends[0].Protection = &scenariomodels.ProtectionConfig{RateLimits: limits}
		return state
	}
	definition.States["0"] = setProtection(definition.States["0"], 1)
	renamed := setProtection(timelineDefinition().States["0"], 1)
	renamed.Resources.Backends[0].Name = "metadata only"
	definition.States["1000000"] = renamed
	definition.States["2000000"] = setProtection(timelineDefinition().States["0"], 2)
	definition.States["3000000"] = setProtection(timelineDefinition().States["0"], 0)
	world := newTimelineWorld(t, definition)
	id := world.configuration.Backends[0].ID
	backend := world.backends[id].server
	packet := packetmodel.Packet{
		Key:  &packetmodel.ClientKey{SrcIP: packetmodel.IPv4FromOctets(192, 0, 2, 1), Protocol: packetmodel.TCP},
		Flag: packetmodel.FlagACK,
	}
	backend.HandlePacket(packet)
	for _, at := range []time.Duration{time.Millisecond, 2 * time.Millisecond, 3 * time.Millisecond} {
		eventtest.At(world, at, func() { backend.HandlePacket(packet) })
	}
	advanceTimelinePolicy(t, world, 3*time.Millisecond)
	stats := backend.AdmissionStats()
	if world.backends[id].server != backend || stats.GlobalRateLimitDroppedPackets != 1 ||
		stats.IPRateLimitDroppedPackets != 2 || backend.HostStats().OfferedPackets != 1 {
		t.Fatalf("unrelated edits reset permits or off ran after packet admission: %+v", stats)
	}
}
