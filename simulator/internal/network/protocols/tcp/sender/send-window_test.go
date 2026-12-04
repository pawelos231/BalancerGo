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
