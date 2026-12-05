package cubic

import (
	"load-balancer/internal/network/protocols/tcp"
	"testing"
	"time"

	"load-balancer/internal/network/protocols/tcp/congestion-control"
)

// CUBIC remembers the pre-ECN window; fast convergence runs once per actual reduction.
func TestCubicECNRemembersMaximumAndRestartsEpoch(t *testing.T) {
	policy := cubicTestPolicy(80)
	policy.previousMaximumSegments = 100
	policy.fastConvergence = true
	policy.epochStarted = true
	policy.OnECN(congestioncontrol.ECN{At: time.Second, FlightBytes: 20 * tcp.SEGMENT_SIZE})
	if policy.previousMaximumSegments != 68 || policy.priorWindowSegments != 80 ||
		policy.CongestionWindowBytes != 14*tcp.SEGMENT_SIZE ||
		policy.SlowStartThresholdBytes != 14*tcp.SEGMENT_SIZE || policy.epochStarted || policy.resetMaximumAtEpoch {
		t.Fatalf("ECN lost CUBIC's maximum or epoch bookkeeping: %+v", policy)
	}

	policy.OnLoss(congestioncontrol.Loss{
		Kind: congestioncontrol.FastRetransmitLoss, FlightBytes: 40 * tcp.SEGMENT_SIZE,
		AlreadyReduced: true, SACKRecovery: true,
	})
	if policy.previousMaximumSegments != 68 || policy.priorWindowSegments != 80 {
		t.Fatalf("same-flight loss applied fast convergence again: %+v", policy)
	}
}

// ECE uses beta*FlightSize once, then applies independent one/two-MSS floors.
func TestCubicECNUsesFlightAndSeparateFloors(t *testing.T) {
	for _, item := range []struct{ flight, window, threshold uint64 }{
		{4096, 2867, 2867},
		{2048, 1433, 2048},
		{1024, 1024, 2048},
	} {
		policy := cubicTestPolicy(8)
		policy.OnECN(congestioncontrol.ECN{FlightBytes: item.flight})
		if policy.CongestionWindowBytes != item.window || policy.SlowStartThresholdBytes != item.threshold ||
			policy.priorWindowSegments != 8 || policy.previousMaximumSegments != 8 {
			t.Fatalf("flight=%d: window=%d threshold=%d prior=%g maximum=%g", item.flight,
				policy.CongestionWindowBytes, policy.SlowStartThresholdBytes,
				policy.priorWindowSegments, policy.previousMaximumSegments)
		}
	}
}
