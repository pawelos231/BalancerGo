package controlplane_test

import (
	"math"
	"testing"
	"time"

	"load-balancer/internal/control-plane"
	measurements "load-balancer/internal/control-plane/measurements"
)

// Each independent pressure source competes by maximum; unknown ratios never become zero samples.
func TestLoadPressureUsesKnownRatiosAndClampsQueueShrink(t *testing.T) {
	for _, example := range []struct {
		name   string
		report measurements.Report
		want   float64
		known  bool
	}{
		{"CPU window", measurements.Report{HasCPUUtilization: true, CPUUtilization: 0.9}, 0.9, true},
		{"weighted CPU queue", measurements.Report{HasQueueOccupancy: true, QueueOccupancy: 0.75}, 0.75, true},
		{"return queue point", measurements.Report{ReturnQueuedPackets: 3, ReturnQueueCapacity: 4}, 0.75, true},
		{"CPU rejection", measurements.Report{OfferedPackets: 4, CPUQueueDroppedPackets: 3}, 0.75, true},
		{"return rejection", measurements.Report{ReturnOfferedPackets: 4, ReturnQueueDroppedPackets: 3}, 0.75, true},
		{"queue shrink", measurements.Report{HasQueueOccupancy: true, QueueOccupancy: 1.5}, 1, true},
		{"CPU measured idle", measurements.Report{HasCPUUtilization: true}, 0, true},
		{"measured no rejection", measurements.Report{ReturnOfferedPackets: 4}, 0, true},
		{"unknown CPU queue", measurements.Report{CPUQueueCapacity: 0, QueueFullTime: time.Second}, 0, false},
		{"unknown return queue", measurements.Report{ReturnQueuedPackets: 3, ReturnQueueCapacity: 0}, 0, false},
		{"no measurements", measurements.Report{}, 0, false},
	} {
		t.Run(example.name, func(t *testing.T) {
			before := example.report
			if got, known := controlplane.LoadPressure(example.report); got != example.want || known != example.known {
				t.Fatalf("pressure = %g known=%v, want %g known=%v", got, known, example.want, example.known)
			}
			if example.report != before {
				t.Fatal("clamping pressure rewrote the raw report")
			}
		})
	}
	combined := measurements.Report{
		HasCPUUtilization: true, CPUUtilization: 0.2, HasQueueOccupancy: true, QueueOccupancy: 0.4,
		ReturnQueuedPackets: 1, ReturnQueueCapacity: 2, OfferedPackets: 4, CPUQueueDroppedPackets: 3,
	}
	if pressure, known := controlplane.LoadPressure(combined); !known || pressure != 0.75 {
		t.Fatal("pressure did not select the largest known ratio")
	}
}

func loadPolicy(t *testing.T) controlplane.Policy {
	t.Helper()
	config := controlplane.DefaultLoadThresholdConfig()
	config.HighSamples, config.LowSamples = 2, 2
	policy, requirements, err := controlplane.New(controlplane.PolicyConfig{Name: "load-threshold", LoadThreshold: &config})
	if err != nil || requirements.LatencyProbes || !requirements.ResourceReports {
		t.Fatalf("load policy selected another source: %+v, %v", requirements, err)
	}
	config.HighSamples = 99 // The factory must retain a detached configuration value.
	return policy
}

func resourceSample(backend *controlplane.Backend, pressure float64) {
	backend.ResourceReportFresh = true
	backend.ResourceReport.HasReport = true
	backend.ResourceReport.Report.Sequence++
	backend.ResourceReport.Report.HasCPUUtilization = true
	backend.ResourceReport.Report.CPUUtilization = pressure
}

// The shared threshold step applies load boundaries and hysteresis once per report sequence.
func TestLoadThresholdConsumesFreshReportsOnceAndKeepsTheRegimeInBand(t *testing.T) {
	policy := loadPolicy(t)
	backend := policyBackend("a", 1)
	for index, step := range []struct{ pressure, want float64 }{
		{0.8, 1}, {0.6, 1}, {0.8, 1}, {0.9, 0.25}, {0.6, 0.25}, {0.5, 0.25}, {0, 1},
	} {
		resourceSample(&backend, step.pressure)
		got := decidePolicy(policy, backend)
		if len(got) != 1 || got[0].Weight != step.want {
			t.Fatalf("report %d proposed %+v, want %g", index+1, got, step.want)
		}
		backend.ProposedWeight = step.want
		if got := decidePolicy(policy, backend); len(got) != 0 {
			t.Fatal("an unchanged report advanced load hysteresis twice")
		}
	}
	backend.ResourceReport.Report.Sequence--
	if got := decidePolicy(policy, backend); len(got) != 0 {
		t.Fatal("an older report advanced the consumed sequence")
	}
}

// Missing, stale and wholly unknown reports leave their sample token available for later valid use.
func TestLoadThresholdIgnoresUnavailableReportsAndOtherBackendsReceipts(t *testing.T) {
	policy := loadPolicy(t)
	a, b := policyBackend("a", 1), policyBackend("b", 1)
	if got := decidePolicy(policy, a, b); len(got) != 0 {
		t.Fatal("probe observations were used instead of a delivered resource report")
	}
	resourceSample(&a, 0.8)
	decidePolicy(policy, a, b)
	resourceSample(&b, 0.8)
	if got := decidePolicy(policy, a, b); len(got) != 1 || got[0].BackendID != "b" || got[0].Weight != 1 {
		t.Fatal("another backend's receipt advanced A's cached report")
	}
	resourceSample(&a, 0.8)
	a.ResourceReportFresh = false
	if got := decidePolicy(policy, a, b); len(got) != 0 {
		t.Fatal("a stale load report produced a proposal")
	}
	a.ResourceReportFresh = true
	a.ResourceReport.Report.HasCPUUtilization = false
	if got := decidePolicy(policy, a, b); len(got) != 0 {
		t.Fatal("unknown pressure was consumed as measured zero")
	}
	a.ResourceReport.Report.HasCPUUtilization = true
	if got := decidePolicy(policy, a, b); len(got) != 1 || got[0].Weight != 0.25 {
		t.Fatal("stale or unknown data consumed the next valid high report")
	}
}

// A coalesced base revision resets hysteresis even when stale data hides the intermediate value.
func TestLoadThresholdResetsBaseAndLifetimesWithoutReplayingCachedReports(t *testing.T) {
	policy := loadPolicy(t)
	backend := policyBackend("a", 1)
	for range 2 {
		resourceSample(&backend, 0.8)
		decidePolicy(policy, backend)
	}
	backend.BaseRevision = 2
	backend.ProposedWeight = 1
	backend.ResourceReportFresh = false
	decidePolicy(policy, backend)
	backend.ResourceReportFresh = true
	if got := decidePolicy(policy, backend); len(got) != 0 {
		t.Fatal("base reset replayed a consumed report")
	}
	resourceSample(&backend, 0.6)
	if got := decidePolicy(policy, backend); len(got) != 1 || got[0].Weight != 1 {
		t.Fatal("base revision retained the obsolete reduced regime")
	}
	resourceSample(&backend, 0.8)
	decidePolicy(policy, backend)
	backend.NodeLifetime++
	backend.ResourceReport.Report.Sequence = 1
	if got := decidePolicy(policy, backend); len(got) != 1 || got[0].Weight != 1 {
		t.Fatal("replacement lifetime inherited its old report sequence or high streak")
	}
	decidePolicy(policy)
	if got := decidePolicy(policy, backend); len(got) != 1 || got[0].Weight != 1 {
		t.Fatal("removed membership retained controller state")
	}
	backend.BaseWeight, backend.ProposedWeight = 0, 0
	resourceSample(&backend, 0.8)
	decidePolicy(policy, backend)
	resourceSample(&backend, 0.8)
	if got := decidePolicy(policy, backend); len(got) != 1 || got[0].Weight != 0 {
		t.Fatal("load reduction enabled a zero base")
	}
}

// The typed factory rejects invalid settings and parameter blocks belonging to another policy.
func TestLoadThresholdFactoryValidatesConcreteSelectedParameters(t *testing.T) {
	config := controlplane.DefaultLoadThresholdConfig()
	config.High = math.NaN()
	if _, _, err := controlplane.New(controlplane.PolicyConfig{Name: "load-threshold", LoadThreshold: &config}); err == nil {
		t.Fatal("nonfinite pressure boundary constructed a load controller")
	}
	config = controlplane.DefaultLoadThresholdConfig()
	for _, name := range []string{"static", "latency-threshold"} {
		if _, _, err := controlplane.New(controlplane.PolicyConfig{Name: name, LoadThreshold: &config}); err == nil {
			t.Fatalf("%s silently accepted load-specific settings", name)
		}
	}
}
