package simulation

import (
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/nodes/balancer"
	"load-balancer/internal/test-support/packet-transport"
)

func testClientOutput(receive func(*packetmodel.Packet)) *balancer.PacketOutput {
	return balancer.NewPacketOutput(
		packettransport.ImmediatePacketLink{},
		packettransport.PacketReceiverFunc(receive),
		balancer.OutputToClient,
	)
}

func testBackendOutput(receive func(*packetmodel.Packet)) *balancer.PacketOutput {
	return balancer.NewPacketOutput(
		packettransport.ImmediatePacketLink{},
		packettransport.PacketReceiverFunc(receive),
		balancer.OutputToBackend,
	)
}
