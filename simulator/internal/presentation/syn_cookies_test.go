package presentation

import (
	"testing"
	"time"

	"load-balancer/internal/contract"
	"load-balancer/model"
	"load-balancer/scenario"
)

// Challenge/recovery counters stay detached and dynamic, and never inflate the admission-drop total.
func TestSYNCookieObservationsProjectEventsSeparatelyFromDrops(t *testing.T) {
	definition := projectionScenario()
	mode, source, limit := model.SYNCookiesOnOverflow, scenario.SourceSYNOnly, uint32(1)
	definition.Fixed.Workload.Defaults = scenario.StreamConfig{Bytes: 64}
	editInitialState(&definition, func(state *scenario.StateConfig) {
		state.Resources.Backends[0].Protection = &scenario.ProtectionConfig{
			HandshakeLimit: &limit,
			SYNCookies:     &mode,
		}
		state.Workload.ClientGroups = []scenario.ClientGroup{
			{ID: "attack", SourceMode: &source, Count: 3},
			{ID: "regular", Count: 1, StartAt: 10 * time.Millisecond},
		}
	})
	world := projectionWorld(t, definition)
	aggregateProjector := NewAggregateProjector("cookies")
	advanceProjection(t, world, 0)
	_, original, err := BuildAggregateSnapshot(world, aggregateProjector, RunState{Status: "running"})
	if err != nil || original == nil {
		t.Fatal("initial aggregate definition unavailable")
	}
	advanceProjection(t, world, 20*time.Millisecond)
	aggregate, changed, err := BuildAggregateSnapshot(world, aggregateProjector, RunState{Status: "running"})
	if err != nil || changed != nil || aggregate.Topology.Revision != original.Revision {
		t.Fatal("cookie activity revised aggregate topology definitions")
	}
	legacy := project(t, NewProjector("cookies"), world)
	result := BuildResult(world, 0)
	for _, stats := range []*contract.AdmissionStats{
		aggregate.Servers[0].Admission, legacy.Servers[0].Admission, result.State.Servers[0].Server.Admission,
	} {
		if stats == nil || stats.SYNCookieChallengesSent != "3" || stats.SYNCookieAcceptedConnections != "1" ||
			stats.SYNCookieValidationDroppedPackets != "0" || stats.DroppedPackets != "0" ||
			stats.HandshakeLimitDroppedPackets != "0" {
			t.Fatalf("challenge and accepted events became drops or were lost: %+v", stats)
		}
	}
	details, found, err := BuildInspection(world, contract.InspectionTarget{Kind: "backend", ID: "one"})
	if err != nil || !found {
		t.Fatal("backend inspection unavailable")
	}
	for _, metric := range details.Node.Metrics {
		if metric.Key == "synCookieChallengesSent" && (metric.ExactValue == nil || metric.ExactValue.String() != "3") {
			t.Fatal("inspection lost exact cookie challenge counters")
		}
	}
	aggregate.Servers[0].Admission.SYNCookieChallengesSent = "999"
	if legacy.Servers[0].Admission.SYNCookieChallengesSent != "3" ||
		BuildResult(world, 0).State.Servers[0].Server.Admission.SYNCookieChallengesSent != "3" {
		t.Fatal("cookie counters shared mutable storage across projections")
	}
}
