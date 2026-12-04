// Package output binds an LB exit to its destination without owning its queue.
package output

import (
	network "load-balancer/internal/network/links"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/nodes/client"
)

// Direction tells whether an LB exit leads to a client or a backend.
type Direction uint8

const (
	ToClient Direction = iota + 1
	ToBackend
)

// PacketOutput binds one outgoing queue to its receiver and direction.
// It stays with that endpoint instance, even if a replacement reuses its ID.
type PacketOutput struct {
	link      network.PacketTransmitter
	receiver  network.PacketReceiver
	direction Direction
}

// New connects an LB exit, such as the queue leading to backend 1.
// The binding stays unchanged; the queue handles bandwidth, drops and retirement.
func New(
	link network.PacketTransmitter,
	receiver network.PacketReceiver,
	direction Direction,
) *PacketOutput {
	output := &PacketOutput{
		link:      link,
		receiver:  receiver,
		direction: direction,
	}
	if !output.ValidFor(ToClient) && !output.ValidFor(ToBackend) {
		panic("balancer: output requires a queue, receiver and valid direction")
	}
	return output
}

// ValidFor checks that a registration uses a complete output in the right direction.
func (output *PacketOutput) ValidFor(direction Direction) bool {
	return output != nil && output.link != nil && output.receiver != nil &&
		output.direction == direction
}

// Transmit enqueues the same packet; the receiver runs only after network delivery.
func (output *PacketOutput) Transmit(packet *packetmodel.Packet, cl *client.Client) {
	var owner network.PacketOwner
	if output.direction == ToBackend {
		// Many clients share this output, so retain the client behind this packet.
		owner = cl
	}

	network.TransmitPacket(output.link, packet, output.receiver, owner)
}
