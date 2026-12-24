package simulation

import (
	"testing"
	"time"

	"load-balancer/internal/control-plane"
	measurements "load-balancer/internal/control-plane/measurements"
)

// Delivered pressure gradually corrects steering while native health remains available.
func TestLoadFeedbackLibraryExampleGraduallyCorrectsPressure(t *testing.T) {
	world := newTimelineWorld(t, controlPlaneExample(t, "control-load-feedback"))
	if world.resourceReports == nil || !world.controlPlane.requirements.ResourceReports ||
		world.controlPlane.requirements.LatencyProbes || world.fixed.ControlPlane.ReportInterval != 500*time.Millisecond {
		t.Fatal("load feedback did not enable its report-only source at the configured cadence")
	}
	world.lb.SetProbeObserver(func(id string, probe measurements.ProbeObservation) {
		if !probe.ObservedHealthy || probe.TimeoutCount != 0 {
			t.Fatalf("load feedback example recorded unhealthy or timed-out probes on %s: %+v", id, probe)
		}
	})
	previous := 1.0
	for _, phase := range []struct {
		at       time.Duration
		minimum  float64
		maximum  float64
		declines bool
	}{
		{4 * time.Second, 1, 1, false},
		{6 * time.Second, 0.9, 0.99, true},
		{8 * time.Second, 0.65, 0.85, true},
		{10 * time.Second, 0.5, 0.65, true},
		{12 * time.Second, 0.4, 0.55, true},
		{14 * time.Second, 0.35, 0.5, true},
		{16 * time.Second, 0.45, 0.65, false},
		{18 * time.Second, 0.75, 0.9, false},
		{20 * time.Second, 0.9, 1, false},
		{24 * time.Second, 0.97, 1, false},
		{30 * time.Second, 0.99, 1, false},
	} {
		advanceTimelinePolicy(t, world, phase.at)
		backend := healthExampleBackend(t, world, "api-1")
		if backend.ProposedWeight < phase.minimum || backend.ProposedWeight > phase.maximum ||
			(phase.declines && backend.ProposedWeight >= previous) ||
			(!phase.declines && phase.at > 4*time.Second && backend.ProposedWeight <= previous) ||
			(phase.at > 15*time.Second && backend.ProposedWeight == 1) {
			t.Fatalf("pressure correction was not gradual at %s: previous=%g current=%g",
				phase.at, previous, backend.ProposedWeight)
		}
		pressure, known := controlplane.LoadPressure(backend.ResourceReport.Report)
		if !known || (phase.at == 10*time.Second && pressure < 0.9) ||
			(phase.at == 14*time.Second && (pressure < 0.55 || pressure > 0.85)) ||
			(phase.at == 18*time.Second && pressure > 0.05) {
			t.Fatalf("delivered pressure did not explain correction and recovery at %s: %g", phase.at, pressure)
		}
		world.VisitBackends(func(backend BackendObservation) {
			report := backend.ResourceReport
			if backend.BaseWeight != 1 || backend.ProposedWeight != backend.AppliedWeight || !backend.State.Active ||
				!backend.Probe.ObservedHealthy || !report.HasReport || report.DeliveredAt <= report.Report.MeasuredAt ||
				(backend.State.ID == "api-0" && backend.ProposedWeight != 1) {
				t.Fatalf("weight stages, health or delivered source changed at %s: %+v", phase.at, backend)
			}
		})
		if selected, err := world.lb.Route(world.clients[1].Client); err != nil || selected.ID != "api-1" {
			t.Fatal("load feedback moved an earlier B mapping")
		}
		t.Logf("at=%s B-proposal=%.6f delivered-pressure=%.6f", phase.at, backend.ProposedWeight, pressure)
		previous = backend.ProposedWeight
	}
	balancerCPU := world.lb.HostStats()
	if world.completedStreams != 1000 || world.createdClients != 1000 || balancerCPU.QueueDroppedPackets != 0 ||
		balancerCPU.BusyTime >= balancerCPU.AvailableCoreTime/10 ||
		controlExampleRoutes(t, world, 0, 1000) != [2]int{582, 418} ||
		controlExampleRoutes(t, world, 400, 700) != [2]int{197, 103} ||
		controlExampleRoutes(t, world, 900, 1000) != [2]int{53, 47} {
		t.Fatal("complete feedback workload lost progress, mapping shares or spare shared LB capacity")
	}
	t.Log("completed 1000 streams; final mappings A/B = 582/418")
}
