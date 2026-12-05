package factory

import (
	"fmt"
	"load-balancer/internal/network/protocols/tcp"
	"testing"

	"load-balancer/internal/network/protocols/tcp/congestion-control"
)

// Marking eight MSS leaves four MSS (CUBIC: 5.6 MSS), with no missing-packet state.
// ECE ACKs still confirm delivery, but do not immediately undo the reduction.
func TestECNReducesWithoutFastRecoveryOrACKGrowth(t *testing.T) {
	for _, mode := range ecnTestModes() {
		t.Run(string(mode), func(t *testing.T) {
			policy := newECNTestPolicy(mode, 8)
			policy.OnECN(congestioncontrol.ECN{FlightBytes: 8192})
			want := uint64(4096)
			if mode == tcp.CongestionCubic {
				want = 5734
			}
			state := policy.State()
			if state.WindowBytes != want || state.ThresholdBytes != want || state.Phase == "fastRecovery" {
				t.Fatalf("ECN entered loss recovery or used the wrong reduction: %+v", state)
			}

			response := policy.OnACK(congestioncontrol.ACK{NewBytes: 8192, CumulativeACK: 8193, ECN: true})
			policy.OnDuplicateACK()
			if response != (congestioncontrol.ACKResponse{}) || policy.State() != state {
				t.Fatalf("ECE ACK requested a retry or grew cwnd: response=%+v, state=%+v", response, policy.State())
			}
		})
	}
}

// ECN's one-reduction rule must not hide a real hole from the SACK repair path.
func TestLossAfterECNRepairsWithoutReducingThresholdAgain(t *testing.T) {
	for _, mode := range ecnTestModes() {
		t.Run(string(mode), func(t *testing.T) {
			policy := newECNTestPolicy(mode, 8)
			policy.OnECN(congestioncontrol.ECN{FlightBytes: 8192})
			threshold := policy.State().ThresholdBytes
			response := policy.OnLoss(congestioncontrol.Loss{
				Kind: congestioncontrol.FastRetransmitLoss, FlightBytes: 4096,
				CumulativeACK: 1, NextSendSeq: 8193, PendingSegments: 4,
				SACKRecovery: true, AlreadyReduced: true,
			})
			state := policy.State()
			wantRecovery := mode != tcp.CongestionTahoe
			if response.SuppressFastRetransmit || state.ThresholdBytes != threshold ||
				state.WindowBytes != threshold || (state.Phase == "fastRecovery") != wantRecovery {
				t.Fatalf("ECN prevented repair or loss reduced the same flight again: response=%+v, state=%+v", response, state)
			}

			// A lost retransmission still invokes the ordinary one-MSS timeout response.
			policy.OnLoss(congestioncontrol.Loss{Kind: congestioncontrol.TimeoutLoss, FlightBytes: 4096, NextSendSeq: 8193})
			if state := policy.State(); state.WindowBytes != tcp.SEGMENT_SIZE || state.Phase != "slowStart" {
				t.Fatalf("a real RTO after ECN did not restart slow start: %+v", state)
			}
		})
	}
}

// The two-MSS threshold floor must not keep the actual ECN window above one MSS.
// TCP owns the additional retransmission-timer backoff at this minimum.
func TestPersistentECNReachesOneMSS(t *testing.T) {
	for _, mode := range ecnTestModes() {
		t.Run(string(mode), func(t *testing.T) {
			policy := newECNTestPolicy(mode, 2)
			for count := 0; count < 4; count++ {
				policy.OnECN(congestioncontrol.ECN{FlightBytes: policy.State().WindowBytes})
			}
			if state := policy.State(); state.WindowBytes != tcp.SEGMENT_SIZE || state.ThresholdBytes != 2*tcp.SEGMENT_SIZE {
				t.Fatalf("persistent ECN failed to reach the one-MSS floor: %+v", state)
			}
		})
	}
}

// Loss after ECN respects the existing threshold without halving it again.
// Classic/SACK retain a lower ECN window; PRR completes at the threshold.
func TestLossAfterECNUsesExistingThresholdAndRecoveryFloor(t *testing.T) {
	for _, mode := range []tcp.CongestionMode{tcp.CongestionReno, tcp.CongestionNewReno, tcp.CongestionCubic} {
		for _, setup := range []string{"smallFlight", "oneMSS", "oneMSSCeiling"} {
			for _, recovery := range []string{"classic", "sack", "prr"} {
				t.Run(fmt.Sprintf("%s/%s/%s", mode, setup, recovery), func(t *testing.T) {
					config := tcp.DefaultCongestionConfig()
					config.Mode, config.InitialWindowSegments = mode, 16
					flight := uint64(4 * tcp.SEGMENT_SIZE)
					if setup == "oneMSSCeiling" {
						config.MaximumWindowSegments = 1
						flight = tcp.SEGMENT_SIZE
					}
					policy := New(config)
					policy.OnECN(congestioncontrol.ECN{FlightBytes: flight})
					if setup == "oneMSS" {
						for count := 0; count < 16; count++ {
							policy.OnECN(congestioncontrol.ECN{FlightBytes: policy.State().WindowBytes})
						}
					}
					threshold := policy.State().ThresholdBytes
					base := min(policy.State().WindowBytes, threshold)
					sack := recovery != "classic"
					response := policy.OnLoss(congestioncontrol.Loss{
						Kind: congestioncontrol.FastRetransmitLoss, FlightBytes: 1024,
						CumulativeACK: 1, NextSendSeq: 100, PendingSegments: 4,
						AlreadyReduced: true, SACKRecovery: sack,
					})
					want := base
					if !sack {
						want += 3 * tcp.SEGMENT_SIZE
					}
					if setup == "oneMSSCeiling" {
						want = min(want, tcp.SEGMENT_SIZE)
					}
					if state := policy.State(); response.SuppressFastRetransmit ||
						state.WindowBytes != want || state.ThresholdBytes != threshold {
						t.Fatalf("entry: window=%d threshold=%d, want window=%d threshold=%d; response=%+v",
							state.WindowBytes, state.ThresholdBytes, want, threshold, response)
					}
					if sack {
						policy.OnACK(congestioncontrol.ACK{CumulativeACK: 50, NewBytes: 1, SACKRecovery: true})
						if state := policy.State(); state.WindowBytes != want || state.Phase != "fastRecovery" {
							t.Fatalf("partial ACK completed recovery: %+v", state)
						}
					}
					policy.OnACK(congestioncontrol.ACK{
						CumulativeACK: 100, NewBytes: 1, FlightBytes: base,
						SACKRecovery: sack, EndSACKRecovery: sack,
						PRRRecovery: recovery == "prr", ECN: true,
					})
					want = base
					if recovery == "prr" {
						want = threshold
					}
					if setup == "oneMSSCeiling" {
						want = min(want, tcp.SEGMENT_SIZE)
					}
					if state := policy.State(); state.WindowBytes != want ||
						state.ThresholdBytes != threshold || state.Phase == "fastRecovery" {
						t.Fatalf("completion: %+v, want window=%d threshold=%d", state, want, threshold)
					}
				})
			}
		}
	}
}

func ecnTestModes() []tcp.CongestionMode {
	return []tcp.CongestionMode{
		tcp.CongestionReno, tcp.CongestionTahoe,
		tcp.CongestionNewReno, tcp.CongestionCubic,
	}
}

func newECNTestPolicy(mode tcp.CongestionMode, segments int) congestioncontrol.Policy {
	config := tcp.DefaultCongestionConfig()
	config.Mode = mode
	config.InitialWindowSegments = segments
	return New(config)
}
