package simulation

import (
	"load-balancer/client"
	"load-balancer/model"
	"load-balancer/network"
)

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

// AllowsDelivery rechecks the original backend and client after backend CPU work.
// The target is shared by that backend; only the packet's owner changes per call.
func (target *deliveryTarget) AllowsDelivery(owner model.PacketOwner) bool {
	originalClient, _ := owner.(*client.Client)
	return target.backend.present && target.world.lb.HasClient(originalClient)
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
		network.TransmitPacket(s.clientIngress, packet, target.next, nil)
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
			network.TransmitPacket(s.backendIngress, packet, target.next, owner)
		}
	case deliveryBackendIngress:
		originalClient, _ := owner.(*client.Client)
		if target.backend.present && s.lb.HasClient(originalClient) {
			s.lb.HandleServerPacket(target.backend.server, packet)
		}
	case deliveryBackendOutput:
		originalClient, _ := owner.(*client.Client)
		if target.backend.present && s.lb.HasClient(originalClient) {
			target.backend.server.HandleOwnedPacket(packet, owner)
		}
	default:
		panic("simulation: unknown packet delivery target")
	}
}
