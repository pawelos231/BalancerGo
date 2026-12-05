package packet_test

import (
	packetmodel "load-balancer/internal/network/packet"
	"testing"
)

func TestWindowScaleOptionWireSize(t *testing.T) {
	for _, sack := range []bool{false, true} {
		packet := packetmodel.Packet{Flag: packetmodel.FlagSYN, WindowScalePermitted: true, SACKPermitted: sack}
		want := 44 // Three option bytes plus one byte of padding.
		if sack {
			want = 48
		} // SACK permission adds two bytes, rounded to eight.
		if got := packet.WireSize(); got != want {
			t.Fatalf("SACK=%t: wire size=%d want=%d", sack, got, want)
		}
	}
}

// Payload and SYN/FIN share sequence space; pure ACKs consume no positions.
func TestPacketSequenceEnd(t *testing.T) {
	maximum := ^uint64(0)
	cases := []struct {
		name   string
		packet packetmodel.Packet
		end    uint64
		valid  bool
	}{
		{
			name:   "pure ACK",
			packet: packetmodel.Packet{Flag: packetmodel.FlagACK, Seq: 100, Ack: 900},
			end:    100,
			valid:  true,
		},
		{
			name:   "SYN",
			packet: packetmodel.Packet{Flag: packetmodel.FlagSYN, Seq: 100},
			end:    101,
			valid:  true,
		},
		{
			name:   "short payload",
			packet: packetmodel.Packet{Flag: packetmodel.FlagACK, Seq: 2049, Size: 2},
			end:    2051,
			valid:  true,
		},
		{
			name:   "FIN",
			packet: packetmodel.Packet{Flag: packetmodel.FlagFIN | packetmodel.FlagACK, Seq: 2051},
			end:    2052,
			valid:  true,
		},
		{
			name:   "logical range beyond 32 bits",
			packet: packetmodel.Packet{Seq: 1 << 32, Size: 1024},
			end:    1<<32 + 1024,
			valid:  true,
		},
		{
			name:   "maximum pure ACK",
			packet: packetmodel.Packet{Flag: packetmodel.FlagACK, Seq: maximum},
			end:    maximum,
			valid:  true,
		},
		{
			name:   "negative payload",
			packet: packetmodel.Packet{Size: -1},
		},
		{
			name:   "payload overflow",
			packet: packetmodel.Packet{Seq: maximum, Size: 1},
		},
		{
			name:   "SYN overflow",
			packet: packetmodel.Packet{Flag: packetmodel.FlagSYN, Seq: maximum},
		},
		{
			name:   "FIN overflow",
			packet: packetmodel.Packet{Flag: packetmodel.FlagFIN, Seq: maximum},
		},
		{
			name:   "payload and FIN overflow",
			packet: packetmodel.Packet{Flag: packetmodel.FlagFIN, Seq: maximum - 1, Size: 1},
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			end, valid := test.packet.SequenceEnd()
			if end != test.end || valid != test.valid {
				t.Fatalf("sequence end = %d, %v; want %d, %v", end, valid, test.end, test.valid)
			}
		})
	}
}
