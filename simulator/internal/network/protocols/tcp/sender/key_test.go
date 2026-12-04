package sender

import (
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"testing"
	"time"

	"load-balancer/engine"
)

func TestSenderSharesOneImmutableKeyAcrossPackets(t *testing.T) {
	h := newSACKHarness(t, true, true, 8192)
	key := h.client.Key()
	shared := h.sent[0].Key
	if shared == nil || *shared != key || h.client.KeyRef() != shared {
		t.Fatal("SYN lost its connection key")
	}

	// Public snapshots cannot change the key retained by pending packets.
	snapshot := h.client.GetState()
	snapshot.Key.SrcPort++
	key.SrcPort++
	if h.client.Key() != *shared || h.client.GetState().Key != *shared {
		t.Fatal("changing a public key snapshot changed the connection")
	}

	// SYN, handshake ACK, data, retransmission and FIN share the same allocation.
	h.runUntil(time.Second)
	h.acknowledge(8193)
	h.runUntil(h.engine.Now())
	if h.client.KeyRef() != shared {
		t.Fatal("TCP work changed the sender's shared key address")
	}
	flags := packetmodel.Flag(0)
	for _, packet := range h.sent {
		if packet.Key != shared {
			t.Fatal("an emitted packet allocated another connection key")
		}
		flags |= packet.Flag
	}
	if flags&(packetmodel.FlagSYN|packetmodel.FlagPSH|packetmodel.FlagFIN) != packetmodel.FlagSYN|packetmodel.FlagPSH|packetmodel.FlagFIN ||
		h.client.transfer.dataRetransmissions == 0 {
		t.Fatal("the test did not exercise data, retransmission and close")
	}
}

func TestSenderOwnsConstructorKeyAndMatchesPacketKeyValues(t *testing.T) {
	e := engine.New(time.Second)
	key := packetmodel.ClientKey{Protocol: packetmodel.TCP, SrcPort: 1000}
	source := NewSender(e, key)
	t.Cleanup(source.Shutdown)
	key.SrcPort++
	if source.key == &key || source.Key().SrcPort != 1000 {
		t.Fatal("the sender retained the caller's mutable constructor argument")
	}

	source.EstablishConnection()
	equalKey := source.Key()
	if source.key == &equalKey {
		t.Fatal("the reply key must have distinct storage")
	}
	source.HandlePacket(packetmodel.Packet{Flag: packetmodel.FlagSYN | packetmodel.FlagACK, Ack: 1})
	if source.IsHandshakeCompleted() {
		t.Fatal("a keyless SYN-ACK completed the handshake")
	}
	source.HandlePacket(packetmodel.Packet{
		Key: &equalKey, Flag: packetmodel.FlagSYN | packetmodel.FlagACK, Ack: 1,
		ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes,
	})
	if !source.IsHandshakeCompleted() {
		t.Fatal("an equal-valued key in separate storage did not match the sender")
	}

	wrongKey := equalKey
	wrongKey.SrcPort++
	source.HandlePacket(packetmodel.Packet{Key: &wrongKey, Flag: packetmodel.FlagRST, Seq: 1})
	source.HandlePacket(packetmodel.Packet{Flag: packetmodel.FlagRST, Seq: 1})
	if source.IsTerminated() {
		t.Fatal("a foreign or missing key reset the connection")
	}
}
