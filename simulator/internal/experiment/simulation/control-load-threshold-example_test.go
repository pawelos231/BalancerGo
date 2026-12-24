package simulation

import (
	"testing"
	"time"

	"load-balancer/internal/control-plane"
	measurements "load-balancer/internal/control-plane/measurements"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
)

// Delivered pressure reduces steering while every resolved probe remains healthy.
func TestLoadThresholdLibraryExampleUsesDeliveredCPUReports(t *testing.T) {
	world := newTimelineWorld(t, controlPlaneExample(t, "control-load-threshold"))
	if world.resourceReports == nil || !world.controlPlane.requirements.ResourceReports ||
		world.controlPlane.requirements.LatencyProbes || world.fixed.ControlPlane.ReportInterval != 500*time.Millisecond {
		t.Fatal("load policy did not enable only its requested native reporting path")
	}
	world.lb.SetProbeObserver(func(id string, probe measurements.ProbeObservation) {
		if !probe.ObservedHealthy || probe.TimeoutCount != 0 {
			t.Fatalf("load example recorded unhealthy or timed-out probes on %s: %+v", id, probe)
		}
	})
	for _, phase := range []struct {
		at       time.Duration
		proposed float64
		first    int
		end      int
		routes   [2]int
	}{
		{4 * time.Second, 1, 0, 200, [2]int{100, 100}},
		{7 * time.Second, 0.25, 0, 0, [2]int{}},
		{12 * time.Second, 0.25, 0, 0, [2]int{}},
		{14 * time.Second, 0.25, 400, 700, [2]int{240, 60}},
		{17 * time.Second, 1, 0, 0, [2]int{}},
		{20 * time.Second, 1, 900, 1000, [2]int{50, 50}},
	} {
		advanceTimelinePolicy(t, world, phase.at)
		backend := healthExampleBackend(t, world, "api-1")
		report := backend.ResourceReport
		if backend.BaseWeight != 1 || backend.ProposedWeight != phase.proposed || backend.AppliedWeight != phase.proposed ||
			!backend.State.Active || !backend.Probe.ObservedHealthy || !report.HasReport ||
			report.DeliveredAt-report.Report.MeasuredAt < time.Millisecond {
			t.Fatalf("weight stages, observed health or delivered report changed at %s: %+v", phase.at, backend)
		}
		pressure, known := controlplane.LoadPressure(report.Report)
		if !known || (phase.at == 7*time.Second && pressure < 0.8) ||
			(phase.at == 12*time.Second && (pressure <= 0.2 || pressure >= 0.8)) ||
			(phase.at == 17*time.Second && pressure > 0.2) {
			t.Fatalf("delivered pressure did not explain the hysteresis regime at %s: %g", phase.at, pressure)
		}
		if phase.end > 0 {
			if got := controlExampleRoutes(t, world, phase.first, phase.end); got != phase.routes {
				t.Fatalf("new mappings at %s = %v, want %v", phase.at, got, phase.routes)
			}
		}
		if selected, err := world.lb.Route(world.clients[1].Client); err != nil || selected.ID != "api-1" {
			t.Fatal("load steering moved an earlier B mapping")
		}
	}
	advanceTimelinePolicy(t, world, world.EndTime())
	balancerCPU := world.lb.HostStats()
	if world.completedStreams != 1000 || world.createdClients != 1000 || balancerCPU.QueueDroppedPackets != 0 ||
		balancerCPU.BusyTime >= balancerCPU.AvailableCoreTime/10 {
		t.Fatal("complete workload lost progress or introduced a shared LB CPU bottleneck")
	}
	t.Logf("completed %d/%d; mappings A/B=%v", world.completedStreams, world.createdClients,
		controlExampleRoutes(t, world, 0, world.createdClients))
}

// Collection and transport cannot affect weights until report receipt and decision CPU both complete.
func TestLoadThresholdWaitsForDeliveredReportsWithoutProbeRTT(t *testing.T) {
	definition := resourceReportDefinition(10*time.Millisecond, time.Millisecond)
	definition.Fixed.ControlPlane = &scenariomodels.ControlPlaneConfig{
		Policy: scenarioRuntimeValue("load-threshold"), ReportInterval: scenarioRuntimeValue(20 * time.Millisecond),
		LoadThreshold: &scenariomodels.LoadThresholdConfig{
			High: scenarioRuntimeValue(0.1), Low: scenarioRuntimeValue(0.05), HighSamples: scenarioRuntimeValue(1),
		},
	}
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.LoadBalancer.Algorithm = "weightedRoundRobin"
	})
	world := newTimelineWorld(t, definition)
	advanceTimelinePolicy(t, world, 35*time.Millisecond)
	backend := readWorld(world).Backends[0]
	if backend.State.Host.ProcessedPackets != 1 || backend.ResourceReport.HasReport || backend.ProposedWeight != 1 {
		t.Fatal("load policy read completed backend CPU work before its report arrived")
	}
	advanceTimelinePolicy(t, world, 39*time.Millisecond)
	backend = readWorld(world).Backends[0]
	if !backend.ResourceReport.HasReport || backend.ResourceReport.Report.MeasuredAt != 30*time.Millisecond ||
		backend.ResourceReport.DeliveredAt != 39*time.Millisecond || backend.ProposedWeight != 1 {
		t.Fatal("report skipped collection, two 256-byte hops or LB receipt CPU")
	}
	advanceTimelinePolicy(t, world, 40*time.Millisecond)
	backend = readWorld(world).Backends[0]
	if backend.ProposedWeight != 0.25 || backend.Probe.HasResponse ||
		world.lb.HostStats().BusyTime != 2*time.Millisecond {
		t.Fatal("load proposal skipped decision CPU or incorrectly required a probe RTT")
	}
}
