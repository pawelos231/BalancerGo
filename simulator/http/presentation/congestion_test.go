package presentation

import (
	"testing"
	"time"

	"load-balancer/http/contract"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/experiment/simulation"
	"load-balancer/internal/network/protocols/tcp"
)

// Each mode projects its actual sender state; reports retain it after routes disappear.
func TestCongestionProjectionAndRetainedReport(t *testing.T) {
	tests := []struct {
		name      string
		mode      string
		segments  int
		threshold uint64
	}{
		{name: "defaults", mode: "reno", segments: 4, threshold: 65535},
		{name: "custom Reno", mode: "reno", segments: 2, threshold: 4096},
		{name: "NewReno", mode: "newReno", segments: 2, threshold: 4096},
		{name: "Tahoe", mode: "tahoe", segments: 2, threshold: 4096},
		{name: "CUBIC", mode: "cubic", segments: 2, threshold: 4096},
		{name: "disabled", mode: "none", segments: 7, threshold: 8192},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			definition := projectionScenario()
			definition.Fixed.Network.Defaults.PacketTravelTime = 5 * time.Millisecond
			editInitialState(&definition, func(state *scenariomodels.StateConfig) { state.Workload.ClientGroups[0].Count = 1 })
			definition.Fixed.Workload.Defaults = scenariomodels.StreamConfig{Bytes: 8 * tcp.SEGMENT_SIZE}
			if test.name != "defaults" {
				definition.Fixed.TCP.CongestionControl = scenariomodels.CongestionConfig{
					Mode:                           &test.mode,
					InitialWindowSegments:          &test.segments,
					InitialSlowStartThresholdBytes: &test.threshold,
				}
			}
			world := projectionWorld(t, definition)

			// The handshake has returned, but the first data ACK is still travelling.
			advanceProjection(t, world, 25*time.Millisecond)
			var native tcp.CongestionState
			world.VisitClients(func(client simulation.ClientObservation) {
				native = client.State.Congestion
			})
			if native.BytesInFlight == 0 {
				t.Fatal("expected payload awaiting an ACK")
			}
			sample := project(t, NewProjector("congestion"), world)
			var clientMetrics map[string]float64
			var phase string
			for _, node := range sample.Topology.Nodes {
				if node.ID == "client/clients/0" {
					clientMetrics = node.Metrics
					phase = node.TCPPhase
				}
			}
			if phase != native.Phase {
				t.Fatalf("projected TCP phase = %q, want %q", phase, native.Phase)
			}
			if clientMetrics["bytesInFlight"] != float64(native.BytesInFlight) {
				t.Fatalf("projected flight = %v, native = %+v", clientMetrics, native)
			}

			// Disabled control omits both limits instead of showing a misleading zero.
			for key, want := range map[string]uint64{
				"congestionWindowBytes":   native.CongestionWindowBytes,
				"slowStartThresholdBytes": native.SlowStartThresholdBytes,
			} {
				value, exists := clientMetrics[key]
				if exists != (test.mode != "none") || (exists && value != float64(want)) {
					t.Fatalf("projected %s = %v, present = %v, native = %+v", key, value, exists, native)
				}
			}

			// Report configuration records resolved defaults as well as custom/none settings.
			result := BuildResult(world, 0)
			wantConfig := contract.CongestionConfig{
				Mode:                           test.mode,
				FastRetransmit:                 test.mode != "none",
				CubicFastConvergence:           true,
				InitialWindowSegments:          test.segments,
				InitialSlowStartThresholdBytes: test.threshold,
			}
			info := world.Info().CongestionControl
			if result.TCP.CongestionControl.FastRetransmit != info.FastRetransmit {
				t.Fatal("the report changed the resolved fast-retransmit setting")
			}
			if result.TCP.CongestionControl != wantConfig || string(info.Mode) != test.mode ||
				info.InitialWindowSegments != test.segments ||
				info.InitialSlowStartThresholdBytes != test.threshold {
				t.Fatalf("reported config = %+v, world config = %+v", result.TCP.CongestionControl, info)
			}

			advanceProjection(t, world, world.EndTime())
			world.ClearConnections()
			if err := world.StopBackend("one"); err != nil {
				t.Fatal(err)
			}
			finished := BuildResult(world, 0)
			if finished.CompletedStreams != 1 || len(finished.State.Servers) != 1 ||
				finished.State.Servers[0].Server.Active || len(finished.State.Servers[0].Clients) != 0 ||
				len(finished.ClientCongestion) != 1 {
				t.Fatalf("completed report lost the client: %+v", finished.ClientCongestion)
			}
			retained := finished.ClientCongestion[0]
			if retained.ClientID != "client/clients/0" || retained.State.Mode != test.mode ||
				retained.State.BytesInFlight != 0 {
				t.Fatalf("retained sender state = %+v", retained)
			}
			if test.mode != "none" && retained.State.CongestionWindowBytes == 0 {
				t.Fatal("completed client's congestion window disappeared")
			}
		})
	}
}

// Recovery is displayed with its real counters, not inferred from the window size.
// Three duplicate ACKs and two earlier fast retries must survive the DTO mapping.
func TestFastRecoveryCountersAreProjectedWithoutLosingTheirMeaning(t *testing.T) {
	native := tcp.CongestionState{
		Mode:                    tcp.CongestionReno,
		Phase:                   "fastRecovery",
		CongestionWindowBytes:   7 * tcp.SEGMENT_SIZE,
		SlowStartThresholdBytes: 4 * tcp.SEGMENT_SIZE,
		BytesInFlight:           8 * tcp.SEGMENT_SIZE,
		DuplicateACKs:           3,
		FastRetransmissions:     2,
	}
	client := simulation.ClientObservation{
		State: tcp.ClientState{Congestion: native},
	}
	metrics := metricValues(clientMetrics(client))
	for key, want := range map[string]float64{
		"duplicateACKs":       3,
		"fastRetransmissions": 2,
	} {
		if value, present := metrics[key]; !present || value != want {
			t.Fatalf("projected %s = %v, present = %v, want %v", key, value, present, want)
		}
	}

	reported := congestionState(native)
	if reported.Phase != native.Phase || reported.DuplicateACKs != 3 || reported.FastRetransmissions != 2 {
		t.Fatalf("reported recovery state = %+v", reported)
	}
}
