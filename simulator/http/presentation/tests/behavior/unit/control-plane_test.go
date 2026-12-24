package presentation_test

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"
	"time"

	"load-balancer/http/contract"
	"load-balancer/http/presentation"
	"load-balancer/internal/control-plane"
	measurements "load-balancer/internal/control-plane/measurements"
	"load-balancer/internal/test-support"
)

// Exact counters and optional measured zeros survive mapping without sharing native storage.
func TestControlDiagnosticsPreserveExactValuesAndDetachPointers(t *testing.T) {
	native := controlplane.Diagnostics{
		Summary: controlplane.Summary{
			Policy: "load-feedback", DecisionClock: "virtual", ReportInterval: time.Second,
			CompletedDecisions: math.MaxUint64, HasRead: true,
		},
		History: controlplane.History{Capacity: 256, DroppedRecordCount: math.MaxUint64, Records: []controlplane.Record{{
			Sequence: math.MaxUint64, ConfigurationRevision: math.MaxUint64, HasBackend: true,
			BackendID: "one", NodeLifetime: math.MaxUint64, BaseRevision: math.MaxUint64,
			BaseWeight: 1, ProposedWeight: 0.5, AppliedWeight: 0, Reason: controlplane.ReasonLoadFeedback,
		}}},
		Backend: &controlplane.Backend{
			ID: "one", NodeLifetime: math.MaxUint64, BaseRevision: math.MaxUint64,
			BaseWeight: 1, ProposedWeight: 0.5,
			Probe: measurements.ProbeObservation{
				ObservedHealthy: true, AttemptCount: 1, ReplyCount: 1, HasResponse: true, LastResultSucceeded: true,
			},
			ResourceReport: measurements.Observation{HasReport: true, DeliveredAt: 2 * time.Second, Report: measurements.Report{
				Sequence: math.MaxUint64, MeasuredAt: time.Second, HasCPUUtilization: true,
				HasQueueOccupancy: true, QueueOccupancy: 2, ReturnQueueCapacity: 1, ReturnQueuedPackets: 3,
				OfferedPackets: 4, CPUQueueDroppedPackets: 1, ReturnOfferedPackets: 2, ReturnQueueDroppedPackets: 1,
			}},
		},
	}
	mapped := presentation.BuildControlDiagnostics(native, 3*time.Second)
	const largest = "18446744073709551615"
	record, backend := mapped.History.Records[0], mapped.Backend
	if mapped.Summary.CompletedDecisions != largest || mapped.History.DroppedRecordCount != largest ||
		record.Sequence != largest || record.ConfigurationRevision != largest || *record.NodeLifetime != largest ||
		*record.BaseRevision != largest || backend.NodeLifetime != largest || backend.BaseRevision != largest {
		t.Fatal("public diagnostic counters lost exact decimal representations")
	}
	if mapped.Summary.LastReadAtSeconds == nil || *mapped.Summary.LastReadAtSeconds != 0 ||
		mapped.Summary.LastApplyAtSeconds != nil || backend.Probe.LastResponseTimeSeconds == nil ||
		*backend.Probe.LastResponseTimeSeconds != 0 || *backend.Probe.AgeSeconds != 3 {
		t.Fatal("unknown timing and measured zero were conflated")
	}
	report := backend.Report
	if *report.CPUUtilization != 0 || *report.CPUQueueOccupancy != 2 || *report.ReturnQueueOccupancy != 3 ||
		*report.LoadPressure != 1 || *report.CPUQueueRejectionFraction != 0.25 ||
		*report.ReturnQueueRejectionFraction != 0.5 || *report.AgeSeconds != 2 || report.Fresh {
		t.Fatalf("cached load ratios, clamped pressure or age changed: %+v", report)
	}
	*record.NodeLifetime, record.Weights.Proposed = "0", 0.9
	*mapped.Summary.LastReadAtSeconds, *backend.Probe.LastResultSucceeded, *report.CPUQueueOccupancy = 9, false, 99
	again := presentation.BuildControlDiagnostics(native, 3*time.Second)
	if *again.History.Records[0].NodeLifetime != largest || again.History.Records[0].Weights.Proposed != 0.5 ||
		*again.Summary.LastReadAtSeconds != 0 || !*again.Backend.Probe.LastResultSucceeded ||
		*again.Backend.Report.CPUQueueOccupancy != 2 {
		t.Fatal("mutating public pointers changed native values or a later mapping")
	}
}

// Source flags distinguish missing probe/report input from valid zero measurements on the wire.
func TestControlSourcesOmitUnknownMeasurementsAndGlobalBackendFields(t *testing.T) {
	for _, example := range []struct {
		source controlplane.Source
		want   string
	}{
		{controlplane.Source{}, `{"kind":"none"}`},
		{controlplane.Source{Kind: controlplane.SourceConfiguration, HasMeasurement: true}, `{"kind":"configuration"}`},
		{controlplane.Source{Kind: controlplane.SourceProbe}, `{"kind":"probe","probeReplyCount":"0","probeTimeoutCount":"0"}`},
		{controlplane.Source{Kind: controlplane.SourceProbe, HasMeasurement: true, HasRTT: true},
			`{"kind":"probe","probeReplyCount":"0","probeTimeoutCount":"0","measuredAtSeconds":0,` +
				`"ageSeconds":0,"responseTimeSeconds":0,"timedOut":false}`},
		{controlplane.Source{Kind: controlplane.SourceResourceReport}, `{"kind":"resourceReport"}`},
		{controlplane.Source{Kind: controlplane.SourceResourceReport, HasMeasurement: true, ReportSequence: 1, HasPressure: true},
			`{"kind":"resourceReport","reportSequence":"1","measuredAtSeconds":0,"ageSeconds":0,"loadPressure":0}`},
	} {
		history := presentation.BuildControlHistory(controlplane.History{Capacity: 256, Records: []controlplane.Record{{
			Sequence: 1, BackendID: "hidden", NodeLifetime: 99, BaseRevision: 99, Source: example.source,
		}}})
		record := history.Records[0]
		if record.BackendID != "" || record.NodeLifetime != nil || record.BaseRevision != nil || record.Weights != nil {
			t.Fatal("a global record exposed part of the backend field group")
		}
		encoded, err := json.Marshal(record.Source)
		if err != nil || string(encoded) != example.want {
			t.Fatalf("source shape = %s, want %s: %v", encoded, example.want, err)
		}
	}
}

// A delivered report with no meaningful denominators remains measured but its pressure stays unknown.
func TestControlBackendOmitsUnknownRatiosAndMissingProbeTiming(t *testing.T) {
	native := controlplane.Diagnostics{Backend: &controlplane.Backend{
		ResourceReport: measurements.Observation{HasReport: true, Report: measurements.Report{Sequence: 1}},
	}}
	backend := presentation.BuildControlDiagnostics(native, time.Second).Backend
	if backend.Probe.HasResult || backend.Probe.HasResponse || backend.Probe.LastResultAtSeconds != nil ||
		backend.Probe.LastAttemptAtSeconds != nil || backend.Probe.LastResultSucceeded != nil {
		t.Fatal("missing probes gained result timing")
	}
	if !backend.Report.HasReport || backend.Report.Sequence == nil || backend.Report.LoadPressure != nil ||
		backend.Report.CPUUtilization != nil || backend.Report.CPUQueueOccupancy != nil ||
		backend.Report.ReturnQueueOccupancy != nil || backend.Report.CPUQueueRejectionFraction != nil ||
		backend.Report.ReturnQueueRejectionFraction != nil {
		t.Fatal("unknown resource ratios were presented as measured zero")
	}
	native.Backend.ResourceReport = measurements.Observation{}
	if got := presentation.BuildControlDiagnostics(native, time.Second).Backend.Report; got != (contract.ControlPlaneReport{}) {
		t.Fatalf("missing report retained optional measurements: %+v", got)
	}
}

func TestControlDiagnosticsKeepLatencyEvidenceSeparateFromHealth(t *testing.T) {
	native := controlplane.Diagnostics{Backend: &controlplane.Backend{
		Probe:             measurements.ProbeObservation{ObservedHealthy: true, AttemptCount: 2, ReplyCount: 2},
		LatencyProbe:      measurements.ProbeObservation{AttemptCount: 1, TimeoutCount: 1, LastResultAt: time.Second},
		LatencyProbeFresh: true,
	}}
	view := presentation.BuildControlDiagnostics(native, time.Second).Backend
	if !view.ObservedHealthy || view.Probe.TimeoutCount != "0" || view.LatencyProbe == nil ||
		view.LatencyProbe.TimeoutCount != "1" || !view.LatencyProbe.Fresh {
		t.Fatalf("latency timeout contaminated health or lost evidence: %+v", view)
	}
	*view.LatencyProbe.LastResultSucceeded = true
	if native.Backend.LatencyProbe.LastResultSucceeded {
		t.Fatal("public latency details retained a pointer into native observations")
	}
	native.Backend.LatencyProbe = measurements.ProbeObservation{}
	view = presentation.BuildControlDiagnostics(native, time.Second).Backend
	encoded, err := json.Marshal(view)
	if err != nil || view.LatencyProbe != nil {
		t.Fatalf("absent controller measurements acquired details: %s (%v)", encoded, err)
	}
	history := presentation.BuildControlHistory(controlplane.History{Records: []controlplane.Record{{
		Source: controlplane.Source{Kind: controlplane.SourceLatencyProbe, HasMeasurement: true, HasRTT: true},
	}}})
	source := history.Records[0].Source
	if source.Kind != "latency-probe" || source.ProbeReplyCount == nil || source.ResponseTimeSeconds == nil ||
		*source.ResponseTimeSeconds != 0 {
		t.Fatal("latency source lost its purpose or valid measured zero")
	}
}

// Periodic views carry only summary; explicit result and selected LB/backend details carry history.
func TestControlDiagnosticsAppearOnlyAtExplicitDetailBoundaries(t *testing.T) {
	plan := testsupport.Compile(t, testsupport.RuntimeScenario())
	world := testsupport.NewWorld(plan)
	defer world.Stop()
	state := presentation.RunState{Status: "running", RunID: "control"}
	ordinary, _, err := presentation.BuildSnapshot(world, presentation.NewProjector("control"), state)
	if err != nil {
		t.Fatal(err)
	}
	aggregate, _, err := presentation.BuildAggregateSnapshot(world, presentation.NewAggregateProjector("control"), state)
	if err != nil {
		t.Fatal(err)
	}
	for _, frame := range []contract.SimulationSnapshot{ordinary, aggregate} {
		if frame.Simulation.ControlPlane == nil || frame.Simulation.ControlPlane.Policy != "static" ||
			frame.Simulation.ControlPlaneHistory != nil {
			t.Fatal("ordinary snapshot omitted summary or copied retained history")
		}
	}
	result := presentation.BuildResult(world, 0).ControlPlane
	lb, found, err := presentation.BuildInspection(world, contract.InspectionTarget{Kind: "loadBalancer", ID: "lb"})
	if err != nil || !found || lb.ControlPlane == nil || !reflect.DeepEqual(lb.ControlPlane, result) {
		t.Fatalf("LB inspection and final result disagree: found=%v, error=%v", found, err)
	}
	backendID := testsupport.InitialState(t, plan).Backends[0].ID
	backend, found, err := presentation.BuildInspection(world, contract.InspectionTarget{Kind: "backend", ID: backendID})
	if err != nil || !found || backend.ControlPlane == nil || backend.ControlPlane.Backend == nil {
		t.Fatalf("backend inspection omitted controller details: found=%v, error=%v", found, err)
	}
	details := backend.ControlPlane
	if details.History.DroppedRecordCount != result.History.DroppedRecordCount || details.Backend.BackendID != backendID {
		t.Fatal("filtered backend details lost global drop accounting or current identity")
	}
	for _, record := range details.History.Records {
		if record.BackendID != backendID || record.NodeLifetime == nil || *record.NodeLifetime != details.Backend.NodeLifetime {
			t.Fatal("backend inspection included a global record or another lifetime")
		}
	}
}
