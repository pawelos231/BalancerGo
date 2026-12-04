package client

import (
	packetmodel "load-balancer/internal/network/packet"
)

func GenerateClientKey(
	srcIP packetmodel.IPv4,
	srcPort uint16,
	dstIP packetmodel.IPv4,
	dstPort uint16,
	protocol packetmodel.Protocol,
) packetmodel.ClientKey {
	return packetmodel.ClientKey{
		SrcIP:    srcIP,
		SrcPort:  srcPort,
		DstIP:    dstIP,
		DstPort:  dstPort,
		Protocol: protocol,
	}
}

func GeneratePacket(
	key *packetmodel.ClientKey,
	flag packetmodel.Flag,
	size int,
	seq, ack uint64,
) packetmodel.Packet {
	return packetmodel.Packet{
		Key:  key,
		Flag: flag,
		Size: size,
		Seq:  seq,
		Ack:  ack,
	}
}
