package balancer

import (
	network "load-balancer/internal/network/links"
	"load-balancer/nodes/balancer/internal/output"
)

// OutputDirection tells whether an LB exit leads to a client or a backend.
type OutputDirection = output.Direction

const (
	OutputToClient  = output.ToClient
	OutputToBackend = output.ToBackend
)

// PacketOutput binds an outgoing queue to the endpoint that receives its packets.
type PacketOutput = output.PacketOutput

// NewPacketOutput connects an LB exit, such as the queue leading to backend 1.
func NewPacketOutput(
	link network.PacketTransmitter,
	receiver network.PacketReceiver,
	direction OutputDirection,
) *PacketOutput {
	return output.New(link, receiver, direction)
}
