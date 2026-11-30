package receiver

import (
	"testing"
	"time"

	"load-balancer/model"
)

// Compact IPv4 addresses and protocol identifiers retain the original text encoding.
func TestSYNCookiePreservesProtocolEncoding(t *testing.T) {
	var secret [32]byte
	for index := range secret {
		secret[index] = byte(index)
	}
	receiver := Receiver{synCookieKey: secret, synCookieEpoch: 3}
	key := model.ClientKey{
		SrcIP: model.MustParseIPv4("192.0.2.1"), SrcPort: 40000,
		DstIP: model.MustParseIPv4("198.18.0.1"), DstPort: 80,
	}

	// Fixed HMAC vectors use length-prefixed dotted IPv4 addresses and "TCP"/"UDP" names.
	for _, example := range []struct {
		protocol model.Protocol
		cookie   uint64
	}{
		{model.TCP, 5818897428718350467},
		{model.UDP, 6023478667231581343},
	} {
		key.Protocol = example.protocol
		if got := receiver.makeSYNCookie(key, 12345, 7, 3); got != example.cookie {
			t.Fatalf("%s cookie=%d; want %d", example.protocol, got, example.cookie)
		}
	}
}

// Tuple components, initial byte position, tag and negotiated option bits are all authenticated.
func TestSYNCookieRejectsForgedTupleISNAndOptions(t *testing.T) {
	for _, example := range []struct {
		name string
		edit func(*model.Packet)
	}{
		{"source IP", func(pkt *model.Packet) { pkt.Key.SrcIP = model.MustParseIPv4("10.0.0.9") }},
		{"source port", func(pkt *model.Packet) { pkt.Key.SrcPort++ }},
		{"destination IP", func(pkt *model.Packet) { pkt.Key.DstIP = model.MustParseIPv4("10.0.0.9") }},
		{"destination port", func(pkt *model.Packet) { pkt.Key.DstPort++ }},
		{"client initial sequence", func(pkt *model.Packet) { pkt.Seq++ }},
		{"tag", func(pkt *model.Packet) { pkt.Ack = ((pkt.Ack - 1) ^ (1 << 12)) + 1 }},
		{"SACK option", func(pkt *model.Packet) { pkt.Ack = ((pkt.Ack - 1) ^ synCookieSACK) + 1 }},
		{"ECN option", func(pkt *model.Packet) { pkt.Ack = ((pkt.Ack - 1) ^ synCookieECN) + 1 }},
	} {
		t.Run(example.name, func(t *testing.T) {
			f := newCookieFixture(t)
			ack := cookieReply(f.challenge(t, f.key, 50))
			forgedKey := *ack.Key
			ack.Key = &forgedKey
			example.edit(&ack)
			f.receiver.HandlePacket(ack)
			if len(f.receiver.connections) != 0 || f.receiver.GetSYNCookieStats() != statsFrom(1, 0, 1) {
				t.Fatal("forged cookie was accepted or did not count exactly one validation rejection")
			}
		})
	}
}

// A challenge remains valid in the next 30-second bucket, then expires without retained timers.
func TestSYNCookieAcceptsPreviousBucketAndRejectsStaleChallenge(t *testing.T) {
	for _, at := range []time.Duration{29 * time.Second, 30 * time.Second, 60*time.Second - time.Nanosecond, 60 * time.Second} {
		f := newCookieFixture(t)
		f.runUntil(t, 29*time.Second)
		ack := cookieReply(f.challenge(t, f.key, 0))
		f.runUntil(t, at)
		f.receiver.HandlePacket(ack)
		accepted, invalid := uint64(1), uint64(0)
		if at == 60*time.Second {
			accepted, invalid = 0, 1
		}
		if f.receiver.GetSYNCookieStats() != statsFrom(1, accepted, invalid) || f.engine.Pending() != 0 {
			t.Fatalf("cookie bucket boundary at %s changed validity or scheduled expiration work", at)
		}
	}
}

// Off stops validation immediately; re-enabling and physical reset invalidate old challenges through the epoch.
func TestSYNCookieOffAndResetPreserveEstablishedFlowsAndInvalidateOutstandingChallenges(t *testing.T) {
	f := newCookieFixture(t)
	first := cookieReply(f.challenge(t, f.key, 10))
	f.receiver.HandlePacket(first)
	secondKey := f.key
	secondKey.SrcPort++
	second := cookieReply(f.challenge(t, secondKey, 0))
	f.receiver.SetSYNCookies(model.SYNCookiesOff)
	f.receiver.HandlePacket(second)
	data := first
	data.Size = 4
	f.receiver.HandlePacket(data)
	if f.receiver.ReceivedPayloadBytes() != 4 || f.receiver.activeConnections != 1 ||
		f.receiver.GetSYNCookieStats() != statsFrom(2, 1, 0) {
		t.Fatal("turning off cookies disrupted an established flow or kept validating outstanding challenges")
	}
	f.receiver.SetSYNCookies(model.SYNCookiesOnOverflow)
	f.receiver.HandlePacket(second)
	if f.receiver.GetSYNCookieStats() != statsFrom(2, 1, 1) {
		t.Fatal("re-enabling cookies restored a challenge issued before the off transition")
	}
	f.receiver.ResetConnections()
	f.receiver.HandlePacket(first)
	if len(f.receiver.connections) != 0 || f.receiver.GetSYNCookieStats() != statsFrom(2, 1, 2) {
		t.Fatal("physical reset allowed an old challenge to recreate a pre-reset connection")
	}
	f.receiver.HandlePacket(cookieReply(f.challenge(t, f.key, 10)))
	if f.receiver.GetSYNCookieStats() != statsFrom(3, 2, 2) {
		t.Fatal("a new challenge could not recover after reset")
	}
}

// Non-candidates and unsupported packet shapes stay outside authentication accounting.
func TestSYNCookieIgnoresUnmarkedAndMalformedUnknownPackets(t *testing.T) {
	f := newCookieFixture(t)
	ack := cookieReply(f.challenge(t, f.key, 0))
	for _, edit := range []func(*model.Packet){
		func(pkt *model.Packet) { pkt.Ack = 1 },
		func(pkt *model.Packet) { pkt.Seq = 0 },
		func(pkt *model.Packet) { pkt.Flag = model.FlagRST | model.FlagACK },
		func(pkt *model.Packet) { pkt.Flag |= model.FlagFIN; pkt.Size = 1 },
		func(pkt *model.Packet) { pkt.Flag |= model.FlagPSH },
		func(pkt *model.Packet) { pkt.Flag |= model.FlagURG },
		func(pkt *model.Packet) { pkt.SACKPermitted = true },
	} {
		packet := ack
		edit(&packet)
		f.receiver.HandlePacket(packet)
	}
	if len(f.receiver.connections) != 0 || f.receiver.GetSYNCookieStats() != statsFrom(1, 0, 0) {
		t.Fatal("an ordinary stray ACK or malformed packet became a cookie validation attempt")
	}
	keyless := newCookieFixture(t)
	keyless.receiver.hasSYNCookieKey = false
	keyless.receiver.HandlePacket(ack)
	if keyless.receiver.GetSYNCookieStats() != (model.SYNCookieStats{}) {
		t.Fatal("a keyless receiver tried to validate an unknown marked ACK")
	}
}
