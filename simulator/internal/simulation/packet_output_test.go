package simulation

import (
	"load-balancer/balancer"
	"load-balancer/internal/testsupport/packettransport"
	"load-balancer/model"
)

func testClientOutput(receive func(*model.Packet)) *balancer.PacketOutput {
	return balancer.NewPacketOutput(
		packettransport.ImmediatePacketLink{},
		packettransport.PacketReceiverFunc(receive),
		balancer.OutputToClient,
	)
}

func testBackendOutput(receive func(*model.Packet)) *balancer.PacketOutput {
	return balancer.NewPacketOutput(
		packettransport.ImmediatePacketLink{},
		packettransport.PacketReceiverFunc(receive),
		balancer.OutputToBackend,
	)
}
