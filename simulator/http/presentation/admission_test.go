package presentation

import (
	"encoding/json"
	"math"
	"strconv"
	"testing"
	"time"

	"load-balancer/http/contract"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/nodes/server"
)

// Physical packet rejections agree across CLI, both projectors and inspection without revising graph definitions.
func TestAdmissionProjectionParityAndDetachedValues(t *testing.T) {
	definition := projectionScenario()
	mode, rate, burst := scenariomodels.SourceSYNOnly, uint32(1), uint32(1)
	initial := definition.States["0"]
	initial.Resources.Backends[0].Protection = &scenariomodels.ProtectionConfig{RateLimits: &scenariomodels.RateLimitsConfig{
		Global: &scenariomodels.RateLimitConfig{PacketsPerSecond: &rate, BurstPackets: &burst},
	}}
	initial.Workload.ClientGroups = []scenariomodels.ClientGroup{{ID: "attack", SourceMode: &mode, Count: 3}}
	definition.States["0"] = initial
	future := initial
	future.Workload.ClientGroups = append([]scenariomodels.ClientGroup(nil), initial.Workload.ClientGroups...)
	future.Workload.ClientGroups[0].Count = 4
	definition.States["10000000"] = future
	world := projectionWorld(t, definition)
	legacyProjector := NewProjector("admission")
	aggregateProjector := NewAggregateProjector("admission")
	var firstDefinition *contract.TopologyDocument
	var firstDefinitionJSON string
	for _, phase := range []struct {
		at      time.Duration
		dropped int
	}{
		{time.Millisecond, 2},
		{11 * time.Millisecond, 3},
	} {
		advanceProjection(t, world, phase.at)
		result := BuildResult(world, 0)
		legacy := project(t, legacyProjector, world)
		aggregate, document, err := BuildAggregateSnapshot(world, aggregateProjector, RunState{Status: "running"})
		if err != nil {
			t.Fatal(err)
		}
		if firstDefinition == nil {
			if document == nil {
				t.Fatal("first sample omitted graph definitions")
			}
			firstDefinition, firstDefinitionJSON = document, jsonProjection(t, document)
		} else if document != nil || aggregate.Topology.Revision != firstDefinition.Revision ||
			jsonProjection(t, firstDefinition) != firstDefinitionJSON {
			t.Fatal("changing packet rejection counters revised or mutated aggregate graph definitions")
		}
		details, found, err := BuildInspection(world, contract.InspectionTarget{Kind: "backend", ID: "one"})
		if err != nil || !found {
			t.Fatalf("backend inspection unavailable: found=%v, error=%v", found, err)
		}
		count := strconv.Itoa(phase.dropped)
		want := contract.AdmissionStats{
			SYNCookieChallengesSent:           "0",
			SYNCookieAcceptedConnections:      "0",
			SYNCookieValidationDroppedPackets: "0",
			HandshakeLimitDroppedPackets:      "0",
			DroppedPackets:                    count, GlobalRateLimitDroppedPackets: count,
			IPRateLimitDroppedPackets: "0", IPStateLimitDroppedPackets: "0", TrackedIPCount: 0,
		}
		for _, stats := range []*contract.AdmissionStats{
			result.State.Servers[0].Server.Admission, legacy.Servers[0].Admission, aggregate.Servers[0].Admission,
		} {
			if stats == nil || *stats != want {
				t.Fatalf("admission counters at %s = %+v, want %+v", phase.at, stats, want)
			}
		}
		inspectionMetrics := make(map[string]json.Number)
		for _, metric := range details.Node.Metrics {
			if metric.ExactValue != nil {
				inspectionMetrics[metric.Key] = *metric.ExactValue
			}
		}
		for _, metrics := range []map[string]json.Number{
			legacy.Topology.Nodes[1].ExactMetrics, aggregate.Topology.Nodes[1].ExactMetrics, inspectionMetrics,
		} {
			for key, expected := range map[string]string{
				"admissionDroppedPackets": count, "globalRateLimitDroppedPackets": count,
				"ipRateLimitDroppedPackets": "0", "ipStateLimitDroppedPackets": "0", "trackedIPCount": "0",
			} {
				if metrics[key].String() != expected {
					t.Fatalf("admission metric %s = %q, want %q", key, metrics[key], expected)
				}
			}
		}
		result.State.Servers[0].Server.Admission.TrackedIPCount = 999
		if legacy.Servers[0].Admission.TrackedIPCount != 0 || aggregate.Servers[0].Admission.TrackedIPCount != 0 {
			t.Fatal("CLI admission storage was shared with a live projection")
		}
		legacy.Servers[0].Admission.GlobalRateLimitDroppedPackets = "999"
		if aggregate.Servers[0].Admission.GlobalRateLimitDroppedPackets != count {
			t.Fatal("legacy admission storage was shared with the aggregate projection")
		}
		aggregate.Servers[0].Admission.DroppedPackets = "999"
		if got := BuildResult(world, 0).State.Servers[0].Server.Admission; got == nil || *got != want ||
			inspectionMetrics["admissionDroppedPackets"].String() != count {
			t.Fatal("editing one public admission object changed World state or another projection")
		}
	}
}

// All rejection classes preserve uint64 digits beyond JavaScript's safe integer range.
func TestAdmissionStatsPreserveExactCountersAndDynamicMetricValues(t *testing.T) {
	native := server.AdmissionStats{
		SYNCookieChallengesSent:           1<<53 + 7,
		SYNCookieAcceptedConnections:      1<<53 + 9,
		SYNCookieValidationDroppedPackets: 1<<53 + 11,
		HandshakeLimitDroppedPackets:      1<<53 + 5,
		DroppedPackets:                    math.MaxUint64, GlobalRateLimitDroppedPackets: math.MaxUint64 - 1,
		IPRateLimitDroppedPackets: 1<<53 + 1, IPStateLimitDroppedPackets: 1<<53 + 3, TrackedIPCount: 42,
	}
	want := contract.AdmissionStats{
		SYNCookieChallengesSent:           "9007199254740999",
		SYNCookieAcceptedConnections:      "9007199254741001",
		SYNCookieValidationDroppedPackets: "9007199254741003",
		HandshakeLimitDroppedPackets:      "9007199254740997",
		DroppedPackets:                    "18446744073709551615", GlobalRateLimitDroppedPackets: "18446744073709551614",
		IPRateLimitDroppedPackets: "9007199254740993", IPStateLimitDroppedPackets: "9007199254740995", TrackedIPCount: 42,
	}
	first, second := admissionStats(native), admissionStats(native)
	if *first != want || *second != want {
		t.Fatal("public admission counters lost their exact canonical decimal values")
	}
	first.DroppedPackets, first.TrackedIPCount = "0", 0
	if *second != want || *admissionStats(native) != want {
		t.Fatal("admission mappings reused mutable public storage")
	}
	expected := map[string]string{
		"synCookieChallengesSent":           want.SYNCookieChallengesSent,
		"synCookieAcceptedConnections":      want.SYNCookieAcceptedConnections,
		"synCookieValidationDroppedPackets": want.SYNCookieValidationDroppedPackets,
		"handshakeLimitDroppedPackets":      want.HandshakeLimitDroppedPackets,
		"admissionDroppedPackets":           want.DroppedPackets, "globalRateLimitDroppedPackets": want.GlobalRateLimitDroppedPackets,
		"ipRateLimitDroppedPackets": want.IPRateLimitDroppedPackets, "ipStateLimitDroppedPackets": want.IPStateLimitDroppedPackets,
		"trackedIPCount": "42",
	}
	for _, metric := range appendAdmissionMetrics(nil, native) {
		if metric.static || metric.value.String() != expected[metric.key] {
			t.Fatalf("admission metric lost exact digits or became a static definition value: %+v", metric)
		}
	}
}
