package sender

import (
	"testing"
	"time"

	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
)

// Retry [1,1025) at 1 ms. The next report at 2 ms opens one send slot
// for [8193,9217), which can then supply evidence against that retry.
func rackFlight(t *testing.T) *sackHarness {
	t.Helper()
	h := newSACKHarness(t, true, true, 16*1024)
	h.runUntil(time.Millisecond)
	reportGap(h, 5121, 65535)
	h.runUntil(2 * time.Millisecond)
	reportGap(h, 6145, 65535)
	h.runUntil(3 * time.Millisecond)
	if h.client.nextSendSeq != 9217 || h.client.transfer.dataRetransmissions != 1 {
		t.Fatalf("unexpected test flight: next=%d retries=%d",
			h.client.nextSendSeq, h.client.transfer.dataRetransmissions)
	}
	return h
}

func TestRACKRepairsBeforeTimeoutWithoutRewinding(t *testing.T) {
	h := rackFlight(t)
	c := h.client
	before := len(h.sent)
	later := packetmodel.SACKBlock{Start: 8193, End: 9217}
	h.acknowledge(1, later)
	if len(h.sent) <= before || h.sent[before].Seq != 1 || h.sent[before].Size != 1024 {
		t.Fatalf("first send should be the lost retry, got %+v", h.sent[before:])
	}
	if c.sack.retransmittedEnd != 1025 || c.sack.recoveryEndSeq != 8193 ||
		c.acknowledgedPayloadBytes != 0 || c.timeoutRecovery.active ||
		c.transfer.dataRetransmissions != 2 || c.GetCongestionState().CongestionWindowBytes != 4096 {
		t.Fatalf("re-repair changed the recovery boundary or acknowledged bytes: %+v", c.GetState())
	}
	h.acknowledge(1, later)
	if c.transfer.dataRetransmissions != 2 || c.sack.pipeBytes > 4096 {
		t.Fatal("duplicate SACK spent a send slot twice")
	}
}

func TestRACKRespectsWindowAndRechecksPendingBytes(t *testing.T) {
	h := rackFlight(t)
	c := h.client
	before := len(h.sent)
	reportGap(h, 9217, 0)
	if _, lost := c.sack.rack.NextLost(); !lost || len(h.sent) != before {
		t.Fatal("closed window must defer a detected loss")
	}
	reportGap(h, 9217, 256)
	if len(h.sent) != before+1 || h.sent[before].Size != 256 {
		t.Fatalf("retry must fit the reopened window: %+v", h.sent[before:])
	}
	h.acknowledge(9217)
	if _, lost := c.sack.rack.NextLost(); lost || c.sack.active || c.transfer.dataRetransmissions != 2 {
		t.Fatal("ACKed bytes were still scheduled for repair")
	}
}

func TestRACKAfterTimeoutRepairsEvenWithExhaustedReplayCursor(t *testing.T) {
	h := newSACKHarness(t, true, true, 16*1024)
	c := h.client
	h.runUntil(time.Second)
	h.acknowledge(1025, packetmodel.SACKBlock{Start: 4097, End: 8193})
	h.runUntil(time.Second + time.Millisecond)
	h.acknowledge(1025, packetmodel.SACKBlock{Start: 2049, End: 8193})
	h.runUntil(time.Second + 2*time.Millisecond)
	if c.nextSendSeq != 9217 || c.timeoutRepairsPending() {
		t.Fatal("expected a fresh tail send after forward replay finished")
	}
	before := len(h.sent)
	h.acknowledge(1025, packetmodel.SACKBlock{Start: 8193, End: 9217})
	if len(h.sent) <= before || h.sent[before].Seq != 1025 || !c.timeoutRecovery.active ||
		c.sack.active || c.timeoutFlightBytes() != 1024 || c.timeoutRepairsPending() {
		t.Fatalf("lost replay was not repaired in its existing budget: %+v", h.sent[before:])
	}
}

func TestRACKSynchronousACKFinishesRecovery(t *testing.T) {
	h := rackFlight(t)
	c := h.client
	c.SetSender(func(packet packetmodel.Packet) {
		if packet.Seq == 1 && packet.Size > 0 {
			h.acknowledge(9217)
		}
	})
	reportGap(h, 9217, 65535)
	if c.sack.active || c.sack.dispatching || c.acknowledgedPayloadBytes != 9216 ||
		c.transfer.dataRetransmissions != 2 {
		t.Fatalf("unexpected state after synchronous repair ACK: %+v", c.GetState())
	}
}

func TestSACKReentryCannotInflateLossReduction(t *testing.T) {
	h := rackFlight(t)
	c := h.client
	// Nine segments span the cumulative ACK gap. The reduced window is
	// only four segments wide, including the newly transmitted ninth.
	if c.bytesInFlight() != 9*1024 || c.reductionFlight() != 4*1024 {
		t.Fatalf("loss basis=%d, outstanding=%d", c.reductionFlight(), c.bytesInFlight())
	}
}

func TestRACKPartialPRRCreditIsSpentOnlyOnce(t *testing.T) {
	h := newPRRHarness(t, 8, 16*1024, true)
	h.runUntil(time.Millisecond)
	reportGap(h, 5121, 65535)
	h.runUntil(2 * time.Millisecond)
	reportGap(h, 6145, 65535)
	h.runUntil(3 * time.Millisecond)
	// The first 256 bytes of the later segment justify an earlier repair,
	// but PRR remains in charge of the actual number of bytes released.
	if h.client.nextSendSeq != 9217 {
		t.Fatal("expected a fresh send")
	}
	before := len(h.sent)
	state := h.client.GetRecoveryState()
	block := packetmodel.SACKBlock{Start: 8193, End: 8449}
	h.acknowledge(1, block)
	after := h.client.GetRecoveryState()
	if len(h.sent) != before+1 || h.sent[before].Seq != 1 ||
		after.DeliveredBytes != state.DeliveredBytes+256 ||
		after.SentBytes != state.SentBytes+uint64(h.sent[before].Size) {
		t.Fatalf("PRR accounting: before=%+v after=%+v sends=%+v", state, after, h.sent[before:])
	}
	h.acknowledge(1, block)
	if h.client.GetRecoveryState() != after || len(h.sent) != before+1 {
		t.Fatal("repeated report credited a second repair")
	}
}

func TestRACKEndToEndDoubleLoss(t *testing.T) {
	for _, mode := range []tcp.CongestionMode{tcp.CongestionReno, tcp.CongestionNewReno, tcp.CongestionCubic, tcp.CongestionBBR} {
		t.Run(string(mode), func(t *testing.T) {
			// The classic senders need more holes than fit in the reduced
			// window to produce a later repair. BBR already paces its sends.
			lostSegments := uint64(13)
			if mode == tcp.CongestionBBR {
				lostSegments = 8
			}
			h := newTimeoutTransfer(t, mode, true, func(seq uint64, attempt int) bool {
				return seq == 1 && attempt == 2 || seq <= lostSegments*1024 && attempt == 1
			})
			h.run(t)
			if !h.sender.StreamCompleted() || h.received != 16*1024 || h.attempts[1] != 3 ||
				h.completedAt >= 200*time.Millisecond {
				t.Fatalf("received=%d completedAt=%s attempts=%v", h.received, h.completedAt, h.attempts)
			}
		})
	}
}

func TestRACKSameTimeRepairsStillNeedTimeout(t *testing.T) {
	h := newTimeoutTransfer(t, tcp.CongestionReno, true, func(seq uint64, attempt int) bool {
		return seq == 1 && attempt == 2 || seq <= 8*1024 && attempt == 1
	})
	h.run(t)
	if h.completedAt < 200*time.Millisecond || h.attempts[1] != 3 || h.received != 16*1024 {
		t.Fatalf("same-time repairs must not trigger RACK: completion=%s attempts=%v", h.completedAt, h.attempts)
	}
}
