// Package packettransport provides synchronous packet transport for isolated tests.
package packettransport

import (
	network "load-balancer/internal/network/links"
	packetmodel "load-balancer/internal/network/packet"
)

// ImmediatePacketLink delivers without scheduling an additional engine event.
type ImmediatePacketLink struct{}

func (ImmediatePacketLink) TransmitDelivery(
	_ int,
	state network.ECNState,
	delivery network.PacketDelivery,
) bool {
	delivery.Receiver.DeliverPacket(delivery.Packet, delivery.Owner, state == network.AlreadyMarked)
	return true
}

// PacketReceiverFunc observes the original packet without changing its ECN state.
type PacketReceiverFunc func(*packetmodel.Packet)

func (receive PacketReceiverFunc) DeliverPacket(
	packet *packetmodel.Packet,
	_ network.PacketOwner,
	_ bool,
) {
	receive(packet)
}
