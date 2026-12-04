package simulation

import (
	"reflect"
	"testing"
	"time"

	scenariomodels "load-balancer/internal/experiment/scenario/models"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/randomness"
	"load-balancer/internal/test-support/event-test"
)

func TestCapacityMembershipCommitIsAtomicAndKeepsMappings(t *testing.T) {
	definition := timelineDefinition()
	definition.Fixed.BaseWeights = &scenariomodels.BaseWeightConfig{Policy: "auto"}
	definition.Fixed.Network.Defaults.BandwidthBitsPerSecond = 1_000_000_000_000
	initial := definition.States["0"]
	initial.Resources.Backends[0].Weight = scenarioRuntimeValue(0.0)
	initial.Resources.Backends[0].Host.PacketProcessingTime = scenarioRuntimeValue(10 * time.Microsecond)
	initial.Resources.Backends[1].Host.PacketProcessingTime = scenarioRuntimeValue(20 * time.Microsecond)
	definition.States["0"] = initial

	next := initial
	next.Resources.Backends = append([]scenariomodels.BackendStateConfig(nil), initial.Resources.Backends...)
	third := next.Resources.Backends[0]
	third.ID, third.Address = "third", "10.0.0.3"
	third.Host.PacketProcessingTime = scenarioRuntimeValue(time.Microsecond)
	next.Resources.Backends = append(next.Resources.Backends, third)
	definition.States["100000000"] = next
	world := newTimelineWorld(t, definition)
	world.VisitBackends(func(backend BackendObservation) {
		if backend.Capacity == nil || backend.ProposedWeight != backend.BaseWeight ||
			backend.AppliedWeight != backend.BaseWeight {
			t.Fatal("static did not initialize proposed and applied weights from the automatic base")
		}
	})
	backends := world.lb.GetServers()
	if selected, err := world.lb.Route(timelinePolicyClient(t, world, 0)); err != nil || selected != backends[0] {
		t.Fatal("the ignored zero declaration excluded a capacity backend")
	}
	pinned := timelinePolicyClient(t, world, 1)
	if selected, err := world.lb.Route(pinned); err != nil || selected != backends[1] {
		t.Fatal("failed to create the initial pinned mapping")
	}

	// Editing an observation cannot rewrite live metadata.
	world.VisitBackends(func(backend BackendObservation) { backend.Capacity.CPU.SegmentsPerSecond = 0 })
	world.VisitBackends(func(backend BackendObservation) {
		if backend.Capacity.CPU.SegmentsPerSecond == 0 {
			t.Fatal("an observation changed the live capacity explanation")
		}
	})

	inspection := &weightInspection{}
	world.lb.SetAlgorithm(inspection)
	observed := false
	eventtest.At(world, 100*time.Millisecond, func() {
		observed = true
		if _, err := world.lb.Route(timelinePolicyClient(t, world, 2)); err != nil {
			t.Fatal(err)
		}
		assertCandidateWeights(t, inspection.candidates, []expectedWeight{
			{value: .1, declared: true}, {value: .05, declared: true}, {value: 1, declared: true},
		})
		if selected, err := world.lb.Route(pinned); err != nil || selected != backends[1] {
			t.Fatal("a capacity update replaced an existing TCP mapping")
		}
		world.VisitBackends(func(backend BackendObservation) {
			if backend.ProposedWeight != backend.BaseWeight || backend.AppliedWeight != backend.BaseWeight {
				t.Fatal("the automatic timeline edit left obsolete static weight stages")
			}
			if backend.State.ID == backends[0].ID && (!backend.DeclaredWeight.IsExplicit() || backend.DeclaredWeight.Value() != 0 || backend.BaseWeight != .1) {
				t.Fatal("the committed declaration and effective weight diverged")
			}
		})
	})
	advanceTimelinePolicy(t, world, 100*time.Millisecond)
	if !observed {
		t.Fatal("the atomic observer did not execute")
	}
}

func TestCapacityPreparationAndObservationKeepCPUStreams(t *testing.T) {
	run := func(policy string) []time.Duration {
		definition := timelineDefinition()
		definition.Fixed.BaseWeights = &scenariomodels.BaseWeightConfig{Policy: policy}
		definition.Fixed.RandomProfiles = map[string]randomness.Profile{"cpu": {
			Kind: randomness.KindUniform, Unit: randomness.UnitNanoseconds,
			Min: scenarioRuntimeValue("2"), Max: scenarioRuntimeValue("11"),
		}}
		for index := range definition.States["0"].Resources.Backends {
			definition.States["0"].Resources.Backends[index].Host.PacketProcessingTimeProfile = scenarioRuntimeValue("cpu")
		}
		world := newTimelineWorld(t, definition)
		var completed []time.Duration
		packet := packetmodel.Packet{Key: &packetmodel.ClientKey{Protocol: packetmodel.TCP}}
		for range 8 {
			world.lb.GetServers()[0].HandlePacketIf(testPacketSnapshot(packet), func() bool {
				completed = append(completed, world.Now())
				return false
			})
		}
		for at := time.Duration(0); at <= 100; at++ {
			advanceTimelinePolicy(t, world, at)
			world.VisitBackends(func(BackendObservation) {})
		}
		return completed
	}
	manual, computed := run("manual"), run("auto")
	if len(manual) != 8 || !reflect.DeepEqual(manual, computed) {
		t.Fatalf("capacity changed realized CPU work: manual=%v capacity=%v", manual, computed)
	}
}
