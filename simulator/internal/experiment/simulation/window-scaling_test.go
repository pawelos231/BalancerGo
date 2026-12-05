package simulation

import (
	"context"
	"testing"
	"time"

	scenariomodels "load-balancer/internal/experiment/scenario/models"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
)

// Scenario configuration reaches both real endpoints; scaled ACKs grant a wide
// flight through the existing LB, network queues, and host transport wrappers.
func TestWindowScalingTransferThroughWorld(t *testing.T) {
	input := payloadScenario()
	input.Fixed.TCP.WindowScaling = scenarioRuntimeValue(true)
	input.Fixed.TCP.ReceiveBufferBytes = scenarioRuntimeValue(131072)
	input.Fixed.TCP.CongestionControl.Mode = scenarioRuntimeValue("none")
	input.Fixed.TCP.CongestionControl.FastRetransmit = scenarioRuntimeValue(false)
	input.Fixed.Workload.Defaults.Bytes = 300000
	input.Fixed.Workload.Defaults.PacketGap = 0
	input.Fixed.Network.Defaults.QueueCapacity = 1024
	editInitialState(&input, func(state *scenariomodels.StateConfig) {
		state.Workload.ClientGroups = state.Workload.ClientGroups[:1]
		state.Workload.ClientGroups[0].Count = 1
	})
	world := newTimelineWorld(t, input)
	backend := world.lb.GetServers()[0]
	returnLink := scenarioRuntimeLink(t, world, BackendNodeID(backend.ID), LoadBalancerNodeID)
	var synAck, scaledACK bool
	backend.SetSender(func(packet packetmodel.Packet) {
		if packet.Flag&packetmodel.FlagSYN != 0 {
			synAck = packet.WindowScalePermitted && packet.WindowScale == 2 && packet.ReceiveWindowBytes == 65535
		} else if packet.Flag&packetmodel.FlagACK != 0 && packet.Ack > 1 {
			scaledACK = scaledACK || packet.ReceiveWindowBytes == 32768
		}
		originalClient := world.lb.GetClient(*packet.Key)
		returnLink.Link.Transmit(packet.WireSize(), func() {
			if !world.lb.HasClient(originalClient) {
				return
			}
			world.backendIngress.Transmit(packet.WireSize(), func() {
				if world.lb.HasClient(originalClient) {
					world.lb.HandleServerPacket(backend, testPacketSnapshot(packet))
				}
			})
		})
	})
	if err := world.Advance(context.Background(), time.Second); err != nil {
		t.Fatal(err)
	}
	info := world.Info()
	if !info.WindowScaling || info.CompletedStreams != 1 ||
		info.Payload.ReceivedBytes != 300000 || info.Payload.AcknowledgedBytes != 300000 || !synAck || !scaledACK {
		t.Fatalf("scaled world transfer: synAck=%t scaledACK=%t info=%+v", synAck, scaledACK, info)
	}
	world.VisitClients(func(client ClientObservation) {
		if client.State.Transfer.Status != tcp.TransferSucceeded {
			t.Fatalf("transfer failed: %+v", client.State.Transfer)
		}
	})
}
