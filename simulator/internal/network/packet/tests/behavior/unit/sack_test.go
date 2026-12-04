package packet_test

import (
	"fmt"
	packetmodel "load-balancer/internal/network/packet"
	"testing"
)

// SACK changes header size, while sequence positions still count only SYN/FIN and payload.
func TestSACKOptionsWireSize(t *testing.T) {
	cases := []struct {
		name   string
		packet packetmodel.Packet
		wire   int
		end    uint64
	}{
		{
			name:   "ordinary payload keeps its old size",
			packet: packetmodel.Packet{Flag: packetmodel.FlagACK, Seq: 1, Size: 1024},
			wire:   1064,
			end:    1025,
		},
		{
			name: "zero count ignores stored entries",
			packet: packetmodel.Packet{
				Flag: packetmodel.FlagACK, Seq: 1,
				SACKBlocks: &[packetmodel.MaxSACKBlocks]packetmodel.SACKBlock{{Start: 9, End: 5}},
			},
			wire: 40,
			end:  1,
		},
		{
			name:   "SYN permission is two option bytes plus padding",
			packet: packetmodel.Packet{Flag: packetmodel.FlagSYN, SACKPermitted: true},
			wire:   44,
			end:    1,
		},
		{
			name: "one block is ten option bytes plus padding",
			packet: packetmodel.Packet{
				Flag: packetmodel.FlagACK, Seq: 1, Ack: 1,
				SACKBlocks:     &[packetmodel.MaxSACKBlocks]packetmodel.SACKBlock{{Start: 1025, End: 2049}, {Start: 9, End: 5}},
				SACKBlockCount: 1,
			},
			wire: 52,
			end:  1,
		},
		{
			name: "four blocks fit without other options",
			packet: packetmodel.Packet{
				Flag: packetmodel.FlagACK, Seq: 1, Ack: 1,
				SACKBlocks: &[packetmodel.MaxSACKBlocks]packetmodel.SACKBlock{
					{Start: 2, End: 3}, {Start: 4, End: 5},
					{Start: 6, End: 7}, {Start: 8, End: 9},
				},
				SACKBlockCount: 4,
			},
			wire: 76,
			end:  1,
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if !test.packet.ValidSACKOptions() {
				t.Fatal("valid packet rejected")
			}
			ranges, valid := test.packet.SACKRanges()
			if !valid || len(ranges) != int(test.packet.SACKBlockCount) || cap(ranges) != len(ranges) {
				t.Fatalf("active ranges = %v, valid=%v", ranges, valid)
			}
			if len(ranges) == 0 && ranges != nil {
				t.Fatal("zero count returned a non-nil report")
			}
			if len(ranges) > 0 && &ranges[0] != &test.packet.SACKBlocks[0] {
				t.Fatal("reading active ranges copied the report")
			}
			if got := test.packet.WireSize(); got != test.wire {
				t.Fatalf("wire size = %d, want %d", got, test.wire)
			}
			end, valid := test.packet.SequenceEnd()
			if !valid || end != test.end {
				t.Fatalf("sequence end = %d, %v; want %d, true", end, valid, test.end)
			}
		})
	}
}

// Malformed options are rejected before they can alter connection state.
func TestInvalidSACKOptions(t *testing.T) {
	block := packetmodel.SACKBlock{Start: 5, End: 9}
	cases := []struct {
		name   string
		packet packetmodel.Packet
	}{
		{
			name:   "permission outside SYN",
			packet: packetmodel.Packet{Flag: packetmodel.FlagACK, SACKPermitted: true},
		},
		{
			name: "blocks on SYN",
			packet: packetmodel.Packet{
				Flag:           packetmodel.FlagSYN,
				SACKBlocks:     &[packetmodel.MaxSACKBlocks]packetmodel.SACKBlock{block},
				SACKBlockCount: 1,
			},
		},
		{
			name: "blocks without ACK",
			packet: packetmodel.Packet{
				SACKBlocks:     &[packetmodel.MaxSACKBlocks]packetmodel.SACKBlock{block},
				SACKBlockCount: 1,
			},
		},
		{
			name: "blocks on RST",
			packet: packetmodel.Packet{
				Flag:           packetmodel.FlagRST | packetmodel.FlagACK,
				SACKBlocks:     &[packetmodel.MaxSACKBlocks]packetmodel.SACKBlock{block},
				SACKBlockCount: 1,
			},
		},
		{
			name: "empty range",
			packet: packetmodel.Packet{
				Flag:           packetmodel.FlagACK,
				SACKBlocks:     &[packetmodel.MaxSACKBlocks]packetmodel.SACKBlock{{Start: 9, End: 9}},
				SACKBlockCount: 1,
			},
		},
		{
			name: "backwards range",
			packet: packetmodel.Packet{
				Flag:           packetmodel.FlagACK,
				SACKBlocks:     &[packetmodel.MaxSACKBlocks]packetmodel.SACKBlock{{Start: 9, End: 5}},
				SACKBlockCount: 1,
			},
		},
		{
			name: "too many blocks",
			packet: packetmodel.Packet{
				Flag:           packetmodel.FlagACK,
				SACKBlocks:     &[packetmodel.MaxSACKBlocks]packetmodel.SACKBlock{block, block, block, block},
				SACKBlockCount: 5,
			},
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if test.packet.ValidSACKOptions() {
				t.Fatal("malformed options were accepted")
			}
		})
	}
}

// Queues measure wire size before TCP validates malformed reports.
func TestSACKStorageCounts(t *testing.T) {
	for _, test := range []struct {
		count uint8
		wire  int
	}{
		{count: 0, wire: 40},
		{count: 1, wire: 52},
		{count: 4, wire: 76},
		{count: 5, wire: 76},
		{count: 255, wire: 76},
	} {
		count := test.count
		for _, stored := range []bool{false, true} {
			t.Run(fmt.Sprintf("count %d/stored %v", count, stored), func(t *testing.T) {
				packet := packetmodel.Packet{Flag: packetmodel.FlagACK, SACKBlockCount: count}
				if stored {
					packet.SACKBlocks = &[packetmodel.MaxSACKBlocks]packetmodel.SACKBlock{
						{Start: 2, End: 3}, {Start: 4, End: 5},
						{Start: 6, End: 7}, {Start: 8, End: 9},
					}
				}

				if got := packet.WireSize(); got != test.wire {
					t.Fatalf("wire size = %d, want %d", got, test.wire)
				}

				wantValid := count == 0 || stored && count <= packetmodel.MaxSACKBlocks
				ranges, valid := packet.SACKRanges()
				optionsValid := packet.ValidSACKOptions()
				if valid != wantValid || optionsValid != wantValid {
					t.Fatalf("range storage valid=%v, options valid=%v; want %v", valid, optionsValid, wantValid)
				}
				if wantValid && len(ranges) != int(count) {
					t.Fatalf("active range count = %d, want %d", len(ranges), count)
				}
				if (count == 0 || !wantValid) && ranges != nil {
					t.Fatalf("empty or invalid storage returned ranges: %v", ranges)
				}
			})
		}
	}
}
