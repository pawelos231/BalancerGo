package receiver

import (
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"testing"
	"time"

	"load-balancer/engine"
)

type cookieFixture struct {
	engine   *engine.Engine
	receiver *Receiver
	key      packetmodel.ClientKey
	replies  []packetmodel.Packet
	rejected int
	peerFIN  int
}

// A fixed explicit zero key makes cookie tests deterministic without making zero mean missing.
func newCookieFixture(t *testing.T) *cookieFixture {
	t.Helper()
	f := &cookieFixture{
		engine: engine.New(3 * time.Minute),
		key: packetmodel.ClientKey{
			SrcIP:    packetmodel.MustParseIPv4("10.0.0.1"),
			SrcPort:  1000,
			DstIP:    packetmodel.MustParseIPv4("10.0.0.2"),
			DstPort:  80,
			Protocol: packetmodel.TCP,
		},
	}
	f.receiver = NewReceiver(f.engine, ReceiverCallbacks{
		CanOpen: func() bool { return false }, CanOpenOverflow: func() bool { return true },
		Send:             func(packet packetmodel.Packet) { f.replies = append(f.replies, packet) },
		OnNewSYNRejected: func(packetmodel.Packet) { f.rejected++ },
		OnPeerFIN:        func(time.Duration) { f.peerFIN++ },
	})
	f.receiver.SetIdleTimeouts(0, 0)
	f.receiver.SetSACKEnabled(true)
	f.receiver.SetECNEnabled(true)
	f.receiver.SetSYNCookieKey([32]byte{})
	f.receiver.SetSYNCookies(tcp.SYNCookiesOnOverflow)
	t.Cleanup(f.receiver.Shutdown)
	return f
}

func (f *cookieFixture) challenge(t *testing.T, key packetmodel.ClientKey, sequence uint64) packetmodel.Packet {
	t.Helper()
	before := len(f.replies)
	f.receiver.HandlePacket(packetmodel.Packet{
		Key: &key, Seq: sequence, Flag: packetmodel.FlagSYN | packetmodel.FlagECE | packetmodel.FlagCWR, SACKPermitted: true,
	})
	if len(f.replies) != before+1 {
		t.Fatalf("SYN did not emit exactly one challenge: %+v", f.replies)
	}
	return f.replies[before]
}

func cookieReply(challenge packetmodel.Packet) packetmodel.Packet {
	return packetmodel.Packet{Key: challenge.Key, Flag: packetmodel.FlagACK, Seq: challenge.Ack, Ack: challenge.Seq + 1}
}

func (f *cookieFixture) runUntil(t *testing.T, at time.Duration) {
	t.Helper()
	if err := f.engine.RunUntil(at); err != nil {
		t.Fatal(err)
	}
}

// Challenges are stateless; a duplicate ACK only establishes and counts the recovered flow once.
func TestSYNCookieChallengeAndDirectEstablishedRecovery(t *testing.T) {
	f := newCookieFixture(t)
	challenge := f.challenge(t, f.key, 100)
	if challenge.Seq&synCookieMarker == 0 || challenge.Seq >= 1<<63 || challenge.Seq&3 != 3 ||
		challenge.Ack != 101 || challenge.Flag != packetmodel.FlagSYN|packetmodel.FlagACK|packetmodel.FlagECE || !challenge.SACKPermitted {
		t.Fatalf("cookie marker, sequence bounds or negotiated options changed: %+v", challenge)
	}
	if len(f.receiver.connections) != 0 || f.engine.Pending() != 0 || f.rejected != 0 {
		t.Fatal("a stateless challenge reserved a connection, scheduled work or reported a handshake rejection")
	}
	ack := cookieReply(challenge)
	f.receiver.HandlePacket(ack)
	f.receiver.HandlePacket(ack)
	conn := f.receiver.connections[f.key]
	stats := f.receiver.GetSYNCookieStats()
	if conn == nil || !conn.established || !conn.synTimeUnknown || !conn.sackPermitted || !conn.ecnNegotiated ||
		conn.serverInitialSeq != challenge.Seq || f.receiver.activeConnections != 1 || f.receiver.halfOpenConnections != 0 ||
		stats != (tcp.SYNCookieStats{ChallengesSent: 1, AcceptedConnections: 1}) {
		t.Fatalf("cookie recovery reserved a backlog slot, lost options or counted twice: conn=%+v, stats=%+v", conn, stats)
	}
	stats.AcceptedConnections = 999
	if f.receiver.GetSYNCookieStats().AcceptedConnections != 1 {
		t.Fatal("editing a diagnostic value changed receiver cookie counters")
	}
	// A small ACK cannot acknowledge payload on a flow whose server ISN is the cookie.
	bad := ack
	bad.Ack, bad.Size = 1, 4
	f.receiver.HandlePacket(bad)
	if f.receiver.ReceivedPayloadBytes() != 0 {
		t.Fatal("cookie-established connection accepted an ACK below its server sequence")
	}
	before := len(f.replies)
	f.receiver.HandlePacket(packetmodel.Packet{Key: &f.key, Flag: packetmodel.FlagSYN, Seq: 100})
	if len(f.replies) != before+1 || f.replies[before].Seq != challenge.Seq || f.receiver.GetSYNCookieStats() != statsFrom(1, 1, 0) {
		t.Fatal("an existing flow did not retain its original cookie ISN on a repeated SYN")
	}
}

func statsFrom(challenges, accepted, invalid uint64) tcp.SYNCookieStats {
	return tcp.SYNCookieStats{ChallengesSent: challenges, AcceptedConnections: accepted, ValidationDroppedPackets: invalid}
}

// An overflow-specific positive callback is required; a full active table must keep normal rejection behavior.
func TestSYNCookiesRequirePositiveOverflowAndDoNotReplaceExistingSYNState(t *testing.T) {
	for _, positive := range []bool{false, true} {
		f := newCookieFixture(t)
		if positive {
			f.receiver.callbacks.CanOpenOverflow = nil
		} else {
			f.receiver.callbacks.CanOpenOverflow = func() bool { return false }
		}
		f.receiver.HandlePacket(packetmodel.Packet{Key: &f.key, Flag: packetmodel.FlagSYN})
		if len(f.replies) != 0 || f.rejected != 1 || f.receiver.GetSYNCookieStats() != (tcp.SYNCookieStats{}) {
			t.Fatal("cookies bypassed a missing/negative overflow confirmation")
		}
	}
	f := newCookieFixture(t)
	f.receiver.callbacks.CanOpen = func() bool { return true }
	f.receiver.HandlePacket(packetmodel.Packet{Key: &f.key, Flag: packetmodel.FlagSYN, Seq: 10})
	f.receiver.callbacks.CanOpen = func() bool { return false }
	f.receiver.HandlePacket(packetmodel.Packet{Key: &f.key, Flag: packetmodel.FlagSYN, Seq: 10})
	if f.receiver.halfOpenConnections != 1 || len(f.replies) != 2 || f.replies[1].Seq != 0 ||
		f.receiver.GetSYNCookieStats() != (tcp.SYNCookieStats{}) {
		t.Fatal("a retransmitted ordinary SYN became a cookie or reserved another half-open slot")
	}
}

// A valid cookie can retry after active capacity returns; capacity refusal is not failed authentication.
func TestSYNCookieActiveAdmissionRefusalCanRetry(t *testing.T) {
	f := newCookieFixture(t)
	ack := cookieReply(f.challenge(t, f.key, 0))
	f.receiver.callbacks.CanEstablish = func() bool { return false }
	f.receiver.HandlePacket(ack)
	if len(f.receiver.connections) != 0 || f.receiver.GetSYNCookieStats() != statsFrom(1, 0, 0) {
		t.Fatal("active capacity refusal created a flow or counted an invalid cookie")
	}
	f.receiver.callbacks.CanEstablish = func() bool { return true }
	f.receiver.HandlePacket(ack)
	if f.receiver.activeConnections != 1 || f.receiver.GetSYNCookieStats() != statsFrom(1, 1, 0) {
		t.Fatal("valid cookie could not recover after active capacity returned")
	}
}

// Enabling requires an explicit key and unknown selectors fail before changing configuration.
func TestSYNCookieConfigurationRequiresKeyAndFreezesKeyBeforeTraffic(t *testing.T) {
	r := NewReceiver(engine.New(time.Second), ReceiverCallbacks{})
	t.Cleanup(r.Shutdown)
	for _, configure := range []func(){
		func() { r.SetSYNCookies(tcp.SYNCookiesOnOverflow) },
		func() { r.SetSYNCookies(tcp.SYNCookieMode("invalid")) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("invalid cookie configuration was accepted")
				}
			}()
			configure()
		}()
	}
	if r.synCookieMode != tcp.SYNCookiesOff || tcp.SYNCookieMode("").Valid() {
		t.Fatal("failed cookie configuration changed the ordinary default")
	}
	r.SetSYNCookieKey([32]byte{})
	r.SetSYNCookies(tcp.SYNCookiesOnOverflow)
	r.HandlePacket(packetmodel.Packet{Key: &packetmodel.ClientKey{Protocol: packetmodel.TCP}, Flag: packetmodel.FlagACK})
	r.SetSYNCookies(tcp.SYNCookiesOff)
	defer func() {
		if recover() == nil {
			t.Error("cookie key changed after traffic started")
		}
	}()
	r.SetSYNCookieKey([32]byte{1})
}
