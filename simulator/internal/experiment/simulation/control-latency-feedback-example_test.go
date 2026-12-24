package simulation

import (
	"testing"
	"time"
)

// Native RTT smoothly reduces and restores a reference score without health exclusion.
func TestLatencyFeedbackLibraryExampleGraduallyChangesProposals(t *testing.T) {
	world := newTimelineWorld(t, controlPlaneExample(t, "control-latency-feedback"))
	if world.resourceReports != nil || !world.controlPlane.requirements.LatencyProbes ||
		world.controlPlane.requirements.ResourceReports {
		t.Fatal("latency feedback selected resources other than native probe observations")
	}
	previous := 1.0
	for _, phase := range []struct {
		at       time.Duration
		minimum  float64
		maximum  float64
		declines bool
	}{
		{4 * time.Second, 1, 1, false},
		{6 * time.Second, 0.8, 0.9, true},
		{8 * time.Second, 0.5, 0.7, true},
		{14 * time.Second, 0.25, 0.4, true},
		{16 * time.Second, 0.4, 0.7, false},
		{24 * time.Second, 0.8, 1, false},
		{30 * time.Second, 0.95, 1, false},
	} {
		advanceTimelinePolicy(t, world, phase.at)
		backend := healthExampleBackend(t, world, "api-1")
		if backend.ProposedWeight < phase.minimum || backend.ProposedWeight > phase.maximum ||
			(phase.declines && backend.ProposedWeight >= previous) ||
			(!phase.declines && phase.at > 4*time.Second && backend.ProposedWeight <= previous) ||
			(phase.at > 15*time.Second && backend.ProposedWeight == 1) {
			t.Fatalf("latency score did not change gradually at %s: previous=%g current=%g",
				phase.at, previous, backend.ProposedWeight)
		}
		world.VisitBackends(func(backend BackendObservation) {
			control, _ := world.controlBackend(backend.State.ID)
			if backend.BaseWeight != 1 || backend.ProposedWeight != backend.AppliedWeight ||
				!backend.State.Active || !backend.Probe.ObservedHealthy || backend.Probe.TimeoutCount != 0 ||
				!control.LatencyProbe.LastResultSucceeded || control.LatencyProbe.TimeoutCount != 0 ||
				backend.ResourceReport.HasReport || (backend.State.ID == "api-0" && backend.ProposedWeight != 1) {
				t.Fatalf("feedback stages, source or health changed at %s: %+v", phase.at, backend)
			}
		})
		if selected, err := world.lb.Route(world.clients[1].Client); err != nil || selected.ID != "api-1" {
			t.Fatal("a gradual proposal change moved an earlier B mapping")
		}
		control, _ := world.controlBackend(backend.State.ID)
		t.Logf("at=%s B-proposal=%.6f probeRTT=%s", phase.at, backend.ProposedWeight, control.LatencyProbe.LastResponseTime)
		previous = backend.ProposedWeight
	}
	if world.createdClients != 300 || world.completedStreams != 300 {
		t.Fatal("the complete canonical feedback workload lost arrivals or transfer completion")
	}
	if controlExampleRoutes(t, world, 0, 300) != [2]int{176, 124} ||
		controlExampleRoutes(t, world, 80, 140) != [2]int{42, 18} ||
		controlExampleRoutes(t, world, 180, 240) != [2]int{33, 27} {
		t.Fatal("the verified canonical mapping windows changed")
	}
	t.Log("completed 300 streams; final mappings A/B = 176/124")
}
