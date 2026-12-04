package server_test

import (
	"slices"
	"testing"
	"time"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"load-balancer/nodes/server"
)

func TestReceivedPayloadCountsUniqueSegmentsAcrossFlows(t *testing.T) {
	e := engine.New(time.Second)
	s := server.NewServer(e, "srv", "backend", "10.0.0.2", 80, 1, 1, 10)
	flowA := packetmodel.ClientKey{
		SrcIP: packetmodel.IPv4FromOctets(10, 0, 0, 1), SrcPort: 1000,
		DstIP: packetmodel.IPv4FromOctets(10, 0, 0, 2), DstPort: 80,
		Protocol: packetmodel.TCP,
	}
	flowB := flowA
	flowB.SrcPort++
	var replies []packetmodel.Packet
	s.SetSender(func(pkt packetmodel.Packet) { replies = append(replies, pkt) })
	var increments []int
	var observedTotals []uint64
	s.OnPayloadReceived = func(bytes int) {
		increments = append(increments, bytes)
		observedTotals = append(observedTotals, s.GetState().ReceivedPayloadBytes)
	}
	assertTotal := func(want uint64) {
		t.Helper()
		if got := s.GetState().ReceivedPayloadBytes; got != want {
			t.Fatalf("received payload = %d, want %d", got, want)
		}
	}
	data := func(key packetmodel.ClientKey, sequence uint64, size int) {
		s.HandlePacket(packetmodel.Packet{
			Key: &key, Flag: packetmodel.FlagPSH | packetmodel.FlagACK,
			Size: size, Seq: sequence, Ack: 1,
		})
	}

	for _, flow := range []packetmodel.ClientKey{flowA, flowB} {
		s.HandlePacket(packetmodel.Packet{Key: &flow, Flag: packetmodel.FlagSYN})
		s.HandlePacket(packetmodel.Packet{Key: &flow, Flag: packetmodel.FlagACK, Seq: 1, Ack: 1})
	}
	assertTotal(0)
	if s.GetState().ActiveConnections != 2 {
		t.Fatal("fixture did not establish two independent flows")
	}
	unknown := flowA
	unknown.SrcPort += 2
	data(unknown, 1, 51)
	assertTotal(0)

	data(flowA, 1, tcp.SEGMENT_SIZE)
	assertTotal(tcp.SEGMENT_SIZE)
	data(flowA, 1, tcp.SEGMENT_SIZE)
	assertTotal(tcp.SEGMENT_SIZE)
	if got := replies[len(replies)-1]; got.Flag != packetmodel.FlagACK || got.Seq != 1 || got.Ack != 1025 {
		t.Fatalf("duplicate data was not acknowledged at the existing position: %+v", got)
	}
	// Each flow starts after its SYN and contributes only new payload bytes.
	data(flowB, 1, 13)
	assertTotal(tcp.SEGMENT_SIZE + 13)
	data(flowA, 1025, 37)
	const wantTotal = tcp.SEGMENT_SIZE + 13 + 37
	assertTotal(wantTotal)
	data(flowA, 1, tcp.SEGMENT_SIZE)
	data(flowB, 1, 13)
	assertTotal(wantTotal)
	if !slices.Equal(increments, []int{tcp.SEGMENT_SIZE, 13, 37}) {
		t.Fatalf("payload callbacks = %v", increments)
	}
	wantObserved := []uint64{tcp.SEGMENT_SIZE, tcp.SEGMENT_SIZE + 13, wantTotal}
	if !slices.Equal(observedTotals, wantObserved) {
		t.Fatalf("payload totals visible in callbacks = %v", observedTotals)
	}

	s.HandlePacket(packetmodel.Packet{Key: &flowA, Flag: packetmodel.FlagFIN | packetmodel.FlagACK, Seq: 1062, Ack: 1})
	assertTotal(wantTotal)
	s.HandlePacket(packetmodel.Packet{Key: &flowA, Flag: packetmodel.FlagACK, Seq: 1063, Ack: 2})
	s.ForgetConnection(flowB)
	s.ForgetConnection(flowB)
	if s.GetState().ActiveConnections != 0 {
		t.Fatal("closed flows remain active")
	}
	data(flowA, 1062, 99)
	assertTotal(wantTotal)
	s.Shutdown()
	data(flowB, 14, 99)
	assertTotal(wantTotal)
	fresh := server.NewServer(e, "srv", "backend", "10.0.0.2", 80, 1, 1, 10)
	if got := fresh.GetState().ReceivedPayloadBytes; got != 0 {
		t.Fatalf("fresh server received payload = %d, want 0", got)
	}
}

func TestReceivedPayloadWithLostHandshakeACK(t *testing.T) {
	e := engine.New(time.Second)
	s := server.NewServer(e, "srv", "backend", "10.0.0.2", 80, 1, 1, 10)
	flow := packetmodel.ClientKey{
		SrcIP: packetmodel.IPv4FromOctets(10, 0, 0, 1), SrcPort: 1000,
		DstIP: packetmodel.IPv4FromOctets(10, 0, 0, 2), DstPort: 80,
		Protocol: packetmodel.TCP,
	}
	s.HandlePacket(packetmodel.Packet{Key: &flow, Flag: packetmodel.FlagSYN})
	first := packetmodel.Packet{Key: &flow, Flag: packetmodel.FlagPSH | packetmodel.FlagACK, Size: 17, Seq: 1, Ack: 1}
	s.HandlePacket(first)
	s.HandlePacket(first)
	state := s.GetState()
	if state.ReceivedPayloadBytes != 17 || state.ActiveConnections != 1 || state.HalfOpenConnections != 0 {
		t.Fatalf("data completing the handshake was not counted exactly once: %+v", state)
	}

	// Failure cleanup removes live connections while preserving received history.
	s.Shutdown()
	state = s.GetState()
	if state.ReceivedPayloadBytes != 17 || state.ActiveConnections != 0 {
		t.Fatalf("shutdown discarded payload history or retained live connections: %+v", state)
	}
}
