package sender

import (
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"testing"
	"time"

	congestioncontrol "load-balancer/internal/network/protocols/tcp/congestion-control"
)

type stateReadPolicy struct {
	congestioncontrol.Policy
	reads int
}

func (policy *stateReadPolicy) State() congestioncontrol.State {
	policy.reads++
	return policy.Policy.State()
}

// Custom State reads remain observable even when the source opts into pure reads.
func TestCustomPolicyKeepsStateReadsWhileQueueingAndSending(t *testing.T) {
	for _, readOnly := range []bool{false, true} {
		c, _ := newQuerySender(t, readOnly)
		policy := &stateReadPolicy{Policy: c.congestion.policy}
		c.congestion.policy = policy
		c.queueSegment()
		if policy.reads != 3 {
			t.Fatalf("readOnly=%v: queue read State %d times, want 3", readOnly, policy.reads)
		}

		c.cancelEvent(&c.sendEvent)
		policy.reads = 0
		c.sendQueuedData()
		if policy.reads != 6 {
			t.Fatalf("readOnly=%v: send read State %d times, want 6", readOnly, policy.reads)
		}
	}
}

// A custom demand query can change policy between sizing and the pacing read.
func TestSourceSizingCallbackChangesQueuedDeadline(t *testing.T) {
	c, source := newQuerySender(t, false)
	policy := &deadlinePolicy{Policy: c.congestion.policy}
	remainingReads := 0
	source.onRemaining = func() {
		remainingReads++
		// The first read observes demand; the next read sizes the segment.
		if remainingReads == 2 {
			policy.deadline = 20 * time.Nanosecond
			c.congestion.policy = policy
		}
	}
	c.queueSegment()
	if c.sendEvent == 0 || c.sendEventAt != 20*time.Nanosecond {
		t.Fatalf("source callback left queued deadline at %v, want 20ns", c.sendEventAt)
	}
}

// An idle restart can exhaust credit that was available at the initial deadline read.
func TestSendRechecksWindowAfterIdleRestart(t *testing.T) {
	c, _ := newQuerySender(t, true)
	config := tcp.DefaultCongestionConfig()
	config.InitialWindowSegments = 1
	c.SetCongestionConfig(config)
	c.congestion.policy.OnACK(congestioncontrol.ACK{NewBytes: uint64(c.mssBytes)})
	c.nextSendSeq += uint64(c.mssBytes)
	c.congestion.hasSentData = true
	c.congestion.lastDataSentAt = -2 * c.rto.state.CurrentRTO
	sent := false
	c.SetSender(func(packetmodel.Packet) { sent = true })
	c.sendQueuedData()
	if window := c.GetCongestionState().CongestionWindowBytes; sent || window != uint64(c.mssBytes) {
		t.Fatalf("idle restart sent=%v with cwnd=%d, want no send and cwnd=%d", sent, window, c.mssBytes)
	}
}

// Small cwnd remainders wait only when ordinary pending data can supply more ACKs.
// Complete tails, empty flights and explicit recovery budgets retain progress.
func TestCongestionPacketizationPreservesProgressAndRecoveryBudgets(t *testing.T) {
	for _, test := range []struct {
		name               string
		remaining          int
		credit             uint64
		pending, sack, prr bool
		mode               tcp.CongestionMode
		want               int
	}{
		{name: "larger backlog", remaining: 4096, credit: 200, pending: true},
		{name: "fitting tail", remaining: 200, credit: 200, pending: true, want: 200},
		{name: "smaller tail", remaining: 199, credit: 200, pending: true, want: 199},
		{name: "tail does not fit", remaining: 201, credit: 200, pending: true},
		{name: "empty flight", remaining: 4096, credit: 200, want: 200},
		{name: "full segment", remaining: 4096, credit: 1024, pending: true, want: 1024},
		{name: "SACK retains full MSS", remaining: 200, credit: 200, pending: true, sack: true},
		{name: "PRR budget", remaining: 4096, credit: 200, pending: true, sack: true, prr: true, want: 200},
		{name: "BBR credit", remaining: 4096, credit: 200, pending: true, mode: tcp.CongestionBBR, want: 200},
	} {
		t.Run(test.name, func(t *testing.T) {
			c, source := newQuerySender(t, false)
			if test.mode != "" {
				config := tcp.DefaultCongestionConfig()
				config.Mode = test.mode
				c.SetCongestionConfig(config)
			}
			source.remaining = test.remaining
			if !test.pending {
				c.congestion.policy.(interface{ SetWindowBytes(uint64) }).SetWindowBytes(test.credit)
			}
			flight := c.GetCongestionState().CongestionWindowBytes - test.credit
			c.nextSendSeq += flight
			if test.pending {
				for seq := uint64(1); seq < c.nextSendSeq; {
					size := int(min(uint64(c.mssBytes), c.nextSendSeq-seq))
					c.pendingSegments.append(pendingSegment{Seq: seq, Size: size})
					seq += uint64(size)
				}
			}
			c.sack.active, c.sack.pipeBytes = test.sack, flight
			c.prr.state.Active, c.prr.state.BudgetBytes = test.prr, test.credit
			source.reads = nil
			if got := c.nextPayloadSize(); got != test.want {
				t.Fatalf("payload=%d, want %d", got, test.want)
			}
			wantReads := 1
			if test.sack && !test.prr {
				wantReads = 0
			}
			if len(source.reads) != wantReads || c.sws.overrideEvent != 0 {
				t.Fatalf("packetization changed source reads or receiver SWS: reads=%v timer=%d",
					source.reads, c.sws.overrideEvent)
			}
			c.updateWaits()
			if c.waits.cwndBlocked != (test.want == 0) {
				t.Fatalf("cwnd wait=%v disagrees with payload=%d", c.waits.cwndBlocked, test.want)
			}
		})
	}
}
