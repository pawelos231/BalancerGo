package presentation

import (
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"load-balancer/http/contract"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
)

// Handshake admission keeps current, peak and rejection counters distinct across views and backend failure.
func TestHandshakeLimitProjectionParityAndRetainedPeak(t *testing.T) {
	definition := projectionScenario()
	mode, limit := scenariomodels.SourceSYNOnly, uint32(1)
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.Backends[0].Protection = &scenariomodels.ProtectionConfig{HandshakeLimit: &limit}
		state.Workload.ClientGroups = []scenariomodels.ClientGroup{{ID: "attack", SourceMode: &mode, Count: 3}}
	})
	world := projectionWorld(t, definition)
	legacyProjector := NewProjector("handshake")
	aggregateProjector := NewAggregateProjector("handshake")
	var firstDefinition *contract.TopologyDocument
	var firstDefinitionJSON string
	for _, phase := range []struct {
		name      string
		at        time.Duration
		stop      bool
		current   uint32
		peak      uint32
		dropCount string
	}{
		{name: "before delivery", dropCount: "0"},
		{name: "full backlog", at: time.Millisecond, current: 1, peak: 1, dropCount: "2"},
		{name: "backend failure", at: time.Millisecond, stop: true, peak: 1, dropCount: "2"},
	} {
		if phase.stop {
			if err := world.StopBackend("one"); err != nil {
				t.Fatal(err)
			}
		}
		advanceProjection(t, world, phase.at)
		result := BuildResult(world, 0).State.Servers[0].Server
		legacy := project(t, legacyProjector, world)
		aggregate, document, err := BuildAggregateSnapshot(world, aggregateProjector, RunState{Status: "running"})
		if err != nil {
			t.Fatal(err)
		}
		if firstDefinition == nil {
			if document == nil {
				t.Fatal("first handshake sample omitted graph definitions")
			}
			firstDefinition, firstDefinitionJSON = document, jsonProjection(t, document)
		} else if document != nil || aggregate.Topology.Revision != firstDefinition.Revision ||
			jsonProjection(t, firstDefinition) != firstDefinitionJSON {
			t.Fatalf("dynamic handshake counters revised or mutated graph definitions during %s", phase.name)
		}
		if result.MaxHalfOpen != 1 || result.HalfOpenConnections != phase.current || result.PeakHalfOpenConnections != phase.peak ||
			result.Admission == nil || result.Admission.HandshakeLimitDroppedPackets != phase.dropCount {
			t.Fatalf("CLI handshake values during %s: max=%d current=%d peak=%d admission=%+v", phase.name,
				result.MaxHalfOpen, result.HalfOpenConnections, result.PeakHalfOpenConnections, result.Admission)
		}
		for _, server := range []contract.TelemetryServer{legacy.Servers[0], aggregate.Servers[0]} {
			if server.MaxHalfOpen != result.MaxHalfOpen || server.HalfOpenConnections != result.HalfOpenConnections ||
				server.PeakHalfOpenConnections != result.PeakHalfOpenConnections || server.Admission == nil ||
				server.Admission.HandshakeLimitDroppedPackets != phase.dropCount {
				t.Fatalf("live handshake counters disagreed with CLI during %s: %+v", phase.name, server)
			}
		}
		details, found, err := BuildInspection(world, contract.InspectionTarget{Kind: "backend", ID: "one"})
		if err != nil || !found {
			t.Fatalf("handshake inspection unavailable: found=%v, error=%v", found, err)
		}
		inspectionMetrics := make(map[string]json.Number)
		for _, metric := range details.Node.Metrics {
			if metric.ExactValue != nil {
				inspectionMetrics[metric.Key] = *metric.ExactValue
			}
		}
		// The configured cap is static in graph definitions and self-contained in inspection.
		for _, definitions := range [][]contract.TopologyMetricDefinition{
			legacyProjector.document.Nodes[1].Metrics, firstDefinition.Nodes[1].Metrics,
		} {
			foundLimit := false
			for _, metric := range definitions {
				if metric.Key == "maxHalfOpen" && metric.ExactValue != nil && metric.ExactValue.String() == "1" {
					foundLimit = true
				}
			}
			if !foundLimit {
				t.Fatal("graph definition omitted its exact configured handshake cap")
			}
		}
		if inspectionMetrics["maxHalfOpen"].String() != "1" {
			t.Fatal("backend inspection omitted its exact configured handshake cap")
		}
		for _, metrics := range []map[string]json.Number{
			legacy.Topology.Nodes[1].ExactMetrics, aggregate.Topology.Nodes[1].ExactMetrics, inspectionMetrics,
		} {
			for key, expected := range map[string]string{
				"halfOpenConnections":          strconv.FormatUint(uint64(phase.current), 10),
				"peakHalfOpenConnections":      strconv.FormatUint(uint64(phase.peak), 10),
				"handshakeLimitDroppedPackets": phase.dropCount,
			} {
				if metrics[key].String() != expected {
					t.Fatalf("handshake metric %s during %s = %q, want %q", key, phase.name, metrics[key], expected)
				}
			}
		}
		result.MaxHalfOpen, result.PeakHalfOpenConnections = 99, 99
		result.Admission.HandshakeLimitDroppedPackets = "999"
		if legacy.Servers[0].Admission.HandshakeLimitDroppedPackets != phase.dropCount ||
			aggregate.Servers[0].Admission.HandshakeLimitDroppedPackets != phase.dropCount {
			t.Fatal("public handshake projection values shared mutable admission storage")
		}
		fresh := BuildResult(world, 0).State.Servers[0].Server
		if fresh.MaxHalfOpen != 1 || fresh.PeakHalfOpenConnections != phase.peak ||
			fresh.Admission.HandshakeLimitDroppedPackets != phase.dropCount {
			t.Fatal("editing a public projection changed World handshake counters")
		}
	}
}
