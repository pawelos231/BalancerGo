package simulation

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"load-balancer/internal/randomness"
)

// Equal finite backlogs compare ordinary SYN rejection and state-free cookie overflow.
func TestSYNCookiesMixedLibraryExample(t *testing.T) {
	document, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "examples", "syn-flood", "syn-cookies-mixed.json"))
	if err != nil {
		t.Fatal(err)
	}
	definition, err := scenario.DecodeDocument(document)
	if err != nil {
		t.Fatal(err)
	}
	world := newTimelineWorld(t, definition)
	for _, phase := range []struct {
		at       time.Duration
		complete int
		accepted uint64
	}{
		{3 * time.Second, 5, 0},
		{5 * time.Second, 7, 2},
		{8 * time.Second, 11, 4},
		{15 * time.Second, 20, 4},
	} {
		advanceTimelinePolicy(t, world, phase.at)
		t.Logf("at=%s sources=%d complete=%d", phase.at, world.Info().CreatedClients, world.Info().CompletedStreams)
		if world.Info().CompletedStreams != phase.complete || world.Info().ScheduledTransferClients != 20 {
			t.Fatal("cookie overflow changed the finite ordinary workload or its verified progress")
		}
		world.VisitBackends(func(backend BackendObservation) {
			t.Logf("backend=%s current=%d peak=%d CPU=%d admission=%+v", backend.State.ID,
				backend.State.HalfOpenConnections, backend.State.PeakHalfOpenConnections,
				backend.State.Host.ProcessedPackets, backend.State.Admission)
			state := backend.State
			if state.MaxHalfOpen != 20 || state.PeakHalfOpenConnections != 20 || !state.Active ||
				!backend.Probe.ObservedHealthy || backend.Probe.TimeoutCount != 0 ||
				state.Admission.SYNCookieValidationDroppedPackets != 0 {
				t.Fatal("cookie overflow lost the common state cap or depended on health exclusion")
			}
			if state.ID == "api-1" && (state.Admission.SYNCookieAcceptedConnections != phase.accepted ||
				state.Admission.DroppedPackets != 0 || state.Admission.HandshakeLimitDroppedPackets != 0) {
				t.Fatal("cookie challenges became drops or failed to recover ordinary connections")
			}
			if phase.at == 15*time.Second {
				if state.HalfOpenConnections != 0 || state.Host.ProcessedPackets < 500 || backend.Probe.ReplyCount != 7 {
					t.Fatal("cookie comparison omitted physical CPU work, native probe replies or reservation cleanup")
				}
				if state.ID == "api-0" && (state.Admission.HandshakeLimitDroppedPackets != 493 ||
					state.Admission.SYNCookieChallengesSent != 0 || state.Admission.DroppedPackets != 493) {
					t.Fatal("the off backend did not retain its ordinary new-SYN rejection behavior")
				}
				if state.ID == "api-1" && state.Admission.SYNCookieChallengesSent != 484 {
					t.Fatal("stateless challenges were lost from the bounded observations")
				}
			}
		})
	}
	if world.Info().CreatedClients != 1020 || world.Info().CreatedTransferClients != 20 ||
		world.Info().CompletedPayloadBytes != 20*64000 ||
		world.backends["api-1"].returnLink.Stats().OfferedPackets <= world.backends["api-0"].returnLink.Stats().OfferedPackets+400 {
		t.Fatal("the cookie run lost source/payload accounting or omitted the physical cost of challenge replies")
	}
}

// First data recovers a lost third ACK through the real links; established cookie flows survive mode off.
func TestSYNCookiePhysicalFlowRecoveryAndModeOff(t *testing.T) {
	for _, dropACK := range []bool{false, true} {
		t.Run(map[bool]string{false: "established survives off", true: "first data recovers ACK"}[dropACK], func(t *testing.T) {
			definition := baseScenario()
			definition.Fixed.Workload.Defaults = scenariomodels.StreamConfig{Bytes: 64, PacketGap: 20 * time.Millisecond}
			definition.Fixed.TCP.SACKEnabled = scenarioRuntimeValue(true)
			definition.Fixed.TCP.ECNEnabled = scenarioRuntimeValue(true)
			initial := definition.States["0"]
			initial.Resources.Backends = initial.Resources.Backends[:1]
			initial.Resources.Backends[0].Protection = &scenariomodels.ProtectionConfig{
				HandshakeLimit: scenarioRuntimeValue(uint32(1)),
				SYNCookies:     scenarioRuntimeValue(tcp.SYNCookiesOnOverflow),
			}
			initial.Workload.ClientGroups[0].Count = 1
			definition.States["0"] = initial
			if !dropACK {
				off := initial
				off.Resources.Backends = append([]scenariomodels.BackendStateConfig(nil), initial.Resources.Backends...)
				off.Resources.Backends[0].Protection = &scenariomodels.ProtectionConfig{
					HandshakeLimit: scenarioRuntimeValue(uint32(1)),
					SYNCookies:     scenarioRuntimeValue(tcp.SYNCookiesOff),
				}
				definition.States["10000000"] = off
			}
			world := newTimelineWorld(t, definition)
			backend := world.backends[initial.Resources.Backends[0].ID].server
			backend.HandlePacket(packetmodel.Packet{
				Key: &packetmodel.ClientKey{SrcIP: packetmodel.IPv4FromOctets(192, 0, 2, 3), Protocol: packetmodel.TCP}, Flag: packetmodel.FlagSYN,
			})
			advanceTimelinePolicy(t, world, 0)
			runtime := world.clients[0]
			dropped := false
			if dropACK {
				runtime.Client.SetSender(func(packet packetmodel.Packet) {
					if !dropped && packet.Flag == packetmodel.FlagACK && packet.Size == 0 {
						dropped = true
						return
					}
					transmitTestPacket(runtime.ToInput, packet, func(packet packetmodel.Packet) {
						transmitTestPacket(world.clientIngress, packet, func(packet packetmodel.Packet) {
							if world.lb.HasClient(runtime.Client) {
								world.lb.HandleClientPacket(testPacketSnapshot(packet))
							}
						})
					})
				})
			}
			advanceTimelinePolicy(t, world, 100*time.Millisecond)
			stats := backend.AdmissionStats()
			if world.completedStreams != 1 || backend.GetState().ReceivedPayloadBytes != 64 ||
				backend.HalfOpenConnections != 1 || stats.SYNCookieAcceptedConnections != 1 ||
				stats.SYNCookieChallengesSent != 1 || stats.DroppedPackets != 0 ||
				!runtime.Client.GetECNState().Negotiated || runtime.Client.GetRTOState().Samples == 0 ||
				backend.LatencyP95Milli != 0 || (dropACK && !dropped) {
				t.Fatalf("physical cookie transfer lost protocol behavior or fabricated a SYN-time sample: %+v", stats)
			}
		})
	}
}

// Dedicated per-backend draws repeat with the seed, ignore unrelated RNG work, and advance on re-addition.
func TestSYNCookieWorldKeysAreDeterministicIsolatedAndRenewed(t *testing.T) {
	makeWorld := func(seed int64) *World {
		definition := timelineDefinition()
		definition.Fixed.Execution.Seed = seed
		editInitialState(&definition, func(state *scenariomodels.StateConfig) {
			state.Resources.Backends[0].Protection = &scenariomodels.ProtectionConfig{
				HandshakeLimit: scenarioRuntimeValue(uint32(1)),
				SYNCookies:     scenarioRuntimeValue(tcp.SYNCookiesOnOverflow),
			}
		})
		return newTimelineWorld(t, definition)
	}
	challenge := func(world *World) uint64 {
		backend := world.backends[world.configuration.Backends[0].ID].server
		var cookie uint64
		backend.SetSender(func(packet packetmodel.Packet) { cookie = packet.Seq })
		backend.HandlePacket(packetmodel.Packet{
			Key:  &packetmodel.ClientKey{SrcIP: packetmodel.IPv4FromOctets(192, 0, 2, 2), Protocol: packetmodel.TCP},
			Flag: packetmodel.FlagSYN,
		})
		backend.HandlePacket(packetmodel.Packet{
			Key:  &packetmodel.ClientKey{SrcIP: packetmodel.IPv4FromOctets(192, 0, 2, 1), Protocol: packetmodel.TCP},
			Flag: packetmodel.FlagSYN,
		})
		return cookie
	}
	first, same, different := makeWorld(81), makeWorld(81), makeWorld(82)
	for range 100 {
		same.randomGenerators.Stream("algorithm", randomness.Selection).Uint64()
		same.randomGenerators.Stream("balancer", randomness.PacketLoss).Uint64()
	}
	old := challenge(first)
	if old != challenge(same) || old == challenge(different) || old&(1<<62) == 0 {
		t.Fatal("cookie keys lost seed repeatability or consumed an unrelated RNG stream")
	}
	config := first.configuration.Backends[0].NormalizedBackend
	first.removeBackend(config.ID)
	prepared, err := prepareBackend(config)
	if err != nil {
		t.Fatal(err)
	}
	first.addBackend(prepared)
	if replacement := challenge(first); replacement == old {
		t.Fatal("re-adding a backend reused its retired cookie key")
	}
	backend := first.backends[config.ID].server
	backend.HandlePacket(packetmodel.Packet{
		Key:  &packetmodel.ClientKey{SrcIP: packetmodel.IPv4FromOctets(192, 0, 2, 1), Protocol: packetmodel.TCP},
		Flag: packetmodel.FlagACK,
		Seq:  1,
		Ack:  old + 1,
	})
	if backend.ActiveConnections != 0 || backend.AdmissionStats().SYNCookieValidationDroppedPackets != 1 {
		t.Fatal("a retired backend's cookie restored state in its replacement")
	}
}

// Omitted and explicit off retain identical packet flow and every detached world observation.
func TestSYNCookieDefaultOffPreservesWorldBehavior(t *testing.T) {
	definition := baseScenario()
	omitted := newTimelineWorld(t, definition)
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		for index := range state.Resources.Backends {
			state.Resources.Backends[index].Protection = &scenariomodels.ProtectionConfig{
				SYNCookies: scenarioRuntimeValue(tcp.SYNCookiesOff),
			}
		}
	})
	explicit := newTimelineWorld(t, definition)
	advanceTimelinePolicy(t, omitted, omitted.EndTime())
	advanceTimelinePolicy(t, explicit, explicit.EndTime())
	if !reflect.DeepEqual(readWorld(omitted), readWorld(explicit)) {
		t.Fatal("explicit off changed the existing world behavior")
	}
}
