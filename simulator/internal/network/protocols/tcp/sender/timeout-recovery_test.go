package sender

import (
	"testing"
	"time"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	congestioncontrol "load-balancer/internal/network/protocols/tcp/congestion-control"
	tcpreceiver "load-balancer/internal/network/protocols/tcp/receiver"
	eventtest "load-balancer/internal/test-support/event-test"
)

type timeoutTransfer struct {
	engine      *engine.Engine
	sender      *Sender
	attempts    map[uint64]int
	received    int
	completedAt time.Duration
	sentAt      []time.Duration
}

// Every accepted packet takes one millisecond each way. Only the supplied
// original/retry filter loses data; the receiver generates real ACKs and SACKs.
func newTimeoutTransfer(
	t *testing.T,
	mode tcp.CongestionMode,
	useSACK bool,
	drop func(uint64, int) bool,
) *timeoutTransfer {
	t.Helper()
	e := engine.New(1500 * time.Millisecond)
	c := newTestSender(e)
	c.SetIdleTimeout(0)
	c.SetHoldOpen(5 * time.Second)
	c.SetSACKEnabled(useSACK)
	// Keep this recovery fixture's short deadlines independent of the default RTO floor.
	rto := tcp.DefaultRTOConfig()
	rto.MinimumTimeout = 200 * time.Millisecond
	c.SetRTOConfig(rto)

	config := tcp.DefaultCongestionConfig()
	config.Mode, config.InitialWindowSegments = mode, 64
	if mode == tcp.CongestionNone {
		config.FastRetransmit = false
	}
	c.SetCongestionConfig(config)

	h := &timeoutTransfer{engine: e, sender: c, attempts: map[uint64]int{}}
	r := tcpreceiver.NewReceiver(e, tcpreceiver.ReceiverCallbacks{
		Send: func(pkt packetmodel.Packet) {
			eventtest.After(e, time.Millisecond, func() { c.HandlePacket(pkt) })
		},
		OnPayloadReceived: func(n int) { h.received += n },
	})
	r.SetSACKEnabled(useSACK)
	r.SetIdleTimeouts(0, 0)
	c.SetSender(func(pkt packetmodel.Packet) {
		if pkt.Size > 0 {
			h.sentAt = append(h.sentAt, e.Now())
			window := c.congestion.sendState()
			if c.timeoutRecovery.active && window.LimitsNewData && c.timeoutFlightBytes() > window.WindowBytes {
				t.Fatalf("repair exceeded cwnd: flight=%d window=%d",
					c.timeoutFlightBytes(), window.WindowBytes)
			}
			h.attempts[pkt.Seq]++
			if drop != nil && drop(pkt.Seq, h.attempts[pkt.Seq]) {
				return
			}
		}
		eventtest.After(e, time.Millisecond, func() { r.HandlePacket(pkt) })
	})
	c.OnStreamComplete = func() { h.completedAt = e.Now() }
	c.SetSource(newTestPayloadSource(e, 16*1024, 0))
	c.EstablishConnection()
	t.Cleanup(c.Shutdown)
	t.Cleanup(r.Shutdown)
	return h
}

func (h *timeoutTransfer) run(t *testing.T) {
	t.Helper()
	if err := h.engine.RunUntil(h.engine.EndTime()); err != nil {
		t.Fatal(err)
	}
}

// A one-time tail loss needs one timeout, then ACK-clocked slow start. Previously
// each missing segment needed another exponentially backed-off timeout.
func TestTimeoutRecoveryRepairsConsecutiveTailLoss(t *testing.T) {
	modes := []tcp.CongestionMode{
		tcp.CongestionNone,
		tcp.CongestionTahoe,
		tcp.CongestionReno,
		tcp.CongestionNewReno,
		tcp.CongestionCubic,
		tcp.CongestionBBR,
	}
	for _, mode := range modes {
		for _, useSACK := range []bool{false, true} {
			if useSACK && (mode == tcp.CongestionNone || mode == tcp.CongestionTahoe) {
				continue
			}
			name := string(mode)
			if useSACK {
				name += "/sack"
			}
			t.Run(name, func(t *testing.T) {
				h := newTimeoutTransfer(t, mode, useSACK, func(seq uint64, attempt int) bool {
					return seq >= 4097 && attempt == 1
				})
				h.run(t)
				c := h.sender
				if !c.StreamCompleted() || h.received != 16*1024 ||
					c.acknowledgedPayloadBytes != 16*1024 || h.completedAt > 500*time.Millisecond ||
					c.GetTransferState().DataRetransmissions != 12 {
					t.Fatalf("tail recovery received=%d completeAt=%s state=%+v",
						h.received, h.completedAt, c.GetState())
				}
				if c.nextSendSeq != 16385 || c.timeoutRecovery.active ||
					c.GetRTOState().CurrentRTO != 200*time.Millisecond {
					t.Fatalf("replay changed sent boundary or failed to clear backoff: next=%d rto=%+v",
						c.nextSendSeq, c.GetRTOState())
				}
			})
		}
	}
}

func TestTimeoutRecoveryUsesFreshSACKAfterRetryLoss(t *testing.T) {
	for _, loseRetry := range []bool{false, true} {
		t.Run(map[bool]string{false: "fresh SACK", true: "lost retry"}[loseRetry], func(t *testing.T) {
			h := newTimeoutTransfer(t, tcp.CongestionReno, true, func(seq uint64, attempt int) bool {
				return seq >= 4097 && seq < 15361 && attempt == 1 || loseRetry && seq == 4097 && attempt == 2
			})
			h.run(t)
			wantRetries := uint64(11)
			if loseRetry {
				wantRetries = 12
			}
			if !h.sender.StreamCompleted() || h.received != 16*1024 || h.attempts[15361] != 1 ||
				h.sender.GetTransferState().DataRetransmissions != wantRetries ||
				h.sender.GetRTOState().CurrentRTO != 200*time.Millisecond || h.completedAt > time.Second {
				t.Fatalf("fresh SACK/retry loss: attempts=%v completeAt=%s state=%+v",
					h.attempts, h.completedAt, h.sender.GetState())
			}
		})
	}
}

// A closed window consumes no retry/cursor credit. Reopening in 256-byte pieces
// also exercises partial original segments and synchronous ACK reentrancy.
func TestTimeoutRecoveryWaitsForReceiveWindowAndHandlesSynchronousPartialACKs(t *testing.T) {
	h := newSACKHarness(t, true, true, 8192)
	c := h.client
	c.holdOpen = 10 * time.Second
	h.acknowledge(1025)
	windowACK := func(ack uint64, window uint16) {
		c.HandlePacket(packetmodel.Packet{
			Key: c.key, Flag: packetmodel.FlagACK, Seq: 1, Ack: ack, ReceiveWindowBytes: window,
		})
	}
	windowACK(1025, 0)
	h.runUntil(time.Second)
	if c.transfer.dataRetransmissions != 0 || c.timeoutRecovery.nextSeq != 1025 || c.dataTimer == 0 {
		t.Fatalf("closed rwnd consumed a repair: %+v", c.GetState())
	}
	retries := 0
	c.SetSender(func(pkt packetmodel.Packet) {
		if pkt.Size == 0 {
			return
		}
		if pkt.Size != 256 || pkt.Seq != c.oldestUnackedSeq || pkt.Seq+uint64(pkt.Size) > c.peerWindowEnd {
			t.Fatalf("repair exceeded current rwnd or skipped a partial segment: %+v", pkt)
		}
		retries++
		windowACK(pkt.Seq+uint64(pkt.Size), 256)
	})
	windowACK(1025, 256)
	if !c.StreamCompleted() || c.nextSendSeq != 8193 || retries != 28 ||
		c.acknowledgedPayloadBytes != 8192 || c.timeoutRecovery.active {
		t.Fatalf("partial synchronous recovery retries=%d state=%+v", retries, c.GetState())
	}
}

func TestTimeoutRecoveryDoesNotChangeLossFreeFlow(t *testing.T) {
	h := newTimeoutTransfer(t, tcp.CongestionReno, true, nil)
	h.run(t)
	if !h.sender.StreamCompleted() || h.received != 16*1024 || h.sender.transfer.dataRetransmissions != 0 ||
		h.sender.timeoutRecovery.active || h.completedAt > 10*time.Millisecond {
		t.Fatalf("loss-free transfer changed: completeAt=%s state=%+v", h.completedAt, h.sender.GetState())
	}
}

// Fresh SACK can free replay credit for new tail data. Another timeout must
// distrust that report and repair those old bytes again if the receiver reneged.
func TestTimeoutRecoveryBudgetsNewTailAndClearsFreshSACKOnAnotherTimeout(t *testing.T) {
	h := newSACKHarness(t, true, true, 16*1024)
	c := h.client
	h.runUntil(time.Second)
	h.acknowledge(1025, packetmodel.SACKBlock{Start: 4097, End: 8193})
	if c.nextSendSeq != 8193 || c.timeoutFlightBytes() != 2048 {
		t.Fatal("new source data bypassed unfinished replay or its cwnd")
	}
	h.acknowledge(1025, packetmodel.SACKBlock{Start: 2049, End: 8193})
	h.runUntil(time.Second)
	if c.nextSendSeq != 9217 || c.timeoutFlightBytes() != 2048 || !c.timeoutRecovery.active {
		t.Fatalf("new tail did not share replay flight: next=%d flight=%d",
			c.nextSendSeq, c.timeoutFlightBytes())
	}
	h.runUntil(3 * time.Second)
	if c.sack.board.RangeCount() != 0 || c.timeoutRecovery.endSeq != 9217 || c.timeoutRecovery.nextSeq != 2049 {
		t.Fatal("another timeout retained SACK or lost the extended flight boundary")
	}
	before := len(h.sent)
	h.acknowledge(2049)
	if len(h.sent) != before+2 || h.sent[before].Seq != 2049 || h.sent[before+1].Seq != 3073 || c.sack.active {
		t.Fatal("withdrawn SACK ranges were not repaired through slow start")
	}
}

type timeoutPacingPolicy struct {
	congestioncontrol.Policy
	deadline, spacing time.Duration
}

func (policy *timeoutPacingPolicy) State() congestioncontrol.State {
	state := policy.Policy.State()
	state.NextSendAt = max(state.NextSendAt, policy.deadline)
	return state
}

func (policy *timeoutPacingPolicy) OnSent(now time.Duration, bytes int) {
	policy.Policy.OnSent(now, bytes)
	policy.deadline = now + policy.spacing
}

func TestTimeoutRecoveryPacesEveryBBRRepair(t *testing.T) {
	h := newTimeoutTransfer(t, tcp.CongestionBBR, true, func(seq uint64, attempt int) bool {
		return seq >= 4097 && attempt == 1
	})
	h.sender.congestion.policy = &timeoutPacingPolicy{
		Policy: h.sender.congestion.policy, spacing: 10 * time.Millisecond,
	}
	h.run(t)
	if !h.sender.StreamCompleted() || h.sender.transfer.dataRetransmissions != 12 {
		t.Fatalf("paced replay did not complete: %+v", h.sender.GetState())
	}
	for i := 1; i < len(h.sentAt); i++ {
		if h.sentAt[i]-h.sentAt[i-1] < 10*time.Millisecond {
			t.Fatalf("BBR sent consecutive payload copies without pacing: %s, %s",
				h.sentAt[i-1], h.sentAt[i])
		}
	}
}
