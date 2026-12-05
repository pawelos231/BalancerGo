package receiver

import (
	"slices"
	"testing"

	packetmodel "load-balancer/internal/network/packet"
)

func TestSACKRepeatsRecentSurvivingBlocksAfterMerge(t *testing.T) {
	test := newACKTestReceiver(t, func(receiver *Receiver) {
		receiver.SetSACKEnabled(true)
	})
	for _, sequence := range []uint64{50, 60, 70, 80, 10, 20, 30, 40} {
		test.data(sequence, 1)
	}

	// The four newest first blocks merge into [10,41). Older survivors must
	// still be selected by recency, rather than by their sequence positions.
	test.data(11, 29)
	ack := test.replies[len(test.replies)-1].packet
	blocks, valid := ack.SACKRanges()
	want := []packetmodel.SACKBlock{
		{Start: 10, End: 41},
		{Start: 80, End: 81},
		{Start: 70, End: 71},
		{Start: 60, End: 61},
	}
	if !valid || ack.Ack != 1 || !slices.Equal(blocks, want) {
		t.Fatalf("ACK=%d blocks=%v; want ACK=1 blocks=%v", ack.Ack, blocks, want)
	}
}

func TestSACKRecencyUpdatesReuseStorage(t *testing.T) {
	conn := receiveConnection{sackPermitted: true}
	conn.receiver = receiveBuffer{nextExpectedSeq: 1, capacity: 100}
	for _, sequence := range []uint64{10, 20, 30, 40, 50} {
		conn.receiver.accept(sequence, sequence+1)
		conn.recordSACKArrival(sequence, sequence+1)
	}
	if allocations := testing.AllocsPerRun(100, func() {
		conn.recordSACKArrival(10, 11)
	}); allocations != 0 {
		t.Fatalf("updating recency allocated %g times", allocations)
	}
}
