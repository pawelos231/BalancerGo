package simulation

import (
	"context"
	"testing"
	"time"

	scenariomodels "load-balancer/internal/experiment/scenario/models"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
)

// Only backend-facing links congest. ACK return paths remain unconstrained,
// so CE feedback can slow clients without losing the transfer's payload.
func ecnScenario() scenariomodels.Scenario {
	input := baseScenario()
	input.Fixed.Execution.Duration = 10 * time.Second
	input.Fixed.Execution.MaxEvents = 1_000_000
	input.Fixed.TCP.ECNEnabled = scenarioRuntimeValue(true)
	editInitialState(&input, func(state *scenariomodels.StateConfig) { state.Workload.ClientGroups[0].Count = 4 })
	input.Fixed.Workload.Defaults = scenariomodels.StreamConfig{Bytes: 32 * 1024, PacketGap: 5 * time.Millisecond}
	editInitialState(&input, func(state *scenariomodels.StateConfig) {
		state.Resources.Backends = state.Resources.Backends[:1]

		state.Resources.Backends[0].Network.FromLoadBalancer = scenariomodels.LinkPatch{
			BandwidthBitsPerSecond:      scenarioRuntimeValue(int64(1_000_000)),
			QueueCapacity:               scenarioRuntimeValue(64),
			QueuePolicy:                 scenarioRuntimeValue("threshold"),
			CongestionThresholdPercent:  scenarioRuntimeValue(25.0),
			CongestionSignalProbability: scenarioRuntimeValue(1.0),
		}
	})
	return input
}

func TestECNTransferThroughWorldQueues(t *testing.T) {
	for _, mode := range []string{"reno", "newReno", "tahoe", "cubic"} {
		t.Run(mode, func(t *testing.T) {
			input := ecnScenario()
			input.Fixed.TCP.CongestionControl.Mode = scenarioRuntimeValue(mode)
			world := newTimelineWorld(t, input)
			if err := world.Advance(context.Background(), world.EndTime()); err != nil {
				t.Fatal(err)
			}
			info := world.Info()
			wantBytes := uint64(4 * 32 * 1024)
			if info.CompletedStreams != 4 || info.Payload.ReceivedBytes != wantBytes || info.Payload.AcknowledgedBytes != wantBytes {
				t.Fatalf("payload did not finish: completed=%d payload=%+v", info.CompletedStreams, info.Payload)
			}
			var marks, drops, responses uint64
			world.VisitLinks(func(link LinkObservation) {
				marks += link.Stats.ECNMarkedPackets
				drops += link.Stats.QueueDroppedPackets
			})
			world.VisitClients(func(client ClientObservation) {
				responses += client.State.ECN.ECNResponseCount
				if !client.State.ECN.Negotiated || client.State.Transfer.Status != tcp.TransferSucceeded {
					t.Fatalf("client did not negotiate and complete: %+v", client.State)
				}
			})
			if marks == 0 || responses == 0 {
				t.Fatalf("marks=%d window reductions=%d queue drops=%d", marks, responses, drops)
			}
		})
	}
}

// NotECT control packets can drop at dequeue; TCP retries still complete the transfer.
func TestSojournECNFeedbackThroughWorldQueues(t *testing.T) {
	input := ecnScenario()
	input.Fixed.Workload.Defaults.PacketGap = 0
	editInitialState(&input, func(state *scenariomodels.StateConfig) {
		patch := &state.Resources.Backends[0].Network.FromLoadBalancer
		patch.QueuePolicy = scenarioRuntimeValue("sojournThreshold")
		patch.CongestionSojournThreshold = scenarioRuntimeValue(time.Millisecond)
		patch.CongestionSignalProbability = scenarioRuntimeValue(0.75)
	})
	world := newTimelineWorld(t, input)
	if err := world.Advance(context.Background(), world.EndTime()); err != nil {
		t.Fatal(err)
	}
	var marks, drops, responses uint64
	world.VisitLinks(func(link LinkObservation) {
		marks += link.Stats.ECNMarkedPackets
		drops += link.Stats.CongestionDroppedPackets
	})
	world.VisitClients(func(client ClientObservation) { responses += client.State.ECN.ECNResponseCount })
	info := world.Info()
	if marks == 0 || responses == 0 || drops == 0 || info.CompletedStreams != 4 || info.Payload.AcknowledgedBytes != 4*32*1024 {
		t.Fatalf("sojourn ECN feedback marks=%d responses=%d drops=%d completed=%d payload=%+v", marks, responses, drops, info.CompletedStreams, info.Payload)
	}
}

// A mark belongs to the packet copy crossing the queue, not the sender's original.
// A later marked hop preserves CE without counting a second local transition.
func TestECNMetadataSurvivesHops(t *testing.T) {
	world := newTimelineWorld(t, baseScenario())
	config := scenariomodels.LinkConfig{
		BandwidthBitsPerSecond: 8_000, QueueCapacity: 2,
		QueuePolicy: "threshold", CongestionThresholdPercent: 0, CongestionSignalProbability: 1,
	}
	first := world.addLink("test/first", "a", "b", config)
	second := world.addLink("test/second", "b", "c", config)
	// Occupy both transmitters so the test packet must join each waiting FIFO.
	first.Transmit(1, func() {})
	second.Transmit(100, func() {})
	original := packetmodel.Packet{Size: 1, ECN: packetmodel.ECN{Codepoint: packetmodel.ECT1}}
	var received packetmodel.Packet
	transmitTestPacket(first, original, func(packet packetmodel.Packet) {
		transmitTestPacket(second, packet, func(packet packetmodel.Packet) { received = packet })
	})
	if err := world.Advance(context.Background(), time.Second); err != nil {
		t.Fatal(err)
	}
	if received.ECN.Codepoint != packetmodel.CE || original.ECN.Codepoint != packetmodel.ECT1 ||
		first.Stats().ECNMarkedPackets != 1 || second.Stats().ECNMarkedPackets != 0 {
		t.Fatalf("original=%+v received=%+v first=%+v second=%+v", original.ECN, received.ECN, first.Stats(), second.Stats())
	}
}
