package receiver

import (
	packetmodel "load-balancer/internal/network/packet"
	"testing"
)

// Negotiating SACK alone does not need storage when data arrives in order.
// With SACK disabled, even a gap must leave this optional buffer absent.
func TestSACKStorageStaysAbsentUntilNeeded(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		t.Run(map[bool]string{false: "disabled", true: "in order"}[enabled], func(t *testing.T) {
			test := newACKTestReceiver(t, func(receiver *Receiver) {
				receiver.SetSACKEnabled(enabled)
			})
			conn := test.receiver.connections[test.key]
			if conn.sackRecent != nil {
				t.Fatal("handshake allocated SACK storage")
			}

			test.data(1, 10)
			test.data(11, 10)
			if !enabled {
				test.data(31, 10)
			}
			if conn.sackRecent != nil || conn.sackRecentCount != 0 {
				t.Fatal("traffic without SACK reports allocated storage")
			}
		})
	}
}

// A first gap allocates storage; later reports and a repaired gap reuse it.
// ACKs already sent keep their own reports while that live buffer changes.
func TestSACKStorageReusePreservesEarlierACKs(t *testing.T) {
	test := newACKTestReceiver(t, func(receiver *Receiver) {
		receiver.SetSACKEnabled(true)
	})
	conn := test.receiver.connections[test.key]

	// Missing [1,11): the first report contains [11,21).
	test.data(11, 10)
	storage := conn.sackRecent
	if storage == nil || len(test.replies) != 1 {
		t.Fatal("first gap did not create storage and its ACK")
	}
	firstACK := test.replies[0].packet
	if firstACK.SACKBlockCount != 1 || firstACK.SACKBlocks == nil || firstACK.SACKBlocks == storage {
		t.Fatal("first ACK did not get its own one-block report")
	}
	firstReport := *firstACK.SACKBlocks
	if firstReport[0] != (packetmodel.SACKBlock{Start: 11, End: 21}) {
		t.Fatal("first ACK reported the wrong range")
	}

	// A second range goes first in the new report: [31,41), [11,21).
	test.data(31, 10)
	if len(test.replies) != 2 || conn.sackRecent != storage {
		t.Fatal("second range replaced the connection's storage or lost its ACK")
	}
	secondACK := test.replies[1].packet
	if secondACK.SACKBlockCount != 2 || secondACK.SACKBlocks == nil || secondACK.SACKBlocks == storage {
		t.Fatal("second ACK did not get its own two-block report")
	}
	secondReport := *secondACK.SACKBlocks
	if secondReport[0] != (packetmodel.SACKBlock{Start: 31, End: 41}) || secondReport[1] != firstReport[0] {
		t.Fatal("second ACK lost recent-range ordering")
	}

	// Fill the middle gap, then the earliest one; ACK now advances to 41.
	test.data(21, 10)
	if conn.sackRecent != storage || conn.sackRecentCount != 1 ||
		storage[0] != (packetmodel.SACKBlock{Start: 11, End: 41}) {
		t.Fatal("merging ranges did not reuse the existing report storage")
	}
	test.data(1, 10)
	if len(test.replies) != 4 {
		t.Fatal("repairing the gaps did not produce both ACKs")
	}
	clearedACK := test.replies[3].packet
	if conn.sackRecent != storage || conn.sackRecentCount != 0 ||
		clearedACK.Ack != 41 || clearedACK.SACKBlocks != nil || clearedACK.SACKBlockCount != 0 {
		t.Fatal("empty report lost reusable storage or sent obsolete blocks")
	}

	// A later gap uses the same storage, with no change to the earlier ACKs.
	test.data(51, 10)
	if conn.sackRecent != storage || conn.sackRecentCount != 1 ||
		storage[0] != (packetmodel.SACKBlock{Start: 51, End: 61}) {
		t.Fatal("a later gap did not reuse the original storage")
	}
	if *firstACK.SACKBlocks != firstReport || *secondACK.SACKBlocks != secondReport {
		t.Fatal("later arrivals changed an ACK that had already been sent")
	}
}
