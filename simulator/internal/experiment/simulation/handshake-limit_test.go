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

// A bounded and unlimited backend receive the same arrivals, with no alternate backlog implementation.
func TestHandshakeLimitMixedLibraryExample(t *testing.T) {
	document, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "examples", "syn-flood", "handshake-limit-mixed.json"))
	if err != nil {
		t.Fatal(err)
	}
	definition, err := scenario.DecodeDocument(document)
	if err != nil {
		t.Fatal(err)
	}
	world := newTimelineWorld(t, definition)
	for _, at := range []time.Duration{3 * time.Second, 4 * time.Second, 8 * time.Second, 15 * time.Second} {
		advanceTimelinePolicy(t, world, at)
		t.Logf("at=%s sources=%d complete=%d", at, world.Info().CreatedClients, world.Info().CompletedStreams)
		world.VisitBackends(func(backend BackendObservation) {
			state := backend.State
			t.Logf("backend=%s max=%d current=%d peak=%d drops=%+v", state.ID, state.MaxHalfOpen,
				state.HalfOpenConnections, state.PeakHalfOpenConnections, state.Admission)
			if !state.Active || !backend.Probe.ObservedHealthy || backend.Probe.TimeoutCount != 0 ||
				state.Admission.GlobalRateLimitDroppedPackets != 0 || state.Admission.IPRateLimitDroppedPackets != 0 ||
				state.Admission.IPStateLimitDroppedPackets != 0 {
				t.Fatal("the backlog comparison relied on physical failure, health exclusion or a rate quota")
			}
			if state.ID == "api-0" && state.PeakHalfOpenConnections != 20 {
				t.Fatal("the bounded backend exceeded or never reached its reservation budget")
			}
			if at == 4*time.Second && state.ID == "api-0" &&
				(state.MaxHalfOpen != 10 || state.HalfOpenConnections != 20) {
				t.Fatal("shrinking the limit evicted reservations instead of changing future admission")
			}
			if at == 15*time.Second {
				wantPeak, wantDrops := uint32(20), uint64(494)
				if state.ID == "api-1" {
					wantPeak, wantDrops = 501, 0
				}
				if state.HalfOpenConnections != 0 || state.PeakHalfOpenConnections != wantPeak ||
					state.Admission.HandshakeLimitDroppedPackets != wantDrops || state.Admission.DroppedPackets != wantDrops ||
					state.Host.ProcessedPackets < 500 || backend.Probe.ReplyCount != 7 {
					t.Fatal("final peak/drop observations lost the state-cap proof or physical processing cost")
				}
			}
		})
		if world.ClientBackend(world.clients[0].Client.Key()) != "api-0" || world.Info().ScheduledTransferClients != 20 {
			t.Fatal("handshake rejection rerouted an earlier mapping or changed the ordinary transfer budget")
		}
	}
	if world.Info().CreatedClients != 1020 || world.Info().CompletedStreams != 20 ||
		world.Info().CreatedTransferClients != 20 || world.Info().CompletedPayloadBytes != 20*64000 {
		t.Fatal("the bounded/unlimited workload did not complete its finite ordinary transfers")
	}
}

// A handshake-only configuration commit must not refill an unchanged rate bucket.
func TestHandshakeLimitTimelinePreservesRateTokens(t *testing.T) {
	definition := timelineDefinition()
	makeState := func(limit uint32) scenariomodels.StateConfig {
		state := timelineDefinition().States["0"]
		state.Resources.Backends[0].Protection = &scenariomodels.ProtectionConfig{
			HandshakeLimit: &limit,
			RateLimits: &scenariomodels.RateLimitsConfig{Global: &scenariomodels.RateLimitConfig{
				PacketsPerSecond: scenarioRuntimeValue(uint32(1)),
				BurstPackets:     scenarioRuntimeValue(uint32(1)),
			}},
		}
		return state
	}
	definition.States["0"] = makeState(1)
	definition.States["1000000"] = makeState(2)
	world := newTimelineWorld(t, definition)
	backend := world.backends[world.configuration.Backends[0].ID].server
	packet := packetmodel.Packet{Key: &packetmodel.ClientKey{Protocol: packetmodel.TCP}, Flag: packetmodel.FlagACK}
	backend.HandlePacket(packet)
	eventtest.At(world, time.Millisecond, func() { backend.HandlePacket(packet) })
	advanceTimelinePolicy(t, world, time.Millisecond)
	if backend.MaxHalfOpen != 2 || backend.HostStats().OfferedPackets != 1 ||
		backend.AdmissionStats().GlobalRateLimitDroppedPackets != 1 {
		t.Fatal("a handshake-only edit reset rate tokens or missed configuration priority")
	}
}
