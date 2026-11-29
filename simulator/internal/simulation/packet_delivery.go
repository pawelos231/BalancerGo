package simulation

import (
	"load-balancer/client"
	"load-balancer/model"
	"load-balancer/network"
)

// packetTransmitter lets each queue carry network metadata without knowing TCP.
type packetTransmitter interface {
	TransmitDelivery(int, network.ECNState, network.PacketDelivery) bool
}

// transmitPacket passes the same read-only packet through each hop.
// Only a header change, such as a new CE mark, needs a separate packet copy.
func transmitPacket(
	link packetTransmitter,
	packet *model.Packet,
	receiver network.PacketReceiver,
	owner network.PacketOwner,
) bool {
	state := network.Capable
	switch packet.ECN.Codepoint {
	case model.NotECT:
		state = network.NotCapable
	case model.CE:
		state = network.AlreadyMarked
	}

	return link.TransmitDelivery(packet.WireSize(), state, network.PacketDelivery{
		Packet:   packet,
		Receiver: receiver,
		Owner:    owner,
	})
}

type deliveryKind uint8

const (
	deliveryClientAccess deliveryKind = iota
	deliveryClientIngress
	deliveryClientOutput
	deliveryBackendReturn
	deliveryBackendIngress
	deliveryBackendOutput
)

// A target belongs to one endpoint and hop for that endpoint's entire lifetime.
// Backend packets carry their original client separately, since each packet may
// belong to a different connection even while sharing the same physical path.
type deliveryTarget struct {
	world   *World
	client  *client.Client
	backend *runtimeBackend
	next    *deliveryTarget
	kind    deliveryKind
}

func (target *deliveryTarget) DeliverPacket(
	packet *model.Packet,
	owner network.PacketOwner,
	marked bool,
) {
	if marked && packet.ECN.Codepoint != model.CE {
		// This physical copy gets CE; a delayed duplicate keeps its original header.
		updated := *packet
		updated.ECN.Codepoint = model.CE
		packet = &updated
	}
	s := target.world
	switch target.kind {
	case deliveryClientAccess:
		transmitPacket(s.clientIngress, packet, target.next, nil)
	case deliveryClientIngress:
		if s.lb.HasClient(target.client) {
			s.lb.HandleClientPacket(packet)
		}
	case deliveryClientOutput:
		if s.lb.HasClient(target.client) {
			target.client.HandlePacket(*packet)
		}
	case deliveryBackendReturn:
		if target.backend.present {
			transmitPacket(s.backendIngress, packet, target.next, owner)
		}
	case deliveryBackendIngress:
		originalClient, _ := owner.(*client.Client)
		if target.backend.present && s.lb.HasClient(originalClient) {
			s.lb.HandleServerPacket(target.backend.server, packet)
		}
	case deliveryBackendOutput:
		originalClient, _ := owner.(*client.Client)
		if target.backend.present && s.lb.HasClient(originalClient) {
			target.backend.server.HandlePacketIf(packet, func() bool {
				return target.backend.present && s.lb.HasClient(originalClient)
			})
		}
	default:
		panic("simulation: unknown packet delivery target")
	}
}
