package receiver

import (
	packetmodel "load-balancer/internal/network/packet"
	"testing"
	"time"

	"load-balancer/engine"
)

// A lost ECE ACK must not lose the signal. Valid CWR clears it, and CE on that
// same packet starts fresh feedback. Invalid receive positions cannot clear ECE.
func TestReceiverECNEchoPersistsThroughCWRAndFIN(t *testing.T) {
	e := engine.New(time.Second)
	var replies []packetmodel.Packet
	receiver := NewReceiver(e, ReceiverCallbacks{Send: func(pkt packetmodel.Packet) { replies = append(replies, pkt) }})
	defer receiver.Shutdown()
	receiver.SetECNEnabled(true)
	receiver.SetReceiveBufferBytes(16)
	key := packetmodel.ClientKey{
		SrcIP:    packetmodel.MustParseIPv4("10.0.0.1"),
		SrcPort:  1000,
		DstIP:    packetmodel.MustParseIPv4("10.0.0.2"),
		DstPort:  80,
		Protocol: packetmodel.TCP,
	}
	receiver.HandlePacket(packetmodel.Packet{Key: &key, Flag: packetmodel.FlagSYN | packetmodel.FlagECE | packetmodel.FlagCWR})
	receiver.HandlePacket(packetmodel.Packet{Key: &key, Flag: packetmodel.FlagACK, Seq: 1, Ack: 1})
	data := packetmodel.Packet{Key: &key, Flag: packetmodel.FlagPSH | packetmodel.FlagACK, Seq: 1, Ack: 1, Size: 4,
		ECN: packetmodel.ECN{Codepoint: packetmodel.CE}}
	receiver.HandlePacket(data)
	if replies[len(replies)-1].Flag&packetmodel.FlagECE == 0 {
		t.Fatal("marked payload was not echoed")
	}
	// This CWR is outside the receive window. Its duplicate ACK keeps ECE.
	data.Seq, data.Flag, data.ECN.Codepoint = 100, packetmodel.FlagPSH|packetmodel.FlagACK|packetmodel.FlagCWR, packetmodel.NotECT
	receiver.HandlePacket(data)
	if replies[len(replies)-1].Flag&packetmodel.FlagECE == 0 {
		t.Fatal("out-of-window CWR cleared congestion feedback")
	}
	data.Seq, data.ECN.Codepoint = 5, packetmodel.CE
	receiver.HandlePacket(data)
	if replies[len(replies)-1].Flag&packetmodel.FlagECE == 0 {
		t.Fatal("CWR+CE lost the new congestion signal")
	}
	data.Seq, data.ECN.Codepoint = 9, packetmodel.ECT0
	receiver.HandlePacket(data)
	if replies[len(replies)-1].Flag&packetmodel.FlagECE != 0 {
		t.Fatal("valid CWR failed to clear the old congestion signal")
	}
	data.Seq, data.Flag, data.ECN.Codepoint = 13, packetmodel.FlagPSH|packetmodel.FlagACK, packetmodel.CE
	receiver.HandlePacket(data)
	receiver.HandlePacket(packetmodel.Packet{Key: &key, Flag: packetmodel.FlagFIN | packetmodel.FlagACK, Seq: 17, Ack: 1})
	finACK := replies[len(replies)-1]
	if finACK.Flag != packetmodel.FlagFIN|packetmodel.FlagACK|packetmodel.FlagECE || finACK.ECN.Codepoint != packetmodel.NotECT {
		t.Fatalf("FIN/ACK omitted pending ECE or marked control traffic: %+v", finACK)
	}
	if state := receiver.GetECNState(); state.ReceivedCEPacketCount != 3 || state.SentECECount != 5 {
		t.Fatalf("receiver feedback counters are wrong: %+v", state)
	}
}

// Payload callbacks can remove the connection and replace it under the same key.
// ECN feedback from the old packet must never mutate or acknowledge the replacement.
func TestReceiverECNRespectsConnectionIdentityAfterPayloadCallback(t *testing.T) {
	e := engine.New(time.Second)
	key := packetmodel.ClientKey{
		SrcIP:    packetmodel.MustParseIPv4("10.0.0.1"),
		SrcPort:  1000,
		DstIP:    packetmodel.MustParseIPv4("10.0.0.2"),
		DstPort:  80,
		Protocol: packetmodel.TCP,
	}
	var receiver *Receiver
	var replies []packetmodel.Packet
	receiver = NewReceiver(e, ReceiverCallbacks{
		Send: func(pkt packetmodel.Packet) { replies = append(replies, pkt) },
		OnPayloadReceived: func(int) {
			receiver.ForgetConnection(key)
			receiver.HandlePacket(packetmodel.Packet{Key: &key, Flag: packetmodel.FlagSYN, Seq: 100})
		},
	})
	defer receiver.Shutdown()
	receiver.SetECNEnabled(true)
	receiver.HandlePacket(packetmodel.Packet{Key: &key, Flag: packetmodel.FlagSYN | packetmodel.FlagECE | packetmodel.FlagCWR})
	receiver.HandlePacket(packetmodel.Packet{Key: &key, Flag: packetmodel.FlagACK, Seq: 1, Ack: 1, Size: 4,
		ECN: packetmodel.ECN{Codepoint: packetmodel.CE}})
	if len(replies) != 2 || replies[1].Flag != packetmodel.FlagSYN|packetmodel.FlagACK ||
		receiver.connections[key].ecnEcho || receiver.GetECNState().Negotiated {
		t.Fatalf("old ECN receive affected the replacement connection: replies=%+v state=%+v", replies, receiver.GetECNState())
	}
}
