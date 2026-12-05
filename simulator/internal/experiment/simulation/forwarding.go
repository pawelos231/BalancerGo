package simulation

import (
	network "load-balancer/internal/network/links"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/nodes/balancer"
	"load-balancer/nodes/client"
)

// The IPIP profile uses IPv4 without options: one outer header costs 20 bytes.
const TunnelHeaderBytes = packetmodel.IPv4HeaderBytes

// TunnelSourceIP is the LB's modeled backend-side IPv4 tunnel endpoint.
const TunnelSourceIP packetmodel.IPv4 = 198<<24 | 18<<16 | 0<<8 | 2

func configuredForwardingMode(mode string) balancer.LBMode {
	switch mode {
	case "", "nat":
		return balancer.LBModeNAT
	case "dsr":
		return balancer.LBModeDSR
	case "tunnel":
		return balancer.LBModeTunnel
	default:
		panic("simulation: forwarding mode was not validated")
	}
}

// ForwardingMode exposes the effective fixed mode without changing native defaults.
func (s *World) ForwardingMode() string {
	switch s.lb.Mode {
	case balancer.LBModeDSR:
		return "dsr"
	case balancer.LBModeTunnel:
		return "tunnel"
	default:
		return "nat"
	}
}

func (s *World) directReturn() bool { return s.returnEgress != nil }

// A direct path retains the original client and its one incoming access FIFO.
// It has no reference to the LB registration or current mapping.
type directReturnPath struct {
	client *client.Client
	output *network.Output
	target *deliveryTarget
}

func (s *World) sendDirectReturn(packet *packetmodel.Packet) {
	path := s.directClients[packet.Key]
	if path != nil && !path.client.IsTerminated() {
		network.TransmitPacket(path.output, packet, path.target, path.client)
	}
}

// tunnelOutput binds an envelope to the original backend receiver lifetime.
// Admission serializes the full envelope. Its receiver removes that envelope
// before backend CPU/TCP, passing any outer CE indication to the inner packet.
// One immutable binding serves all packets using this backend lifetime.
type tunnelOutput struct {
	output   *network.Output
	receiver network.PacketReceiver
}

func (tunnel *tunnelOutput) TransmitDelivery(size int, state network.ECNState, delivery network.PacketDelivery) bool {
	if size < 0 || size > packetmodel.MaxIPv4DatagramBytes-TunnelHeaderBytes {
		panic("simulation: tunnel wire size must fit an IPv4 datagram including its outer header")
	}
	if delivery.Receiver == nil {
		panic("simulation: tunnel delivery requires an inner receiver")
	}
	delivery.Receiver = tunnel
	return tunnel.output.TransmitDelivery(size+TunnelHeaderBytes, state, delivery)
}

func (tunnel *tunnelOutput) DeliverPacket(packet *packetmodel.Packet, owner network.PacketOwner, marked bool) {
	tunnel.receiver.DeliverPacket(packet, owner, marked)
}

// ClientForwardingPath computes wire headers for a current selected route.
// Reading this view never changes a packet, consumes a random draw or charges a resource.
func (s *World) ClientForwardingPath(key packetmodel.ClientKey) (ForwardingPath, bool) {
	address, port, exists := s.lb.BackendEndpointForClient(key)
	if !exists {
		return ForwardingPath{}, false
	}
	return forwardingPath(s.lb.Mode, key, address, port), true
}

// WireTuple is the directional IPv4/TCP tuple on a forwarding path, distinct
// from ClientKey's immutable client-to-VIP connection identity.
type WireTuple struct {
	SourceAddress, DestinationAddress string
	SourcePort, DestinationPort       uint16
}

type TunnelEndpoints struct {
	SourceAddress, DestinationAddress string
}

// ForwardingPath computes the headers used by this selected endpoint binding.
// NAT is destination NAT on requests and source NAT back to the VIP on replies.
// DSR preserves the VIP; tunnel wraps that same inner request in an IPIP header.
type ForwardingPath struct {
	ClientRequest, BackendRequest WireTuple
	BackendReply, ClientReply     WireTuple
	Tunnel                        *TunnelEndpoints
}

func forwardingPath(
	mode balancer.LBMode, key packetmodel.ClientKey,
	backendIP string, backendPort uint16,
) ForwardingPath {
	request := WireTuple{
		SourceAddress: key.SrcIP.String(), SourcePort: key.SrcPort,
		DestinationAddress: key.DstIP.String(), DestinationPort: key.DstPort,
	}
	reply := WireTuple{
		SourceAddress: key.DstIP.String(), SourcePort: key.DstPort,
		DestinationAddress: key.SrcIP.String(), DestinationPort: key.SrcPort,
	}
	path := ForwardingPath{
		ClientRequest: request, BackendRequest: request,
		BackendReply: reply, ClientReply: reply,
	}
	if mode == balancer.LBModeNAT {
		path.BackendRequest.DestinationAddress = backendIP
		path.BackendRequest.DestinationPort = backendPort
		path.BackendReply.SourceAddress = backendIP
		path.BackendReply.SourcePort = backendPort
	} else if mode == balancer.LBModeTunnel {
		path.Tunnel = &TunnelEndpoints{
			SourceAddress: TunnelSourceIP.String(), DestinationAddress: backendIP,
		}
	}
	return path
}
