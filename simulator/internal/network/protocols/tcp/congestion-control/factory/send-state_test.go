package factory

import (
	"load-balancer/internal/network/protocols/tcp"
	"testing"
	"time"

	congestioncontrol "load-balancer/internal/network/protocols/tcp/congestion-control"
)

// Growing or reducing cwnd must leave both readers reporting the same send limits.
func TestSendStateMatchesFullStateAfterPolicyEvents(t *testing.T) {
	for _, mode := range []tcp.CongestionMode{
		tcp.CongestionNone, tcp.CongestionReno, tcp.CongestionTahoe,
		tcp.CongestionNewReno, tcp.CongestionCubic,
	} {
		t.Run(string(mode), func(t *testing.T) {
			const mss = 1460
			config := tcp.DefaultCongestionConfig()
			config.Mode = mode
			config.InitialWindowSegments = 8
			config.FastRetransmit = mode != tcp.CongestionNone
			policy := NewWithMSS(config, mss)
			reader, ok := policy.(interface {
				SendState() congestioncontrol.SendState
			})
			if !ok {
				t.Fatal("built-in policy has no SendState reader")
			}
			check := func(event string) {
				t.Helper()
				full := policy.State()
				want := congestioncontrol.SendState{
					WindowBytes:   full.WindowBytes,
					NextSendAt:    full.NextSendAt,
					LimitsNewData: full.LimitsNewData,
				}
				if got := reader.SendState(); got != want {
					t.Fatalf("after %s: SendState=%+v, full state=%+v", event, got, full)
				}
			}

			// Ordinary ACKs grow the window; idle restart can shrink it again.
			check("initialization")
			policy.OnACK(congestioncontrol.ACK{
				NewBytes:      mss,
				CumulativeACK: mss + 1,
			})
			check("ACK growth")
			policy.OnIdle()
			check("idle restart")

			// A missing segment starts recovery; partial and full ACKs advance it.
			policy.OnLoss(congestioncontrol.Loss{
				Kind:            congestioncontrol.FastRetransmitLoss,
				FlightBytes:     8 * mss,
				CumulativeACK:   mss + 1,
				NextSendSeq:     9*mss + 1,
				PendingSegments: 8,
			})
			check("fast loss")
			policy.OnDuplicateACK()
			check("duplicate ACK")
			policy.OnACK(congestioncontrol.ACK{
				NewBytes:      mss,
				CumulativeACK: 2*mss + 1,
				FlightBytes:   7 * mss,
			})
			check("partial recovery ACK")
			policy.OnACK(congestioncontrol.ACK{
				NewBytes:      7 * mss,
				CumulativeACK: 9*mss + 1,
			})
			check("full recovery ACK")

			// ECN reduces cwnd without claiming a packet was lost.
			policy.OnECN(congestioncontrol.ECN{FlightBytes: 8 * mss})
			check("ECN reduction")
			policy.OnACK(congestioncontrol.ACK{
				NewBytes: mss,
				ECN:      true,
			})
			check("ECE ACK")

			// SACK repairs gaps while the sender still has later bytes in flight.
			policy.OnLoss(congestioncontrol.Loss{
				Kind:            congestioncontrol.FastRetransmitLoss,
				FlightBytes:     8 * mss,
				CumulativeACK:   9*mss + 1,
				NextSendSeq:     17*mss + 1,
				PendingSegments: 8,
				SACKRecovery:    true,
			})
			check("SACK loss")
			policy.OnACK(congestioncontrol.ACK{
				NewBytes:      mss,
				CumulativeACK: 10*mss + 1,
				SACKRecovery:  true,
			})
			check("partial SACK ACK")
			policy.OnACK(congestioncontrol.ACK{
				NewBytes:        7 * mss,
				CumulativeACK:   17*mss + 1,
				SACKRecovery:    true,
				EndSACKRecovery: true,
			})
			check("full SACK ACK")

			// Timeout and lifecycle notifications must keep the readers in agreement too.
			policy.OnLoss(congestioncontrol.Loss{
				Kind:        congestioncontrol.TimeoutLoss,
				FlightBytes: 8 * mss,
			})
			check("timeout")
			policy.OnLoss(congestioncontrol.Loss{Kind: congestioncontrol.HandshakeLoss})
			check("handshake loss")
			policy.OnSenderState(congestioncontrol.SenderState{
				At:      time.Second,
				HasData: false,
			})
			check("sender observation")
			policy.OnSent(time.Second, mss)
			check("send observation")
			policy.StopRecovery()
			check("recovery reset")
		})
	}
}
