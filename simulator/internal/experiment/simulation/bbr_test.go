package simulation

import (
	"context"
	"testing"
	"time"

	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/network/protocols/tcp"
)

// A 1 MB/s backend-facing bottleneck must bound observed throughput and BtlBw;
// the sender learns it from delivered payload rather than reading link settings.
func TestBBRv1LearnsWorldBottleneckAndCompletesTransfer(t *testing.T) {
	input := payloadScenario()
	input.Fixed.Execution.Duration = 6 * time.Second
	input.Fixed.Execution.MaxEvents = 1_000_000
	input.Fixed.TCP.CongestionControl.Mode = scenarioRuntimeValue("bbr")
	input.Fixed.TCP.SACKEnabled = scenarioRuntimeValue(true)
	input.Fixed.TCP.WindowScaling = scenarioRuntimeValue(true)
	input.Fixed.TCP.ReceiveBufferBytes = scenarioRuntimeValue(262144)
	input.Fixed.Workload.Defaults.Bytes = 2 * 1024 * 1024
	input.Fixed.Workload.Defaults.PacketGap = 0
	editInitialState(&input, func(state *scenariomodels.StateConfig) {
		state.Workload.ClientGroups = state.Workload.ClientGroups[:1]
		state.Workload.ClientGroups[0].Count = 1
		state.Resources.Backends[0].Network.FromLoadBalancer = scenariomodels.LinkPatch{
			BandwidthBitsPerSecond: scenarioRuntimeValue(int64(8_000_000)),
			QueueCapacity:          scenarioRuntimeValue(128),
		}
	})
	world := newTimelineWorld(t, input)
	if err := world.Advance(context.Background(), world.EndTime()); err != nil {
		t.Fatal(err)
	}
	if info := world.Info(); info.CompletedStreams != 1 || info.Payload.AcknowledgedBytes != 2*1024*1024 {
		t.Fatalf("BBR bottleneck transfer did not finish: %+v", info)
	}
	world.VisitClients(func(client ClientObservation) {
		state := client.State
		if state.Transfer.Status != tcp.TransferSucceeded || state.Congestion.BBR == nil {
			t.Fatalf("BBRv1 state missing: %+v", state)
		}
		model := state.Congestion.BBR
		if model.BandwidthBytesPerSecond < 500_000 || model.BandwidthBytesPerSecond > 1_100_000 ||
			model.MinRTT <= 0 || state.Transfer.PayloadDuration < 2*time.Second {
			t.Fatalf("BBRv1 did not learn the constrained path: model=%+v transfer=%+v", model, state.Transfer)
		}
		if state.Congestion.Phase != "probeBW" {
			t.Fatalf("BBRv1 did not leave STARTUP/DRAIN: %s", state.Congestion.Phase)
		}
	})
}
