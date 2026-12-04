package simulation

import (
	"errors"
	"testing"
	"time"

	"load-balancer/engine"
	"load-balancer/internal/host"
	"load-balancer/internal/control-plane"
	measurements "load-balancer/internal/control-plane/measurements"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/test-support/event-test"
	"load-balancer/internal/test-support/host-test"
)

type decisionPolicy func(controlplane.Observation) []controlplane.Proposal

func (decide decisionPolicy) Decide(observation controlplane.Observation) []controlplane.Proposal {
	return decide(observation)
}

func controlDefinition(cost time.Duration) scenariomodels.Scenario {
	definition := timelineDefinition()
	definition.Fixed.Execution.Duration = 100 * time.Millisecond
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.LoadBalancer.Host = hostTestConfig(cost)
	})
	return definition
}

// Static needs no observations, so successful probes incur only their ordinary CPU work.
func TestDefaultControlPlaneDoesNotScheduleProbeDecisionsOrReports(t *testing.T) {
	world := newTimelineWorld(t, probeNetworkDefinition())
	advanceTimelinePolicy(t, world, 33*time.Millisecond)
	if world.controlPlane.requirements != (controlplane.Requirements{}) || world.controlPlane.pending ||
		world.resourceReports != nil || world.lb.HostStats().ProcessedPackets != 2 {
		t.Fatal("default static policy added report or decision work to a completed probe")
	}
	backend := readWorld(world).Backends[0]
	if backend.BaseWeight != 1 || backend.ProposedWeight != 1 || backend.AppliedWeight != 1 {
		t.Fatal("static did not start with the nominal base at every weight stage")
	}
}

// Requests leave their caller before CPU admission and coalesce across a whole configuration commit.
func TestControlDecisionReadsLatestAtomicConfigurationAtCPUCompletion(t *testing.T) {
	definition := controlDefinition(5 * time.Millisecond)
	next := definition.States["0"]
	next.Resources.Backends = append([]scenariomodels.BackendStateConfig(nil), next.Resources.Backends...)
	next.Resources.Backends[0].Weight = scenarioRuntimeValue(0.25)
	next.Resources.Backends[1].Weight = scenarioRuntimeValue(0.75)
	definition.States["1000000"] = next
	world := newTimelineWorld(t, definition)
	var observations []controlplane.Observation
	world.installControlPlane(decisionPolicy(func(observation controlplane.Observation) []controlplane.Proposal {
		observations = append(observations, observation)
		return (controlplane.StaticPolicy{}).Decide(observation)
	}), controlplane.Requirements{})
	if !world.requestControlDecision() || world.requestControlDecision() || world.lb.HostStats().OfferedPackets != 0 {
		t.Fatal("request entered CPU immediately or queued more than one decision")
	}
	advanceTimelinePolicy(t, world, 0)
	if world.lb.HostStats().OfferedPackets != 1 || !world.controlPlane.pending {
		t.Fatal("ordinary owner callback did not submit one shared CPU job")
	}
	advanceTimelinePolicy(t, world, 5*time.Millisecond)
	if len(observations) != 1 || observations[0].Now != 5*time.Millisecond ||
		observations[0].ConfigurationRevision != 2 || world.controlPlane.pending {
		t.Fatalf("decision did not read current configuration at CPU completion: %+v", observations)
	}
	for index, want := range []float64{0.25, 0.75} {
		if observations[0].Backends[index].BaseWeight != want || readWorld(world).Backends[index].ProposedWeight != want {
			t.Fatal("decision observed a partial commit or retained request-time weights")
		}
	}
}

// A rejected ordinary CPU job releases its pending slot so a later request can retry.
func TestRejectedControlDecisionCanRetryAndStopCancelsQueuedWork(t *testing.T) {
	definition := controlDefinition(5 * time.Millisecond)
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.LoadBalancer.Host.QueueCapacity = scenarioRuntimeValue(0)
	})
	world := newTimelineWorld(t, definition)
	calls := 0
	world.installControlPlane(decisionPolicy(func(controlplane.Observation) []controlplane.Proposal {
		calls++
		return nil
	}), controlplane.Requirements{})
	world.lb.SubmitControlDecision(hosttest.NewReceiver(func() {}), 0, host.WorkToken{})
	world.requestControlDecision()
	advanceTimelinePolicy(t, world, 0)
	if world.controlPlane.pending || world.lb.HostStats().QueueDroppedPackets != 1 {
		t.Fatal("rejected decision left a pending slot or bypassed the full shared CPU queue")
	}
	advanceTimelinePolicy(t, world, 5*time.Millisecond)
	world.requestControlDecision()
	advanceTimelinePolicy(t, world, 10*time.Millisecond)
	if calls != 1 || world.controlPlane.pending {
		t.Fatal("CPU rejection prevented a subsequent completed decision")
	}
	world.requestControlDecision()
	advanceTimelinePolicy(t, world, 10*time.Millisecond)
	world.Stop()
	if err := world.engine.RunUntil(30 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || world.controlPlane != nil || world.engine.Pending() != 0 {
		t.Fatal("stopped lifetime retained or completed a control decision")
	}
}

func TestReplacedControlRuntimeCannotCompleteItsAdmittedDecision(t *testing.T) {
	world := newTimelineWorld(t, controlDefinition(5*time.Millisecond))
	oldCalls, newCalls := 0, 0
	world.installControlPlane(decisionPolicy(func(controlplane.Observation) []controlplane.Proposal {
		oldCalls++
		return nil
	}), controlplane.Requirements{})
	world.requestControlDecision()
	advanceTimelinePolicy(t, world, 0)
	world.installControlPlane(decisionPolicy(func(controlplane.Observation) []controlplane.Proposal {
		newCalls++
		return nil
	}), controlplane.Requirements{})
	world.requestControlDecision()
	advanceTimelinePolicy(t, world, 5*time.Millisecond)
	if oldCalls != 0 || newCalls != 0 || !world.controlPlane.pending || world.ControlSummary().CompletedDecisions != 0 {
		t.Fatal("obsolete control CPU work ran a policy or consumed the replacement pending slot")
	}
	advanceTimelinePolicy(t, world, 10*time.Millisecond)
	if oldCalls != 0 || newCalls != 1 || world.controlPlane.pending || world.ControlSummary().CompletedDecisions != 1 ||
		world.lb.HostStats().ProcessedPackets != 2 {
		t.Fatal("replacement control runtime lost its decision or admitted CPU accounting")
	}
}

// A source policy uses only delivered values; a stale or missing source retains its last proposal.
func TestControlDecisionUsesDeliveredSourcesAndHoldsLastWhenStale(t *testing.T) {
	definition := controlDefinition(0)
	definition.Fixed.ControlPlane = &scenariomodels.ControlPlaneConfig{
		FreshnessWindow: scenarioRuntimeValue(5 * time.Millisecond),
	}
	world := newTimelineWorld(t, definition)
	var latest controlplane.Observation
	world.installControlPlane(decisionPolicy(func(observation controlplane.Observation) []controlplane.Proposal {
		latest = observation
		proposals := make([]controlplane.Proposal, 0, len(observation.Backends))
		for _, backend := range observation.Backends {
			proposals = append(proposals, controlplane.Proposal{BackendID: backend.ID, Weight: 0.25})
		}
		return proposals
	}), controlplane.Requirements{ResourceReports: true})
	world.requestControlDecision()
	advanceTimelinePolicy(t, world, 0)
	if latest.Backends[0].ResourceReportFresh || readWorld(world).Backends[0].ProposedWeight != 1 {
		t.Fatal("missing reports were treated as measured zero or replaced the initial base")
	}
	advanceTimelinePolicy(t, world, time.Millisecond)
	backend := world.backends["srv-00"]
	world.lb.HandleResourceReport(backend.server, measurements.Report{Sequence: 1, MeasuredAt: time.Millisecond})
	advanceTimelinePolicy(t, world, time.Millisecond)
	if !latest.Backends[0].ResourceReportFresh || latest.Backends[1].ResourceReportFresh ||
		readWorld(world).Backends[0].ProposedWeight != 0.25 || readWorld(world).Backends[1].ProposedWeight != 1 {
		t.Fatal("a fresh receipt failed to update only the backend with delivered data")
	}
	if len(controlRecords(world, controlplane.ReasonUnknownPressure)) != 0 {
		t.Fatal("diagnostics imposed built-in pressure requirements on a custom report policy")
	}
	advanceTimelinePolicy(t, world, 7*time.Millisecond)
	world.requestControlDecision()
	advanceTimelinePolicy(t, world, 7*time.Millisecond)
	if latest.Backends[0].ResourceReportFresh || latest.Backends[0].ResourceReport.Report.MeasuredAt != time.Millisecond ||
		readWorld(world).Backends[0].ProposedWeight != 0.25 {
		t.Fatal("staleness read new physical state or replaced the retained proposal")
	}
	latest.Backends[0].ResourceReport.Report.Sequence = 99
	if deliveredResourceReport(t, world).Report.Sequence != 1 {
		t.Fatal("a policy observation retained a live resource-report pointer")
	}
}

// Positive virtual cadence updates caches on receipt but waits for the next clock tick to decide.
func TestPeriodicControlDecisionDoesNotBypassItsVirtualClock(t *testing.T) {
	definition := controlDefinition(0)
	definition.Fixed.ControlPlane = &scenariomodels.ControlPlaneConfig{
		DecisionInterval: scenarioRuntimeValue(10 * time.Millisecond),
	}
	world := newTimelineWorld(t, definition)
	var decisionTimes []time.Duration
	world.installControlPlane(decisionPolicy(func(observation controlplane.Observation) []controlplane.Proposal {
		decisionTimes = append(decisionTimes, observation.Now)
		return nil
	}), controlplane.Requirements{ResourceReports: true})
	advanceTimelinePolicy(t, world, time.Millisecond)
	world.lb.HandleResourceReport(world.backends["srv-00"].server,
		measurements.Report{Sequence: 1, MeasuredAt: time.Millisecond})
	advanceTimelinePolicy(t, world, 9*time.Millisecond)
	if len(decisionTimes) != 0 || !deliveredResourceReport(t, world).HasReport {
		t.Fatal("fresh receipt bypassed periodic cadence or failed to update its cache")
	}
	advanceTimelinePolicy(t, world, 20*time.Millisecond)
	if len(decisionTimes) != 2 || decisionTimes[0] != 10*time.Millisecond || decisionTimes[1] != 20*time.Millisecond {
		t.Fatalf("virtual decisions followed the wrong clock: %v", decisionTimes)
	}
}

// Real owner polling coalesces missed ticks and schedules an ordinary event before immediate CPU service.
func TestRealControlDecisionPollingDoesNotBuildABacklog(t *testing.T) {
	definition := controlDefinition(0)
	definition.Fixed.ControlPlane = &scenariomodels.ControlPlaneConfig{
		DecisionClock: scenarioRuntimeValue("real"), DecisionInterval: scenarioRuntimeValue(time.Second),
	}
	world := newTimelineWorld(t, definition)
	calls := 0
	world.installControlPlane(decisionPolicy(func(controlplane.Observation) []controlplane.Proposal {
		calls++
		return nil
	}), controlplane.Requirements{})
	start := time.Unix(100, 0)
	if world.PollControlPlane(start) || world.PollControlPlane(start.Add(time.Second-time.Nanosecond)) {
		t.Fatal("real decision fired before its first complete interval")
	}
	if !world.PollControlPlane(start.Add(10*time.Second)) || calls != 0 ||
		world.PollControlPlane(start.Add(10*time.Second)) {
		t.Fatal("late real polling ran synchronously or accumulated missed requests")
	}
	advanceTimelinePolicy(t, world, 0)
	if calls != 1 || world.PollControlPlane(start.Add(10*time.Second+time.Nanosecond)) {
		t.Fatal("polling replayed old intervals after its first decision")
	}
	if !world.PollControlPlane(start.Add(11 * time.Second)) {
		t.Fatal("real cadence did not resume one interval after its latest poll")
	}
	advanceTimelinePolicy(t, world, 0)
	if calls != 2 {
		t.Fatal("second real request did not execute through the virtual owner")
	}
}

// Even a stale backend cannot hide an invalid sibling proposal from atomic validation.
func TestControlDecisionRejectsCompleteInvalidProposal(t *testing.T) {
	world := newTimelineWorld(t, controlDefinition(0))
	world.installControlPlane(decisionPolicy(func(observation controlplane.Observation) []controlplane.Proposal {
		return []controlplane.Proposal{
			{BackendID: observation.Backends[0].ID, Weight: 0.25},
			{BackendID: "unknown", Weight: 0.5},
		}
	}), controlplane.Requirements{ResourceReports: true})
	world.requestControlDecision()
	advanceTimelinePolicy(t, world, 0)
	if world.controlPlane.lastError == nil || world.controlPlane.pending || readWorld(world).Backends[0].ProposedWeight != 1 {
		t.Fatal("invalid complete decision was partially applied or retained its pending slot")
	}
}

// A runner poll after a batch boundary must not overtake configuration still due at the same time.
func TestRealControlDecisionWaitsForTheRemainingConfigurationPhase(t *testing.T) {
	definition := controlDefinition(0)
	definition.Fixed.ControlPlane = &scenariomodels.ControlPlaneConfig{
		DecisionClock: scenarioRuntimeValue("real"), DecisionInterval: scenarioRuntimeValue(time.Second),
	}
	world := newTimelineWorld(t, definition)
	configurationComplete, decided := false, false
	world.installControlPlane(decisionPolicy(func(controlplane.Observation) []controlplane.Proposal {
		if !configurationComplete {
			t.Fatal("immediate CPU service overtook the remaining configuration phase")
		}
		decided = true
		return nil
	}), controlplane.Requirements{})
	eventtest.ConfigurationAt(world.engine, 0, func() {})
	eventtest.ConfigurationAt(world.engine, 0, func() { configurationComplete = true })
	world.engine.MaxEvents = 1
	if err := world.engine.RunUntil(0); !errors.Is(err, engine.ErrEventLimit) {
		t.Fatal("test did not pause between configuration callbacks")
	}
	start := time.Unix(100, 0)
	world.PollControlPlane(start)
	world.PollControlPlane(start.Add(time.Second))
	if decided {
		t.Fatal("real poll entered a zero-cost CPU job synchronously")
	}
	world.engine.MaxEvents = 100_000
	advanceTimelinePolicy(t, world, 0)
	if !decided {
		t.Fatal("deferred real decision was lost after configuration completed")
	}
}

// An explicit static timer pays ordinary CPU cost even though its proposal remains the base.
func TestPeriodicStaticControlDecisionUsesTheSharedCPU(t *testing.T) {
	definition := controlDefinition(5 * time.Millisecond)
	definition.Fixed.ControlPlane = &scenariomodels.ControlPlaneConfig{
		DecisionInterval: scenarioRuntimeValue(10 * time.Millisecond),
	}
	world := newTimelineWorld(t, definition)
	advanceTimelinePolicy(t, world, 15*time.Millisecond)
	stats := world.lb.HostStats()
	if stats.ProcessedPackets != 1 || stats.BusyTime != 5*time.Millisecond || world.controlPlane.pending ||
		world.resourceReports != nil || readWorld(world).Backends[0].ProposedWeight != 1 {
		t.Fatal("configured static cadence bypassed CPU cost or requested unnecessary reports")
	}
}
