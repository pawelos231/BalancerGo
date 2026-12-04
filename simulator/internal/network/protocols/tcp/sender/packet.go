package sender

import packetmodel "load-balancer/internal/network/packet"

// GeneratePacket shares an immutable connection key; the sender supplies its receive window.
func GeneratePacket(key *packetmodel.ClientKey, flag packetmodel.Flag, size int, seq, ack uint64) packetmodel.Packet {
	return packetmodel.Packet{Key: key, Flag: flag, Size: size, Seq: seq, Ack: ack}
}
