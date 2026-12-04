package simulation

import (
	"reflect"
	"testing"
	"time"

	"load-balancer/internal/host"
	"load-balancer/internal/control-plane"
	measurements "load-balancer/internal/control-plane/measurements"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/nodes/server"
	"load-balancer/internal/test-support/host-test"
)

func controlRecords(world *World, reason controlplane.Reason) []controlplane.Record {
	var found []controlplane.Record
	for _, record := range world.ControlDiagnostics().History.Records {
		if record.Reason == reason {
			found = append(found, record)
		}
	}
	return found
}

// Physical failure does not become an observed-health event before the real probe timeout.
func TestControlHistorySeparatesHealthDrainBaseAndAtomicRetirement(t *testing.T) {
	definition := probeNetworkDefinition()
	initial := definition.States["0"]
	failed := initial
	failed.Resources.Backends = append([]scenariomodels.BackendStateConfig(nil), initial.Resources.Backends...)
	failed.Resources.Backends[0].PhysicalAvailable = scenarioRuntimeValue(false)
	definition.States["40000000"] = failed
	drained := failed
	drained.Resources.Backends = append([]scenariomodels.BackendStateConfig(nil), failed.Resources.Backends...)
	drained.Resources.Backends[0].AdministrativeState = scenarioRuntimeValue(scenariomodels.BackendAdminDrain)
	drained.Resources.Backends[0].Weight = scenarioRuntimeValue(0.5)
	definition.States["50000000"] = drained
	recovered := initial
	recovered.Resources.Backends = append([]scenariomodels.BackendStateConfig(nil), initial.Resources.Backends...)
	recovered.Resources.Backends[0].AdministrativeState = scenarioRuntimeValue(scenariomodels.BackendAdminDrain)
	recovered.Resources.Backends[0].Weight = scenarioRuntimeValue(0.5)
	definition.States["70000000"] = recovered
	active := recovered
	active.Resources.Backends = append([]scenariomodels.BackendStateConfig(nil), recovered.Resources.Backends...)
	active.Resources.Backends[0].AdministrativeState = scenarioRuntimeValue(scenariomodels.BackendAdminActive)
	definition.States["94000000"] = active
	removed := active
	removed.Resources.Backends = nil
	definition.States["96000000"] = removed
	world := newTimelineWorld(t, definition)
	initialRecords := world.ControlDiagnostics().History.Records
	if len(initialRecords) != 1 || initialRecords[0].Reason != controlplane.ReasonInitial ||
		initialRecords[0].ConfigurationRevision != 1 || initialRecords[0].At != 0 {
		t.Fatal("initial diagnostics did not use the first committed configuration")
	}
	advanceTimelinePolicy(t, world, 40*time.Millisecond)
	if len(controlRecords(world, controlplane.ReasonHealthUnhealthy)) != 0 ||
		len(world.ControlDiagnostics().History.Records) != 1 {
		t.Fatal("configuration leaked physical failure into observed control history")
	}
	advanceTimelinePolicy(t, world, 69*time.Millisecond)
	unhealthy := controlRecords(world, controlplane.ReasonHealthUnhealthy)
	drain := controlRecords(world, controlplane.ReasonDrainStarted)
	base := controlRecords(world, controlplane.ReasonBaseReset)
	if len(unhealthy) != 1 || unhealthy[0].At != 68*time.Millisecond ||
		unhealthy[0].Source.Kind != controlplane.SourceProbe || !unhealthy[0].Source.TimedOut ||
		len(drain) != 1 || drain[0].ConfigurationRevision != 3 || drain[0].AppliedWeight != 0 ||
		len(base) != 1 || base[0].BaseWeight != 0.5 || base[0].ProposedWeight != 0.5 {
		t.Fatal("health, drain and base changes lost their distinct source or weight stages")
	}
	advanceTimelinePolicy(t, world, world.EndTime())
	retired := controlRecords(world, controlplane.ReasonBackendRetired)
	if len(controlRecords(world, controlplane.ReasonHealthRecovered)) != 1 ||
		len(controlRecords(world, controlplane.ReasonDrainEnded)) != 1 || len(retired) != 1 ||
		retired[0].ConfigurationRevision != 6 || retired[0].At != 96*time.Millisecond ||
		world.ControlSummary().HealthTransitions != 2 || world.ControlSummary().DrainTransitions != 2 {
		t.Fatal("recovery or post-commit retirement history used an old lifetime or revision")
	}
	if _, ok := world.BackendControlDiagnostics("srv-00"); ok {
		t.Fatal("retired backend still had a current-lifetime inspection")
	}
}

// Optional diagnostic metadata cannot reject an otherwise valid generic policy proposal.
func TestControlHistoryUsesNeutralReasonsForValidCustomProposals(t *testing.T) {
	world := newTimelineWorld(t, controlDefinition(0))
	world.installControlPlane(decisionPolicy(func(observation controlplane.Observation) []controlplane.Proposal {
		return []controlplane.Proposal{
			{BackendID: observation.Backends[0].ID, Weight: 0.25, Reason: "custom-implementation-detail"},
			{BackendID: observation.Backends[1].ID, Weight: 0.5},
		}
	}), controlplane.Requirements{})
	world.requestControlDecision()
	advanceTimelinePolicy(t, world, 0)
	backends := readWorld(world).Backends
	if backends[0].ProposedWeight != 0.25 || backends[1].ProposedWeight != 0.5 ||
		world.ControlSummary().RejectedBatches != 0 || world.ControlSummary().ChangedDecisions != 1 ||
		len(controlRecords(world, controlplane.ReasonProposalChanged)) != 2 {
		t.Fatal("diagnostic metadata changed acceptance or leaked an unbounded custom reason")
	}
}

// Unchanged reads and repeated stale/missing restrictions count decisions without growing history.
func TestControlHistoryDeduplicatesSourceHoldsAndRetainsItsEvidence(t *testing.T) {
	definition := controlDefinition(0)
	definition.Fixed.ControlPlane = &scenariomodels.ControlPlaneConfig{
		Policy: scenarioRuntimeValue("load-threshold"), FreshnessWindow: scenarioRuntimeValue(5 * time.Millisecond),
		LoadThreshold: &scenariomodels.LoadThresholdConfig{HighSamples: scenarioRuntimeValue(1)},
	}
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.Backends = state.Resources.Backends[:1]
		state.Resources.LoadBalancer.Algorithm = "weightedRoundRobin"
	})
	world := newTimelineWorld(t, definition)
	for range 3 {
		world.requestControlDecision()
		advanceTimelinePolicy(t, world, 0)
	}
	if len(controlRecords(world, controlplane.ReasonMissingReport)) != 1 || world.ControlSummary().CompletedDecisions != 3 {
		t.Fatal("repeated missing data flooded history or stopped decision accounting")
	}
	advanceTimelinePolicy(t, world, time.Millisecond)
	backend := world.backends["srv-00"].server
	world.lb.HandleResourceReport(backend, measurements.Report{
		Sequence: 1, MeasuredAt: time.Millisecond, HasCPUUtilization: true, CPUUtilization: 0.9,
	})
	advanceTimelinePolicy(t, world, time.Millisecond)
	changed := controlRecords(world, controlplane.ReasonLoadHigh)
	if len(changed) != 1 || !changed[0].Source.HasPressure || changed[0].Source.Pressure != 0.9 ||
		changed[0].Source.ReportSequence != 1 || changed[0].ProposedWeight != 0.25 ||
		world.ControlSummary().ChangedDecisions != 1 {
		t.Fatal("changed decision lost its delivered source evidence")
	}
	before := len(world.ControlDiagnostics().History.Records)
	world.requestControlDecision()
	advanceTimelinePolicy(t, world, time.Millisecond)
	if len(world.ControlDiagnostics().History.Records) != before {
		t.Fatal("unchanged cached restriction appended another event")
	}
	advanceTimelinePolicy(t, world, 7*time.Millisecond)
	for range 3 {
		world.requestControlDecision()
		advanceTimelinePolicy(t, world, 7*time.Millisecond)
	}
	stale := controlRecords(world, controlplane.ReasonStaleReport)
	if len(stale) != 1 || stale[0].Source.MeasuredAt != time.Millisecond || stale[0].Source.Age != 6*time.Millisecond ||
		stale[0].ProposedWeight != 0.25 {
		t.Fatal("stale hold did not preserve the previous proposal and its real age")
	}
	advanceTimelinePolicy(t, world, 8*time.Millisecond)
	world.lb.HandleResourceReport(backend, measurements.Report{Sequence: 2, MeasuredAt: 8 * time.Millisecond})
	advanceTimelinePolicy(t, world, 8*time.Millisecond)
	world.requestControlDecision()
	advanceTimelinePolicy(t, world, 8*time.Millisecond)
	if unknown := controlRecords(world, controlplane.ReasonUnknownPressure); len(unknown) != 1 ||
		unknown[0].Source.HasPressure || unknown[0].ProposedWeight != 0.25 {
		t.Fatal("unknown pressure became zero or appended repeated holds")
	}
	advanceTimelinePolicy(t, world, 9*time.Millisecond)
	world.lb.HandleResourceReport(backend, measurements.Report{
		Sequence: 3, MeasuredAt: 9 * time.Millisecond, HasCPUUtilization: true,
	})
	advanceTimelinePolicy(t, world, 9*time.Millisecond)
	if restored := controlRecords(world, controlplane.ReasonSourceRestored); len(restored) != 2 ||
		!restored[1].Source.HasPressure || restored[1].Source.Pressure != 0 {
		t.Fatal("measured zero did not restore a known source independently from unknown pressure")
	}
	detached := world.ControlDiagnostics()
	detached.History.Records[0].Reason = controlplane.ReasonLoadLow
	inspection, ok := world.BackendControlDiagnostics("srv-00")
	if !ok || inspection.Backend == nil {
		t.Fatal("registered backend had no detached diagnostics")
	}
	inspection.Backend.ResourceReport.Report.CPUUtilization = 999
	if world.ControlDiagnostics().History.Records[0].Reason != controlplane.ReasonInitial ||
		deliveredResourceReport(t, world).Report.CPUUtilization != 0 {
		t.Fatal("editing returned diagnostics changed the ring or cached report")
	}
}

// CPU admission failures and invalid batches keep bounded global events with no fake backend weights.
func TestControlHistoryCountsRejectedWorkWithoutRepeatedGlobalEvents(t *testing.T) {
	definition := controlDefinition(10 * time.Millisecond)
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.LoadBalancer.Host.QueueCapacity = scenarioRuntimeValue(0)
	})
	world := newTimelineWorld(t, definition)
	world.lb.SubmitControlDecision(hosttest.NewReceiver(func() {}), 0, host.WorkToken{})
	for range 2 {
		world.requestControlDecision()
		advanceTimelinePolicy(t, world, 0)
	}
	if world.ControlSummary().CPUAdmissionDrops != 2 || world.ControlSummary().HasRead ||
		len(controlRecords(world, controlplane.ReasonDecisionCPURejected)) != 1 {
		t.Fatal("repeated CPU rejection lost its counter or flooded the ring")
	}
	advanceTimelinePolicy(t, world, 10*time.Millisecond)
	world.installControlPlane(decisionPolicy(func(controlplane.Observation) []controlplane.Proposal {
		return []controlplane.Proposal{{BackendID: "unknown", Weight: 0.5}}
	}), controlplane.Requirements{})
	for _, at := range []time.Duration{20 * time.Millisecond, 30 * time.Millisecond} {
		world.requestControlDecision()
		advanceTimelinePolicy(t, world, at)
	}
	rejected := controlRecords(world, controlplane.ReasonProposalRejected)
	if world.ControlSummary().RejectedBatches != 2 || !world.ControlSummary().HasRead ||
		world.ControlSummary().HasApply || world.ControlSummary().LastReadAt != 30*time.Millisecond ||
		len(rejected) != 1 || rejected[0].HasBackend ||
		rejected[0].Source.Kind != controlplane.SourceNone {
		t.Fatal("invalid batches lost their counter or invented backend weight measurements")
	}
}

// History survives scheduling replacement and Stop; backend inspection excludes a retired same-ID lifetime.
func TestControlHistorySurvivesStopAndFiltersReplacementLifetimes(t *testing.T) {
	world := newTimelineWorld(t, controlDefinition(0))
	before := world.ControlDiagnostics()
	old := world.backends["srv-00"].server
	world.lb.RetireServer(old)
	replacement := server.NewServer(world.engine, old.ID, "replacement", "10.0.0.9", 80, 0, 1, 100)
	if err := world.lb.AddServer(replacement, testBackendOutput(func(*packetmodel.Packet) {})); err != nil {
		t.Fatal(err)
	}
	world.backends[old.ID].server = replacement
	world.recordControlConfiguration(nil)
	selected, ok := world.BackendControlDiagnostics(old.ID)
	if !ok || selected.Backend.NodeLifetime == before.History.Records[0].NodeLifetime {
		t.Fatal("replacement retained its old registration lifetime")
	}
	for _, record := range selected.History.Records {
		if !record.HasBackend || record.BackendID != old.ID || record.NodeLifetime != selected.Backend.NodeLifetime {
			t.Fatal("backend inspection leaked a retired lifetime or a global event")
		}
	}
	world.installControlPlane(controlplane.StaticPolicy{}, controlplane.Requirements{})
	if len(world.ControlDiagnostics().History.Records) <= len(before.History.Records) {
		t.Fatal("controller replacement erased the existing run history")
	}
	retained := world.ControlDiagnostics()
	world.Stop()
	if after := world.ControlDiagnostics(); !reflect.DeepEqual(after, retained) {
		t.Fatal("Stop erased or mutated retained control diagnostics")
	}
}
