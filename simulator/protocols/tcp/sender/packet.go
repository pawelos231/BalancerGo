package sender

import "load-balancer/model"

// GeneratePacket shares an immutable connection key; the sender supplies its receive window.
func GeneratePacket(key *model.ClientKey, flag model.Flag, size int, seq, ack uint64) model.Packet {
	return model.Packet{Key: key, Flag: flag, Size: size, Seq: seq, Ack: ack}
}
