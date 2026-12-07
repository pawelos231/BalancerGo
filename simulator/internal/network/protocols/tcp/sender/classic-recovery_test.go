package sender

import (
	"testing"

	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	congestioncontrol "load-balancer/internal/network/protocols/tcp/congestion-control"
)

// Bytes [1025,2049) and [3073,4097) are missing from the same eight-MSS flight.
// ACK3073 repairs the first hole. Classic recovery needs three NEW duplicates
// to repair the second; NewReno repairs it on that partial ACK instead.
func TestClassicRecoveryAllowsAnotherLossSignalAfterExit(t *testing.T) {
	for _, mode := range []tcp.CongestionMode{
		tcp.CongestionReno, tcp.CongestionCubic, tcp.CongestionNewReno,
	} {
		t.Run(string(mode), func(t *testing.T) {
			control := newClassicLossTestControl(mode)
			classicLossTestDuplicates(t, &control, 1025, true)
			if control.loss.untilSeq != 8193 || !control.loss.guardFromDuplicateACKs {
				t.Fatalf("first loss did not guard the original flight: %+v", control.loss)
			}

			response := control.acknowledge(congestioncontrol.ACK{
				CumulativeACK: 3073, NewBytes: 2048, FlightBytes: 5120,
			})
			if mode == tcp.CongestionNewReno {
				if response != (congestioncontrol.ACKResponse{RetransmitOldest: true}) ||
					control.loss.untilSeq != 8193 || control.policy.State().Phase != "fastRecovery" {
					t.Fatalf("NewReno lost its partial-ACK repair or flight guard: response=%+v loss=%+v",
						response, control.loss)
				}
				classicLossTestDuplicates(t, &control, 3073, false)
				return
			}
			if response != (congestioncontrol.ACKResponse{ClassicRecoveryComplete: true}) ||
				control.loss.untilSeq != 0 || control.loss.guardFromDuplicateACKs ||
				control.policy.State().Phase == "fastRecovery" {
				t.Fatalf("classic exit retained the old fast-loss guard: response=%+v loss=%+v", response, control.loss)
			}
			classicLossTestDuplicates(t, &control, 3073, true)
		})
	}
}

// Reopening classic loss detection must not reopen an ECN reduction already
// applied to these bytes. A second real hole still requests its retransmission.
func TestClassicRecoveryReentryRetainsECNReductionBoundary(t *testing.T) {
	for _, mode := range []tcp.CongestionMode{tcp.CongestionReno, tcp.CongestionCubic} {
		t.Run(string(mode), func(t *testing.T) {
			control := newClassicLossTestControl(mode)
			control.ecnNegotiated = true
			control.policy.OnECN(congestioncontrol.ECN{FlightBytes: 7168})
			control.recordReduction(8193)
			threshold := control.policy.State().ThresholdBytes
			classicLossTestDuplicates(t, &control, 1025, true)
			control.acknowledge(congestioncontrol.ACK{
				CumulativeACK: 3073, NewBytes: 2048, FlightBytes: 5120, ECN: true,
			})
			classicLossTestDuplicates(t, &control, 3073, true)
			if control.reductionEndSeq != 8193 || control.policy.State().ThresholdBytes != threshold {
				t.Fatalf("classic reentry reduced the same ECN flight again: boundary=%d state=%+v",
					control.reductionEndSeq, control.policy.State())
			}
		})
	}
}

// An RTO replaces the classic guard. ACK3073 passes the timed-out segment's
// end (2049) but not the old flight end (8193), so even a stale policy completion
// signal cannot reopen duplicate-ACK recovery for that post-timeout flight.
func TestClassicCompletionCannotReleasePostTimeoutFlightGuard(t *testing.T) {
	for _, mode := range []tcp.CongestionMode{tcp.CongestionReno, tcp.CongestionCubic} {
		t.Run(string(mode), func(t *testing.T) {
			control := newClassicLossTestControl(mode)
			classicLossTestDuplicates(t, &control, 1025, true)
			control.onDataTimeout(packetmodel.Packet{Seq: 1025, Size: 1024}, 7168, 8193, 0, true)
			control.policy = &staleClassicCompletionPolicy{Policy: control.policy}
			control.acknowledge(congestioncontrol.ACK{
				CumulativeACK: 3073, NewBytes: 2048, FlightBytes: 5120,
			})
			if control.timedOutSegmentEnd != 0 || control.loss.untilSeq != 8193 ||
				control.loss.guardFromDuplicateACKs {
				t.Fatalf("classic completion released the timeout flight guard: timedOutEnd=%d loss=%+v",
					control.timedOutSegmentEnd, control.loss)
			}
			classicLossTestDuplicates(t, &control, 3073, false)
			control.acknowledge(congestioncontrol.ACK{CumulativeACK: 8193, NewBytes: 5120})
			if control.loss.untilSeq != 0 {
				t.Fatal("the full-flight ACK did not release the timeout guard")
			}
		})
	}
}

type staleClassicCompletionPolicy struct {
	congestioncontrol.Policy
}

func (policy *staleClassicCompletionPolicy) OnACK(ack congestioncontrol.ACK) congestioncontrol.ACKResponse {
	response := policy.Policy.OnACK(ack)
	response.ClassicRecoveryComplete = true
	return response
}

func newClassicLossTestControl(mode tcp.CongestionMode) congestionControl {
	config := tcp.DefaultCongestionConfig()
	config.Mode = mode
	config.InitialWindowSegments = 8
	control := newCongestionControl(config)
	control.acknowledge(congestioncontrol.ACK{CumulativeACK: 1025, NewBytes: 1024, FlightBytes: 7168})
	return control
}

// Window-preserving duplicate ACKs qualify in the receive path; this tests the
// subsequent loss decision without scheduling any intervening new payload.
func classicLossTestDuplicates(t *testing.T, control *congestionControl, ack uint64, wantRetry bool) {
	t.Helper()
	flight := uint64(8193) - ack
	for count := 1; count <= 3; count++ {
		retry := control.duplicateACK(flight, int(flight/1024), 8193, ack, 0, false)
		if want := wantRetry && count == 3; retry != want {
			t.Fatalf("duplicate %d at ACK%d requested retry=%v, want %v: loss=%+v",
				count, ack, retry, want, control.loss)
		}
	}
}
