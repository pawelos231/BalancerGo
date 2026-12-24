package simulation

import (
	"testing"
	"time"

	scenariomodels "load-balancer/internal/experiment/scenario/models"
)

// Probe RTT changes steering while both physical and observed health remain available.
func TestLatencyThresholdLibraryExampleRespondsToPhysicalProbeLatency(t *testing.T) {
	definition := controlPlaneExample(t, "control-latency-threshold")
	world := newTimelineWorld(t, definition)
	if world.fixed.ControlPlane.Policy != "latency-threshold" || world.resourceReports != nil ||
		!world.controlPlane.requirements.LatencyProbes || world.controlPlane.requirements.ResourceReports {
		t.Fatal("latency example selected another policy or paid for resource collection")
	}
	for _, phase := range []struct {
		at        time.Duration
		proposedB float64
		slow      bool
		first     int
		end       int
		routes    [2]int
	}{
		{4 * time.Second, 1, false, 0, 40, [2]int{20, 20}},
		{8 * time.Second, 0.25, true, 0, 0, [2]int{}},
		{14 * time.Second, 0.25, true, 80, 140, [2]int{48, 12}},
		{18 * time.Second, 1, false, 0, 0, [2]int{}},
		{24 * time.Second, 1, false, 180, 240, [2]int{30, 30}},
	} {
		advanceTimelinePolicy(t, world, phase.at)
		world.VisitBackends(func(backend BackendObservation) {
			control, _ := world.controlBackend(backend.State.ID)
			proposed := 1.0
			if backend.State.ID == "api-1" {
				proposed = phase.proposedB
				response := control.LatencyProbe.LastResponseTime
				if (phase.slow && response < 50*time.Millisecond) || (!phase.slow && response >= 10*time.Millisecond) {
					t.Fatalf("physical probe RTT did not explain the proposal at %s: %s", phase.at, response)
				}
			}
			if backend.BaseWeight != 1 || backend.ProposedWeight != proposed || backend.AppliedWeight != proposed ||
				!backend.State.Active || !backend.Probe.ObservedHealthy || backend.Probe.TimeoutCount != 0 ||
				!control.LatencyProbe.LastResultSucceeded || control.LatencyProbe.TimeoutCount != 0 || backend.ResourceReport.HasReport {
				t.Fatalf("latency steering was hidden by health or used another source at %s: %+v", phase.at, backend)
			}
		})
		if phase.end > 0 {
			if got := controlExampleRoutes(t, world, phase.first, phase.end); got != phase.routes {
				t.Fatalf("new mappings at %s = %v, want %v", phase.at, got, phase.routes)
			}
		}
		// Equal initial bases map the second client to B; lowering its proposal must not move it.
		if selected, err := world.lb.Route(world.clients[1].Client); err != nil || selected.ID != "api-1" {
			t.Fatal("a latency decision moved an existing TCP mapping")
		}
	}
	advanceTimelinePolicy(t, world, world.EndTime())
	if world.createdClients != 300 || world.completedStreams != 300 || world.resourceReports != nil {
		t.Fatal("the complete latency example lost arrivals, payload completion or its probe-only source")
	}
	t.Logf("completed %d streams; final mappings A/B = %v", world.completedStreams,
		controlExampleRoutes(t, world, 0, 300))
}

// Frequent clock ticks consume only the latest new result, rather than manufacturing high samples.
func TestLatencyThresholdPeriodicDecisionsConsumeEachProbeOutcomeOnce(t *testing.T) {
	definition := probeNetworkDefinition()
	definition.Fixed.ControlPlane = &scenariomodels.ControlPlaneConfig{
		Policy: scenarioRuntimeValue("latency-threshold"), DecisionInterval: scenarioRuntimeValue(time.Millisecond),
		ReportInterval: scenarioRuntimeValue(30 * time.Millisecond),
		LatencyThreshold: &scenariomodels.LatencyThresholdConfig{
			High: scenarioRuntimeValue(time.Millisecond), Low: scenarioRuntimeValue(500 * time.Microsecond),
		},
	}
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.LoadBalancer.Algorithm = "weightedRoundRobin"
	})
	world := newTimelineWorld(t, definition)
	advanceTimelinePolicy(t, world, 92*time.Millisecond)
	backend := readWorld(world).Backends[0]
	if world.controlObservation().Backends[0].LatencyProbe.ReplyCount != 2 || backend.ProposedWeight != 1 || !backend.Probe.ObservedHealthy {
		t.Fatal("periodic decisions counted the same high RTT more than once")
	}
	// The independent health probe takes the first shared-link slot at 90 ms;
	// the control reply arrives at 94 ms and the next periodic decision reads it.
	advanceTimelinePolicy(t, world, 95*time.Millisecond)
	backend = readWorld(world).Backends[0]
	if world.controlObservation().Backends[0].LatencyProbe.ReplyCount != 3 || backend.ProposedWeight != 0.25 || !backend.Probe.ObservedHealthy {
		t.Fatalf("three distinct high outcomes did not reduce the healthy backend's proposal: %+v, proposed=%g", world.controlObservation().Backends[0].LatencyProbe, backend.ProposedWeight)
	}
}

// Metadata preserves a restriction; a numeric base edit resets it without replaying the old probe.
func TestLatencyThresholdTimelineDistinguishesBaseValuesFromDeclarationMetadata(t *testing.T) {
	definition := probeNetworkDefinition()
	definition.Fixed.ControlPlane = &scenariomodels.ControlPlaneConfig{
		Policy:         scenarioRuntimeValue("latency-threshold"),
		ReportInterval: scenarioRuntimeValue(30 * time.Millisecond),
		LatencyThreshold: &scenariomodels.LatencyThresholdConfig{
			High: scenarioRuntimeValue(time.Millisecond), Low: scenarioRuntimeValue(500 * time.Microsecond),
			HighSamples: scenarioRuntimeValue(1),
		},
	}
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.LoadBalancer.Algorithm = "weightedRoundRobin"
	})
	metadata := definition.States["0"]
	metadata.Resources.Backends = append([]scenariomodels.BackendStateConfig(nil), metadata.Resources.Backends...)
	metadata.Resources.Backends[0].Weight = scenarioRuntimeValue(1.0)
	definition.States["40000000"] = metadata
	changed := metadata
	changed.Resources.Backends = append([]scenariomodels.BackendStateConfig(nil), metadata.Resources.Backends...)
	changed.Resources.Backends[0].Weight = scenarioRuntimeValue(0.5)
	definition.States["50000000"] = changed
	world := newTimelineWorld(t, definition)
	for _, phase := range []struct {
		at       time.Duration
		base     float64
		proposed float64
		revision uint64
	}{
		{34 * time.Millisecond, 1, 0.25, 0},
		{41 * time.Millisecond, 1, 0.25, 0},
		{51 * time.Millisecond, 0.5, 0.5, 1},
		{64 * time.Millisecond, 0.5, 0.125, 1},
	} {
		advanceTimelinePolicy(t, world, phase.at)
		backend := readWorld(world).Backends[0]
		if backend.BaseWeight != phase.base || backend.ProposedWeight != phase.proposed ||
			world.controlObservation().Backends[0].BaseRevision != phase.revision {
			t.Fatalf("metadata/base update replayed an old sample at %s: %+v", phase.at, backend)
		}
	}
}

// Two numeric edits behind one CPU job must reset the regime even when its final base is unchanged.
func TestLatencyThresholdCoalescedBaseRoundTripResetsTheConsumedRegime(t *testing.T) {
	definition := probeNetworkDefinition()
	definition.Fixed.Execution.Duration = time.Second
	definition.Fixed.HealthChecks.Interval = scenarioRuntimeValue(100 * time.Millisecond)
	definition.Fixed.HealthChecks.Timeout = scenarioRuntimeValue(80 * time.Millisecond)
	definition.Fixed.ControlPlane = &scenariomodels.ControlPlaneConfig{
		Policy:         scenarioRuntimeValue("latency-threshold"),
		ReportInterval: scenarioRuntimeValue(100 * time.Millisecond),
		LatencyThreshold: &scenariomodels.LatencyThresholdConfig{
			High: scenarioRuntimeValue(20 * time.Millisecond), Low: scenarioRuntimeValue(10 * time.Millisecond),
			HighSamples: scenarioRuntimeValue(2),
		},
	}
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.LoadBalancer.Algorithm = "weightedRoundRobin"
		state.Resources.Backends[0].Network.ToLoadBalancer.PacketTravelTime = scenarioRuntimeValue(25 * time.Millisecond)
		state.Resources.Backends[0].Network.FromLoadBalancer.PacketTravelTime = scenarioRuntimeValue(25 * time.Millisecond)
	})
	initial := definition.States["0"]
	for _, change := range []struct {
		at   string
		cost time.Duration
		base float64
	}{
		{"270000000", 20 * time.Millisecond, 1},
		{"275000000", 20 * time.Millisecond, 0.5},
		{"280000000", 20 * time.Millisecond, 1},
		{"285000000", 0, 1},
	} {
		next := initial
		next.Resources.LoadBalancer.Host = hostTestConfig(change.cost)
		next.Resources.Backends = append([]scenariomodels.BackendStateConfig(nil), initial.Resources.Backends...)
		next.Resources.Backends[0].Weight = scenarioRuntimeValue(change.base)
		definition.States[change.at] = next
	}
	world := newTimelineWorld(t, definition)
	advanceTimelinePolicy(t, world, 260*time.Millisecond)
	if readWorld(world).Backends[0].ProposedWeight != 0.25 {
		t.Fatal("fixture did not establish a reduced regime before the coalesced edits")
	}
	advanceTimelinePolicy(t, world, 281*time.Millisecond)
	if !world.controlPlane.pending || world.lb.HostStats().BusyCores != 1 ||
		world.controlObservation().Backends[0].BaseRevision != 2 {
		t.Fatal("both numeric edits did not occur behind the same pending CPU decision")
	}
	for _, phase := range []struct {
		at       time.Duration
		proposed float64
	}{
		{291 * time.Millisecond, 1},
		{354 * time.Millisecond, 1},
		{454 * time.Millisecond, 0.25},
	} {
		advanceTimelinePolicy(t, world, phase.at)
		backend := readWorld(world).Backends[0]
		if backend.ProposedWeight != phase.proposed || !backend.Probe.ObservedHealthy {
			t.Fatalf("coalesced reset skipped the new consecutive-sample streak at %s: %+v", phase.at, backend)
		}
	}
}
