package presentation

import (
	"load-balancer/http/contract"
	"load-balancer/internal/experiment/simulation"
)

func wireTuple(tuple simulation.WireTuple) contract.WireTuple {
	return contract.WireTuple{
		SourceAddress: tuple.SourceAddress, DestinationAddress: tuple.DestinationAddress,
		SourcePort: tuple.SourcePort, DestinationPort: tuple.DestinationPort,
	}
}

func forwardingPath(path simulation.ForwardingPath) *contract.ForwardingPath {
	result := &contract.ForwardingPath{
		ClientRequest: wireTuple(path.ClientRequest), BackendRequest: wireTuple(path.BackendRequest),
		BackendReply: wireTuple(path.BackendReply), ClientReply: wireTuple(path.ClientReply),
	}
	if path.Tunnel != nil {
		result.TunnelSource = path.Tunnel.SourceAddress
		result.TunnelDestination = path.Tunnel.DestinationAddress
		result.TunnelHeaderBytes = simulation.TunnelHeaderBytes
	}
	return result
}
