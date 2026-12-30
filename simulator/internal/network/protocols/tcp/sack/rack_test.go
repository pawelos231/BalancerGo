package sack

import (
	"slices"
	"testing"
	"time"

	packetmodel "load-balancer/internal/network/packet"
)

func TestRACKNeedsNewerSendAndNewSACK(t *testing.T) {
	var r RACK
	var b Scoreboard
	r.SentData(1, 21, 0)
	if r.pending != nil {
		t.Fatal("a loss-free sender allocated timestamp history")
	}
	report := func(ack, start, end uint64) {
		changed := b.Update(ack, 61, []packetmodel.SACKBlock{{Start: start, End: end}})
		r.Observe(ack, &b, changed)
	}
	first := packetmodel.SACKBlock{Start: 1, End: 11}
	r.SentRetry(first, time.Millisecond)
	r.SentData(21, 31, time.Millisecond)
	r.SentData(31, 41, 2*time.Millisecond)
	r.SentData(41, 51, 3*time.Millisecond)
	report(1, 11, 31) // Earlier data and a send in the very same virtual tick.
	report(1, 31, 62) // Beyond sent data.
	if _, ok := r.NextLost(); ok {
		t.Fatal("no later send was validly reported")
	}
	report(1, 31, 41)
	if lost, ok := r.NextLost(); !ok || lost != first || r.LostBytes() != 10 {
		t.Fatalf("lost retry = %+v, want %+v", lost, first)
	}
	r.SentRetry(first, 4*time.Millisecond)
	report(1, 31, 41) // Repeated evidence.
	report(1, 41, 51) // New report for data sent before the replacement.
	if _, ok := r.NextLost(); ok || r.LostBytes() != 0 {
		t.Fatal("a delayed report invalidated the newer replacement")
	}
	r.Reset()
	if len(r.pending) != 0 {
		t.Fatal("timestamps outlived their recovery episode")
	}
}

func TestRACKPartialCoverageAndPipe(t *testing.T) {
	var r RACK
	var b Scoreboard
	r.SentRetry(packetmodel.SACKBlock{Start: 1, End: 101}, 0)
	r.SentData(101, 201, 1)
	// Part of the retry was cumulatively ACKed, part was selectively ACKed.
	changed := b.Update(11, 201, []packetmodel.SACKBlock{{Start: 41, End: 61}, {Start: 101, End: 201}})
	r.Observe(11, &b, changed)
	if got := r.Pipe(&b, 11, 201, 100); got != 0 || r.LostBytes() != 70 {
		t.Fatalf("pipe %d, lost %d, want 0 and 70", got, r.LostBytes())
	}
	for _, step := range []struct{ start, end, size uint64 }{{11, 41, 10}, {21, 41, 20}, {61, 101, 40}} {
		hole, ok := r.NextLost()
		if !ok || hole.Start != step.start || hole.End != step.end {
			t.Fatalf("expected [%d,%d), got %+v", step.start, step.end, hole)
		}
		hole.End = hole.Start + step.size
		r.SentRetry(hole, 3)
		if n := r.Pipe(&b, 11, 201, 100) + r.LostBytes(); n != 70 {
			t.Fatalf("each missing byte must appear exactly once, got %d", n)
		}
	}
	r.Observe(201, &b, b.Update(201, 201, nil))
	if len(r.pending) != 0 || r.Pipe(&b, 201, 201, 100) != 0 {
		t.Fatal("ACKed bytes remained in the flight")
	}
}

func TestRACKOverlappingRepairTimes(t *testing.T) {
	var r RACK
	span := func(start, end uint64) packetmodel.SACKBlock {
		return packetmodel.SACKBlock{Start: start, End: end}
	}
	r.SentRetry(span(1, 21), 1)
	r.SentRetry(span(6, 16), 2)
	r.SentRetry(span(11, 19), 3)
	r.SentRetry(span(26, 31), 4)
	r.SentRetry(span(21, 26), 5)
	want := []timedRange{
		{span(1, 6), 1, retry}, {span(6, 11), 2, retry}, {span(11, 19), 3, retry},
		{span(19, 21), 1, retry}, {span(21, 26), 5, retry}, {span(26, 31), 4, retry},
	}
	if !slices.Equal(r.pending, want) {
		t.Fatalf("latest copies = %+v, want %+v", r.pending, want)
	}
	var b Scoreboard
	r.Observe(1, &b, b.Update(1, 31, []packetmodel.SACKBlock{span(26, 31)}))
	if r.LostBytes() != 20 || r.Pipe(&b, 1, 31, 1) != 5 {
		t.Fatalf("only the newest five bytes should remain in flight: %+v", r.pending)
	}
}

func TestRACKCumulativeProgressAloneIsNotSACKEvidence(t *testing.T) {
	var r RACK
	var b Scoreboard
	// A later send of a lower sequence number can advance the ACK by itself.
	r.SentRetry(packetmodel.SACKBlock{Start: 11, End: 21}, 1)
	r.SentRetry(packetmodel.SACKBlock{Start: 1, End: 11}, 2)
	r.Observe(11, &b, false)
	if _, lost := r.NextLost(); lost || len(r.pending) != 1 {
		t.Fatal("cumulative progress alone marked a retry lost")
	}
}
