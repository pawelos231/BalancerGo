package simulation

import (
	"context"
	"testing"
	"time"

	scenariomodels "load-balancer/internal/experiment/scenario/models"
)

// Eight transfers must finish across every routing path, NIC profile and TX policy.
// Reno combines PRR with ECN; BBR uses its supported classic recovery without ECN.
func TestTransportCompositionCompletesAcrossPhysicalProfiles(t *testing.T) {
	for _, congestion := range []string{"reno", "bbr"} {
		for _, mode := range []string{"nat", "dsr", "tunnel"} {
			for _, profile := range []string{"shared", "separate"} {
				for _, policy := range []string{"fifo", "drr", "wfq"} {
					name := congestion + "/" + mode + "/" + profile + "/" + policy
					t.Run(name, func(t *testing.T) {
						input := compositionScenario(congestion)
						input.Fixed.LoadBalancer.ForwardingMode = mode
						input.Fixed.LoadBalancer.InterfaceProfile = profile
						input.Fixed.LoadBalancer.EgressPolicy = policy
						world := newTimelineWorld(t, input)

						if err := world.Advance(context.Background(), world.EndTime()); err != nil {
							t.Fatal(err)
						}

						info := world.Info()
						if info.CompletedStreams != 8 || info.Payload.AcknowledgedBytes != 8*32768 {
							t.Fatalf("completed=%d acknowledged=%d; want 8 transfers and 262144 bytes",
								info.CompletedStreams, info.Payload.AcknowledgedBytes)
						}
						if info.Payload.ReceivedBytes != info.Payload.AcknowledgedBytes {
							t.Fatal("received and acknowledged payload diverged")
						}
					})
				}
			}
		}
	}
}

// A narrow backend path and a finite CPU queue exercise queued packet handoffs.
// Both transports also use scaled receive windows, SACK and delayed ACKs.
func compositionScenario(congestion string) scenariomodels.Scenario {
	input := baseScenario()

	// Non-ECT BBR packets are dropped by AQM, so leave time for RTO recovery.
	input.Fixed.Execution.Duration = 120 * time.Second
	input.Fixed.Execution.MaxEvents = 5_000_000
	input.Fixed.Workload.Defaults.Bytes = 32768
	input.Fixed.TCP.MSSBytes = scenarioRuntimeValue(1460)
	input.Fixed.TCP.ReceiveBufferBytes = scenarioRuntimeValue(1_048_576)
	input.Fixed.TCP.WindowScaling = scenarioRuntimeValue(true)
	input.Fixed.TCP.SACKEnabled = scenarioRuntimeValue(true)
	input.Fixed.TCP.ClientIdleTimeout = scenarioRuntimeValue(time.Duration(0))
	input.Fixed.TCP.DelayedACK.Enabled = scenarioRuntimeValue(true)
	input.Fixed.TCP.DelayedACK.MaxDelay = scenarioRuntimeValue(5 * time.Millisecond)
	input.Fixed.TCP.CongestionControl.Mode = scenarioRuntimeValue(congestion)

	if congestion == "reno" {
		input.Fixed.TCP.ECNEnabled = scenarioRuntimeValue(true)
		input.Fixed.TCP.Recovery = scenarioRuntimeValue("prr")
	}

	input.Fixed.Network.Defaults = scenariomodels.LinkConfig{
		BandwidthBitsPerSecond:      100_000_000,
		PacketTravelTime:            100 * time.Microsecond,
		QueueCapacity:               128,
		QueuePolicy:                 "sojournThreshold",
		CongestionSojournThreshold:  time.Millisecond,
		CongestionSignalProbability: 1,
	}
	editInitialState(&input, func(state *scenariomodels.StateConfig) {
		state.Workload.ClientGroups[0].Count = 8
		state.Resources.LoadBalancer.Ingress = input.Fixed.Network.Defaults
		state.Resources.LoadBalancer.ForwardingBitsPerSecond = 100_000_000
		timeouts := &state.Resources.LoadBalancer.MappingTimeouts
		timeouts.EstablishedIdleTimeout = scenarioRuntimeValue(time.Duration(0))

		for index := range state.Resources.Backends {
			backend := &state.Resources.Backends[index]
			backend.Network.FromLoadBalancer = scenariomodels.LinkPatch{
				BandwidthBitsPerSecond: scenarioRuntimeValue(int64(10_000_000)),
				QueueCapacity:          scenarioRuntimeValue(16),
			}
			backend.Host.PacketProcessingTime = scenarioRuntimeValue(10 * time.Microsecond)
			backend.Host.QueueCapacity = scenarioRuntimeValue(32)
		}
	})
	return input
}
