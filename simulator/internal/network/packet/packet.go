package packet

const DEFAULT_PACKET_SIZE = 1024

// PacketOwner identifies the original endpoint instance behind a pending delivery.
// Its concrete instance remains available even if the same flow key is reused.
type PacketOwner interface {
	Key() ClientKey
}

// Packet holds TCP segment metadata. A packet shared by network queues is read-only;
// copy it before changing fields, and copy the pointed-to SACK array before changing entries.
// Key points to the connection's immutable flow tuple and may be shared by every packet.
// Copy the key value before changing a packet's tuple.
type Packet struct {
	Key *ClientKey

	// ACKs report byte ranges received beyond a gap.
	SACKBlocks *[MaxSACKBlocks]SACKBlock

	Size int    // Payload bytes, excluding headers and SYN/FIN sequence positions.
	Seq  uint64 // Logical byte position.
	Ack  uint64 // Next byte position expected from the peer.

	// The 16-bit TCP wire window; negotiated scaling determines its byte value.
	ReceiveWindowBytes uint16
	Flag               Flag
	ECN                ECN // The two IP ECN bits; separate from TCP's ECE and CWR flags.
	SACKBlockCount     uint8

	// SYN offers SACK support.
	SACKPermitted bool

	// SYN offers Window Scaling, including the valid exponent zero.
	WindowScalePermitted bool
	WindowScale          uint8
}

// SequenceEnd is the next position after this packet's payload.
func (p Packet) SequenceEnd() (uint64, bool) {
	if p.Size < 0 {
		return 0, false
	}

	// How much to add to Seq to reach the end of this packet's range.
	length := uint64(p.Size)

	isSyn := p.Flag&FlagSYN != 0
	if isSyn {
		length++
	}

	isFin := p.Flag&FlagFIN != 0
	if isFin {
		length++
	}

	maxSequence := ^uint64(0)
	remainingRange := maxSequence - p.Seq
	if length > remainingRange {
		return 0, false
	}

	return p.Seq + length, true
}

// WireSize includes IPv4, TCP and its options, padded to a four-byte boundary.
func (p Packet) WireSize() int {
	return PacketWireSize(&p)
}

// PacketWireSize reads the wire size without copying the packet.
// Like WireSize, it includes IPv4, TCP and padded TCP options.
func PacketWireSize(p *Packet) int {
	optionBytes := 0
	if p.SACKPermitted {
		optionBytes += 2
	}
	if p.WindowScalePermitted {
		optionBytes += 3
	}
	if p.SACKBlockCount > 0 {
		// Logical uint64 positions still model the eight-byte TCP SACK block.
		optionBytes += 2 + 8*int(min(p.SACKBlockCount, MaxSACKBlocks))
	}
	// Round up to the next multiple of four; options are always nonnegative.
	optionBytes = (optionBytes + 3) &^ 3
	return p.Size + 40 + optionBytes
}
