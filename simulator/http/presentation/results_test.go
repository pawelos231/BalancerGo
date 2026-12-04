package presentation

import (
	"testing"
	"time"

	"load-balancer/http/contract"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	tcp2 "load-balancer/internal/network/protocols/tcp"
)

// Explicit LB route cleanup and a later backend stop retain the client's measured RTT.
func TestResultRetainsClientTimingAfterRouteCleanupAndBackendStop(t *testing.T) {
	definition := projectionScenario()
	editInitialState(&definition, func(state *scenariomodels.StateConfig) { state.Workload.ClientGroups[0].Count = 1 })
	definition.Fixed.Workload.Defaults = scenariomodels.StreamConfig{
		Bytes:     64,
		PacketGap: time.Millisecond,
	}
	world := projectionWorld(t, definition)

	// The handshake has finished; the deliberate pause keeps payload unsent.
	advanceProjection(t, world, time.Millisecond)
	live := BuildResult(world, 0)
	if len(live.State.Servers) != 1 || len(live.State.Servers[0].Clients) != 1 {
		t.Fatal("expected one currently routed client")
	}
	if len(live.ClientTimings) != 1 {
		t.Fatal("expected one created client's timing")
	}
	handshakeTiming := live.ClientTimings[0].RTO
	if handshakeTiming.Samples != 1 || handshakeTiming.LatestRTTSeconds <= 0 {
		t.Fatalf("handshake timing = %+v", handshakeTiming)
	}

	// Finish the transfer, then clear only the LB's routes and stop the backend locally.
	advanceProjection(t, world, 10*time.Millisecond)
	world.ClearConnections()
	if err := world.StopBackend("one"); err != nil {
		t.Fatal(err)
	}
	finished := BuildResult(world, 0)
	if finished.CompletedStreams != 1 || len(finished.State.Servers) != 1 ||
		finished.State.Servers[0].Server.Active || len(finished.State.Servers[0].Clients) != 0 {
		t.Fatal("expected a completed transfer and a retained stopped backend without LB routes")
	}
	if len(finished.ClientTimings) != 1 {
		t.Fatal("completed client's timing disappeared")
	}

	timing := finished.ClientTimings[0]
	if timing.ClientID != "client/clients/0" || timing.RTO.Samples != 2 {
		t.Fatalf("retained client timing = %+v", timing)
	}
	if timing.RTO.LatestRTTSeconds <= 0 || timing.RTO.SmoothedRTTSeconds <= 0 ||
		timing.RTO.RTTVariationSeconds <= 0 || timing.RTO.BaseRTOSeconds != 0.2 ||
		timing.RTO.CurrentRTOSeconds != 0.2 {
		t.Fatalf("retained RTT estimates = %+v", timing.RTO)
	}
}

// A report records the selected SACK profile even before connections start.
func TestResultRecordsSACKConfiguration(t *testing.T) {
	definition := projectionScenario()
	enabled := true
	definition.Fixed.TCP.SACKEnabled = &enabled
	world := projectionWorld(t, definition)

	if !world.Info().SACKEnabled || !BuildResult(world, 0).TCP.SACKEnabled {
		t.Fatal("the effective SACK setting was lost from the report")
	}
}

// Reports show resolved defaults and explicit settings, including disabled cleanup.
func TestResultReportsEffectiveTimerConfiguration(t *testing.T) {
	fixedMode := "fixed"
	backoff := false
	initial := 250 * time.Millisecond
	minimum := 100 * time.Millisecond
	maximum := 2 * time.Second
	disabledIdle := time.Duration(0)
	halfOpenIdle := 750 * time.Millisecond
	establishedIdle := 3 * time.Second
	closingIdle := 1250 * time.Millisecond
	receiveBuffer := 4096

	tests := []struct {
		name        string
		tcp         scenariomodels.TCPConfig
		halfOpen    *time.Duration
		established *time.Duration
		closing     *time.Duration
		reset       *time.Duration
		wantTCP     contract.TCPConfig
		wantLB      contract.LBIdleTimeoutConfig
	}{
		{
			name: "omitted defaults",
			wantTCP: contract.TCPConfig{
				ReceiveBufferBytes: 65535,
				MSSBytes:           tcp2.DefaultMSSBytes,
				DelayedACK:         contract.DelayedACKConfig{SegmentsPerACK: 2, MaxDelay: 40 * time.Millisecond},
				CongestionControl: contract.CongestionConfig{
					Mode: "reno", FastRetransmit: true, CubicFastConvergence: true,
					InitialWindowSegments: 4, InitialSlowStartThresholdBytes: 65535,
				},
				RTO: contract.RTOConfig{
					Mode:                  "adaptive",
					ExponentialBackoff:    true,
					InitialTimeoutSeconds: 1,
					MinimumTimeoutSeconds: 0.2,
					MaximumTimeoutSeconds: 60,
				},
				ClientIdleTimeoutSeconds:          20,
				BackendHalfOpenIdleTimeoutSeconds: 5,
			},
			wantLB: contract.LBIdleTimeoutConfig{
				HalfOpenIdleTimeoutSeconds:    5,
				EstablishedIdleTimeoutSeconds: 50,
				ClosingIdleTimeoutSeconds:     120,
				ResetIdleTimeoutSeconds:       10,
			},
		},
		{
			name: "explicit fixed profile",
			tcp: scenariomodels.TCPConfig{
				ReceiveBufferBytes: &receiveBuffer,
				RTO: scenariomodels.RTOConfig{
					Mode:               &fixedMode,
					ExponentialBackoff: &backoff,
					InitialTimeout:     &initial,
					MinimumTimeout:     &minimum,
					MaximumTimeout:     &maximum,
				},
				ClientIdleTimeout: &disabledIdle,
			},
			halfOpen:    &halfOpenIdle,
			established: &establishedIdle,
			closing:     &closingIdle,
			reset:       &disabledIdle,
			wantTCP: contract.TCPConfig{
				ReceiveBufferBytes: receiveBuffer,
				MSSBytes:           tcp2.DefaultMSSBytes,
				DelayedACK:         contract.DelayedACKConfig{SegmentsPerACK: 2, MaxDelay: 40 * time.Millisecond},
				CongestionControl: contract.CongestionConfig{
					Mode: "reno", FastRetransmit: true, CubicFastConvergence: true,
					InitialWindowSegments: 4, InitialSlowStartThresholdBytes: 65535,
				},
				RTO: contract.RTOConfig{
					Mode:                  "fixed",
					ExponentialBackoff:    false,
					InitialTimeoutSeconds: 0.25,
					MinimumTimeoutSeconds: 0.1,
					MaximumTimeoutSeconds: 2,
				},
				ClientIdleTimeoutSeconds:          0,
				BackendHalfOpenIdleTimeoutSeconds: 5,
			},
			wantLB: contract.LBIdleTimeoutConfig{
				HalfOpenIdleTimeoutSeconds:    0.75,
				EstablishedIdleTimeoutSeconds: 3,
				ClosingIdleTimeoutSeconds:     1.25,
				ResetIdleTimeoutSeconds:       0,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			definition := projectionScenario()
			definition.Fixed.TCP = test.tcp
			editInitialState(&definition, func(state *scenariomodels.StateConfig) {
				state.Resources.LoadBalancer.MappingTimeouts.HalfOpenIdleTimeout = test.halfOpen

				state.Resources.LoadBalancer.MappingTimeouts.EstablishedIdleTimeout = test.established

				state.Resources.LoadBalancer.MappingTimeouts.ClosingIdleTimeout = test.closing

				state.Resources.LoadBalancer.MappingTimeouts.ResetIdleTimeout = test.reset
			})
			world := projectionWorld(t, definition)

			// No advancement is needed: effective settings exist before clients start.
			result := BuildResult(world, 0)
			if result.TCP != test.wantTCP {
				t.Fatalf("TCP configuration = %+v, want %+v", result.TCP, test.wantTCP)
			}
			if result.LBIdleTimeouts != test.wantLB {
				t.Fatalf("LB idle limits = %+v, want %+v", result.LBIdleTimeouts, test.wantLB)
			}
		})
	}
}
