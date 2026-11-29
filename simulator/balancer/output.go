package balancer

import (
	"load-balancer/client"
	"load-balancer/model"
	"load-balancer/network"
)

// OutputDirection tells whether an LB exit leads to a client or a backend.
type OutputDirection uint8

const (
	OutputToClient OutputDirection = iota + 1
	OutputToBackend
)

// PacketOutput binds one outgoing queue to its receiver and direction.
// It stays with that endpoint instance, even if a replacement reuses its ID.
type PacketOutput struct {
	link      network.PacketTransmitter
	receiver  network.PacketReceiver
	direction OutputDirection
}

// NewPacketOutput connects an LB exit, such as the queue leading to backend 1.
// The binding stays unchanged; the queue handles bandwidth, drops and retirement.
func NewPacketOutput(
	link network.PacketTransmitter,
	receiver network.PacketReceiver,
	direction OutputDirection,
) *PacketOutput {
	output := &PacketOutput{
		link:      link,
		receiver:  receiver,
		direction: direction,
	}
	if !output.validFor(OutputToClient) && !output.validFor(OutputToBackend) {
		panic("balancer: output requires a queue, receiver and valid direction")
	}
	return output
}

// validFor checks that a registration uses a complete output in the right direction.
func (output *PacketOutput) validFor(direction OutputDirection) bool {
	return output != nil && output.link != nil && output.receiver != nil &&
		output.direction == direction
}

// transmit enqueues the same packet; the receiver runs only after network delivery.
func (output *PacketOutput) transmit(packet *model.Packet, cl *client.Client) {
	var owner network.PacketOwner
	if output.direction == OutputToBackend {
		// Many clients share this output, so retain the client behind this packet.
		owner = cl
	}

	network.TransmitPacket(output.link, packet, output.receiver, owner)
}
