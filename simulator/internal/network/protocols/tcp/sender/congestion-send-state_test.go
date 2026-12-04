package sender

import (
	"testing"
	"time"

	congestioncontrol "load-balancer/internal/network/protocols/tcp/congestion-control"
)

type testSendStatePolicy interface {
	congestioncontrol.Policy
	SendState() congestioncontrol.SendState
}

// Embedding the combined interface promotes SendState, even though State below
// adds behavior that the inherited narrow method does not know about.
type inheritedSendStatePolicy struct {
	testSendStatePolicy
	deadline time.Duration
	reads    int
}

func (policy *inheritedSendStatePolicy) State() congestioncontrol.State {
	policy.reads++
	state := policy.testSendStatePolicy.State()
	state.NextSendAt = policy.deadline
	return state
}

type nonComparableSendStatePolicy struct {
	tags []string
	*inheritedSendStatePolicy
}

// A wrapper's later deadline must still delay sending, even if it inherits SendState.
func TestInheritedSendStatePreservesCustomReadsAndPacing(t *testing.T) {
	for _, test := range []struct {
		name          string
		readOnly      bool
		nonComparable bool
	}{
		{name: "custom source"},
		{name: "read-only source", readOnly: true},
		{name: "non-comparable policy", nonComparable: true},
		{name: "non-comparable policy and read-only source", readOnly: true, nonComparable: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			c, _ := newQuerySender(t, test.readOnly)
			builtin, ok := c.congestion.policy.(testSendStatePolicy)
			if !ok {
				t.Fatal("built-in policy does not expose SendState")
			}
			policy := &inheritedSendStatePolicy{testSendStatePolicy: builtin}
			c.congestion.policy = policy
			if test.nonComparable {
				c.congestion.policy = nonComparableSendStatePolicy{
					inheritedSendStatePolicy: policy,
					tags:                     []string{"custom"},
				}
			}

			// Custom State methods keep all three queue reads and six send reads.
			c.queueSegment()
			if policy.reads != 3 {
				t.Fatalf("queue read State %d times, want 3", policy.reads)
			}
			c.cancelEvent(&c.sendEvent)
			policy.reads = 0
			c.sendQueuedData()
			if policy.reads != 6 {
				t.Fatalf("send read State %d times, want 6", policy.reads)
			}

			c.cancelEvent(&c.sendEvent)
			policy.deadline = 20 * time.Nanosecond
			c.queueSegment()
			if c.sendEvent == 0 || c.sendEventAt != policy.deadline {
				t.Fatalf("queued deadline=%v, want %v", c.sendEventAt, policy.deadline)
			}

			// The due event must read custom State again if pacing moves later.
			nextSendSeq := c.nextSendSeq
			policy.deadline = 30 * time.Nanosecond
			if err := c.engine.RunUntil(20 * time.Nanosecond); err != nil {
				t.Fatal(err)
			}
			if c.nextSendSeq != nextSendSeq || c.sendEvent == 0 || c.sendEventAt != policy.deadline {
				t.Fatalf("due event sent data or kept deadline=%v, want %v", c.sendEventAt, policy.deadline)
			}
		})
	}
}
