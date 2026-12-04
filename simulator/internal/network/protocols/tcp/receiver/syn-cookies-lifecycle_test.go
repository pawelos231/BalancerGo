package receiver

import (
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"testing"
)

// Lost third ACK recovery accepts the first segment, preserves SACK/ECN and uses the cookie ISN through FIN.
func TestSYNCookieFirstDataRecoverySACKECNAndFIN(t *testing.T) {
	f := newCookieFixture(t)
	challenge := f.challenge(t, f.key, 20)
	data := cookieReply(challenge)
	data.Flag |= packetmodel.FlagPSH
	data.Size = 4
	later := data
	later.Seq += 4
	f.receiver.HandlePacket(later)
	if len(f.receiver.connections) != 0 || f.receiver.GetSYNCookieStats() != statsFrom(1, 0, 1) {
		t.Fatal("a later out-of-order segment invented a recoverable client ISN")
	}
	data.ECN.Codepoint = packetmodel.CE
	f.receiver.HandlePacket(data)
	if f.receiver.ReceivedPayloadBytes() != 4 || f.replies[len(f.replies)-1].Flag&packetmodel.FlagECE == 0 {
		t.Fatal("first data retransmission did not recover payload and negotiated ECN")
	}
	outOfOrder := data
	outOfOrder.Seq += 8
	outOfOrder.ECN.Codepoint = packetmodel.NotECT
	f.receiver.HandlePacket(outOfOrder)
	ack := f.replies[len(f.replies)-1]
	if ack.Ack != data.Seq+4 || ack.SACKBlockCount != 1 ||
		ack.SACKBlocks[0] != (packetmodel.SACKBlock{Start: data.Seq + 8, End: data.Seq + 12}) {
		t.Fatalf("recovered SACK agreement lost an out-of-order range: %+v", ack)
	}
	missing := data
	missing.Seq += 4
	missing.Flag |= packetmodel.FlagCWR
	missing.ECN.Codepoint = packetmodel.NotECT
	f.receiver.HandlePacket(missing)
	ack = f.replies[len(f.replies)-1]
	if ack.Ack != data.Seq+12 || ack.Flag&packetmodel.FlagECE != 0 || f.receiver.ReceivedPayloadBytes() != 12 {
		t.Fatal("gap recovery or CWR handling changed after cookie recovery")
	}
	f.receiver.HandlePacket(packetmodel.Packet{Key: &f.key, Flag: packetmodel.FlagFIN | packetmodel.FlagACK, Seq: data.Seq + 12, Ack: challenge.Seq + 1})
	fin := f.replies[len(f.replies)-1]
	if fin.Flag != packetmodel.FlagFIN|packetmodel.FlagACK || fin.Seq != challenge.Seq+1 || fin.Ack != data.Seq+13 || f.peerFIN != 0 {
		t.Fatalf("cookie FIN used the wrong server ISN or invented a SYN-to-FIN duration: %+v", fin)
	}
	f.receiver.HandlePacket(packetmodel.Packet{Key: &f.key, Flag: packetmodel.FlagACK, Seq: data.Seq + 13, Ack: fin.Seq + 1})
	if len(f.receiver.connections) != 0 || len(f.receiver.connectionsByKeyRef) != 0 ||
		f.receiver.activeConnections != 0 || f.receiver.halfOpenConnections != 0 ||
		f.engine.Pending() != 0 || f.receiver.GetSYNCookieStats() != statsFrom(1, 1, 1) {
		t.Fatal("cookie flow did not close cleanly or changed authentication accounting")
	}
}

// A pure FIN/ACK can recover and close an empty cookie stream without recording a fabricated lifetime.
func TestSYNCookieFirstFINRecovery(t *testing.T) {
	f := newCookieFixture(t)
	ack := cookieReply(f.challenge(t, f.key, 0))
	ack.Flag |= packetmodel.FlagFIN
	f.receiver.HandlePacket(ack)
	fin := f.replies[len(f.replies)-1]
	if fin.Flag != packetmodel.FlagFIN|packetmodel.FlagACK || fin.Seq != ack.Ack || fin.Ack != ack.Seq+1 ||
		f.peerFIN != 0 || f.receiver.GetSYNCookieStats() != statsFrom(1, 1, 0) {
		t.Fatalf("pure FIN recovery lost sequence positions or counted unknown lifetime: %+v", fin)
	}
	f.receiver.HandlePacket(packetmodel.Packet{Key: &f.key, Flag: packetmodel.FlagACK, Seq: ack.Seq + 1, Ack: fin.Seq + 1})
	if f.engine.Pending() != 0 || len(f.receiver.connections) != 0 {
		t.Fatal("pure FIN recovery retained connection work after its final ACK")
	}
}

// Host callbacks can reset or stop the receiver without allowing an old attempt to create state or emit a reply.
func TestSYNCookieCallbacksCanInvalidateChallengeAndRecovery(t *testing.T) {
	for _, phase := range []string{"overflow reset", "overflow stop", "admission reset", "admission stop", "counts stop", "send stop"} {
		t.Run(phase, func(t *testing.T) {
			f := newCookieFixture(t)
			if phase == "overflow reset" || phase == "overflow stop" {
				f.receiver.callbacks.CanOpenOverflow = func() bool {
					if phase == "overflow reset" {
						f.receiver.ResetConnections()
					} else {
						f.receiver.Shutdown()
					}
					return true
				}
				f.receiver.HandlePacket(packetmodel.Packet{Key: &f.key, Flag: packetmodel.FlagSYN})
				if len(f.replies) != 0 || f.rejected != 0 || f.receiver.GetSYNCookieStats() != (tcp.SYNCookieStats{}) {
					t.Fatal("invalidated overflow callback emitted a challenge or rejection")
				}
				return
			}
			if phase == "send stop" {
				f.receiver.callbacks.Send = func(packetmodel.Packet) { f.receiver.Shutdown() }
				f.receiver.HandlePacket(packetmodel.Packet{Key: &f.key, Flag: packetmodel.FlagSYN})
			} else {
				ack := cookieReply(f.challenge(t, f.key, 0))
				ack.Size = 4
				if phase == "counts stop" {
					f.receiver.callbacks.OnConnectionCounts = func(active, _ uint32) {
						if active > 0 {
							f.receiver.Shutdown()
						}
					}
				} else {
					f.receiver.callbacks.CanEstablish = func() bool {
						if phase == "admission reset" {
							f.receiver.ResetConnections()
						} else {
							f.receiver.Shutdown()
						}
						return true
					}
				}
				f.receiver.HandlePacket(ack)
				if len(f.replies) != 1 {
					t.Fatal("invalidated recovery emitted an ACK for old data")
				}
			}
			if len(f.receiver.connections) != 0 || f.engine.Pending() != 0 || f.receiver.ReceivedPayloadBytes() != 0 ||
				f.receiver.activeConnections != 0 || f.receiver.halfOpenConnections != 0 {
				t.Fatal("reentrant lifecycle callback left old cookie state, payload or timers")
			}
		})
	}
}

// Replacement connections created by host callbacks keep their own state and never receive the old packet's payload.
func TestSYNCookieRecoveryPreservesCallbackReplacement(t *testing.T) {
	for _, phase := range []string{"admission", "counts", "payload"} {
		t.Run(phase, func(t *testing.T) {
			f := newCookieFixture(t)
			ack := cookieReply(f.challenge(t, f.key, 0))
			ack.Size = 4
			replace := func() {
				f.receiver.ForgetConnection(f.key)
				f.receiver.callbacks.CanOpen = func() bool { return true }
				f.receiver.HandlePacket(packetmodel.Packet{Key: &f.key, Flag: packetmodel.FlagSYN, Seq: 500})
			}
			switch phase {
			case "admission":
				f.receiver.callbacks.CanEstablish = func() bool { replace(); return false }
			case "counts":
				f.receiver.callbacks.OnConnectionCounts = func(active, _ uint32) {
					if active > 0 {
						replace()
					}
				}
			case "payload":
				f.receiver.callbacks.OnPayloadReceived = func(int) { replace() }
			}
			f.receiver.HandlePacket(ack)
			conn := f.receiver.connections[f.key]
			if conn == nil || conn.peerInitialSeq != 500 || conn.established || f.receiver.halfOpenConnections != 1 ||
				f.receiver.activeConnections != 0 || len(f.replies) != 2 || f.replies[1].Seq != 0 ||
				f.receiver.GetSYNCookieStats().ValidationDroppedPackets != 0 {
				t.Fatalf("old cookie packet removed or acknowledged its replacement: conn=%+v, replies=%+v", conn, f.replies)
			}
		})
	}
}
