package simulation

import (
	"context"
	"reflect"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/randomness"
	"load-balancer/internal/randomness/samplers"
	"load-balancer/internal/test-support/event-test"
)

// Renaming a 2..11-ns profile must preserve each backend's seeded sequence.
func TestCPUProfileStreamsSurviveTimelineAndIgnoreObservations(t *testing.T) {
	profile := randomness.Profile{
		Kind: randomness.KindUniform,
		Unit: randomness.UnitNanoseconds,
		Min:  scenarioRuntimeValue("2"),
		Max:  scenarioRuntimeValue("11"),
	}

	run := func(seed int64, observe, otherResource bool) []time.Duration {
		definition := timelineDefinition()
		definition.Fixed.Execution.Seed = seed
		definition.Fixed.RandomProfiles = map[string]randomness.Profile{"first": profile, "renamed": profile}
		initial := definition.States["0"]
		for i := range initial.Resources.Backends {
			initial.Resources.Backends[i].Host = scenariomodels.HostConfig{
				PacketProcessingTimeProfile: scenarioRuntimeValue("first"),
			}
		}
		definition.States["0"] = initial

		next := timelineDefinition().States["0"]
		for i := range next.Resources.Backends {
			next.Resources.Backends[i].Host = scenariomodels.HostConfig{
				PacketProcessingTimeProfile: scenarioRuntimeValue("renamed"),
			}
		}
		definition.States["5"] = next
		world := newTimelineWorld(t, definition)

		var completed []time.Duration
		packet := packetmodel.Packet{Key: &packetmodel.ClientKey{Protocol: packetmodel.TCP}}
		for range 8 {
			world.lb.GetServers()[0].HandlePacketIf(testPacketSnapshot(packet), func() bool {
				completed = append(completed, world.Now())
				return false
			})
			if otherResource {
				world.lb.GetServers()[1].HandlePacketIf(
					testPacketSnapshot(packet), func() bool { return false },
				)
			}
		}

		if observe {
			for at := time.Duration(0); at <= 100; at++ {
				if err := world.Advance(context.Background(), at); err != nil {
					t.Fatal(err)
				}
				_ = world.Info()
				world.VisitBackends(func(BackendObservation) {})
				world.SampleTraffic()
			}
		} else if err := world.Advance(context.Background(), 100); err != nil {
			t.Fatal(err)
		}
		return completed
	}

	baseline := run(41, false, false)
	if !reflect.DeepEqual(baseline, run(41, true, true)) {
		t.Fatal("observation or another CPU changed the resource stream")
	}
	if reflect.DeepEqual(baseline, run(42, true, false)) {
		t.Fatal("different seeds did not change CPU realizations")
	}

	// Compare with direct draws to catch preparation draws or resets on rename.
	definition := timelineDefinition()
	sampler, err := samplers.NewInteger(profile)
	if err != nil {
		t.Fatal(err)
	}
	rng := randomness.NewRandomGenerators(41).Stream(
		BackendNodeID(definition.States["0"].Resources.Backends[0].ID),
		randomness.CPUProcessing,
	)
	var want []time.Duration
	var at time.Duration
	for range 8 {
		at += time.Duration(sampler.Sample(rng))
		want = append(want, at)
	}
	if !reflect.DeepEqual(baseline, want) {
		t.Fatalf("profile preparation or rename consumed/reset RNG: got=%v want=%v", baseline, want)
	}
}

// Switching at 5 ns leaves the active 10-ns job intact and gives its waiter 3 ns.
func TestCPUProfileChangeKeepsActiveDeadlineAndResamplesQueuedWork(t *testing.T) {
	definition := timelineDefinition()
	definition.Fixed.RandomProfiles = map[string]randomness.Profile{
		"old": {
			Kind:  randomness.KindConstant,
			Unit:  randomness.UnitNanoseconds,
			Value: scenarioRuntimeValue("10.9"),
		},
		"new": {
			Kind:  randomness.KindConstant,
			Unit:  randomness.UnitNanoseconds,
			Value: scenarioRuntimeValue("3.9"),
		},
	}

	initial := definition.States["0"]
	initial.Resources.Backends[0].Host = scenariomodels.HostConfig{PacketProcessingTimeProfile: scenarioRuntimeValue("old")}
	definition.States["0"] = initial
	next := timelineDefinition().States["0"]
	next.Resources.Backends[0].Host = scenariomodels.HostConfig{PacketProcessingTimeProfile: scenarioRuntimeValue("new")}
	definition.States["5"] = next
	world := newTimelineWorld(t, definition)

	var completed []time.Duration
	for range 2 {
		world.lb.GetServers()[0].HandlePacketIf(
			&packetmodel.Packet{Key: &packetmodel.ClientKey{Protocol: packetmodel.TCP}},
			func() bool {
				completed = append(completed, world.Now())
				return false
			},
		)
	}
	if err := world.Advance(context.Background(), 20); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(completed, []time.Duration{10, 13}) {
		t.Fatalf("timeline changed active work or failed to bind the new profile: %v", completed)
	}
}

// A backend born at 5 ns can immediately start its prepared 2-ns CPU service.
func TestCPUProfilePreparesFutureBackendBeforeBirth(t *testing.T) {
	definition := timelineDefinition()
	definition.Fixed.RandomProfiles = map[string]randomness.Profile{
		"cpu": {
			Kind:  randomness.KindConstant,
			Unit:  randomness.UnitNanoseconds,
			Value: scenarioRuntimeValue("2"),
		},
	}

	next := definition.States["0"]
	next.Resources.Backends[0].Host = scenariomodels.HostConfig{PacketProcessingTimeProfile: scenarioRuntimeValue("cpu")}
	definition.States["5"] = next
	initial := timelineDefinition().States["0"]
	initial.Resources.Backends = nil
	definition.States["0"] = initial
	world := newTimelineWorld(t, definition)

	var finished time.Duration
	eventtest.At(world, 5, func() {
		world.lb.GetServers()[0].HandlePacketIf(
			&packetmodel.Packet{Key: &packetmodel.ClientKey{Protocol: packetmodel.TCP}},
			func() bool {
				finished = world.Now()
				return false
			},
		)
	})
	if err := world.Advance(context.Background(), 10); err != nil {
		t.Fatal(err)
	}

	if finished != 7 {
		t.Fatalf("future CPU binding was not ready at birth: %v", finished)
	}
}

// Two worlds reuse prepared observations without sharing RNG state or source slices.
func TestCompiledCPUProfileCanServeIndependentWorlds(t *testing.T) {
	definition := timelineDefinition()
	definition.Fixed.RandomProfiles = map[string]randomness.Profile{
		"cpu": {
			Kind:         randomness.KindEmpirical,
			Unit:         randomness.UnitNanoseconds,
			Observations: []string{"2", "5", "9"},
		},
	}

	initial := definition.States["0"]
	initial.Resources.Backends[0].Host = scenariomodels.HostConfig{PacketProcessingTimeProfile: scenarioRuntimeValue("cpu")}
	definition.States["0"] = initial
	plan, err := scenario.Compile(definition)
	if err != nil {
		t.Fatal(err)
	}

	// Editing the source after compilation must not alter either world's samples.
	for i := range definition.Fixed.RandomProfiles["cpu"].Observations {
		definition.Fixed.RandomProfiles["cpu"].Observations[i] = "1000"
	}

	var results [2][]time.Duration
	for i := range results {
		world, err := NewTimeline(plan)
		if err != nil {
			t.Fatal(err)
		}
		for range 8 {
			world.lb.GetServers()[0].HandlePacketIf(
				&packetmodel.Packet{Key: &packetmodel.ClientKey{Protocol: packetmodel.TCP}},
				func() bool {
					results[i] = append(results[i], world.Now())
					return false
				},
			)
		}
		if err := world.Advance(context.Background(), 100); err != nil {
			t.Fatal(err)
		}
	}

	if len(results[0]) != 8 || !reflect.DeepEqual(results[0], results[1]) {
		t.Fatalf("compiled sampler retained mutable inputs or shared random state across worlds: %v", results)
	}
}
