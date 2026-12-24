package tcp_test

import (
	"testing"
	"time"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	tcpreceiver "load-balancer/internal/network/protocols/tcp/receiver"
	eventtest "load-balancer/internal/test-support/event-test"
)

// After a lost early FIN at SEQ=1, backend payload ACKs use SEQ=2. Those ACKs
// remain in-window and must confirm delivery before the slower FIN retry.
func TestPayloadACKOvertakesLostEarlyFIN(t *testing.T) {
	e := engine.New(time.Second)
	s := newTestSender(e)
	t.Cleanup(s.Shutdown)
	s.SetIdleTimeout(50 * time.Millisecond)
	rto := tcp.DefaultRTOConfig()
	rto.Mode, rto.InitialTimeout = tcp.RTOFixed, 500*time.Millisecond
	rto.MinimumTimeout = 200 * time.Millisecond
	s.SetRTOConfig(rto)
	var r *tcpreceiver.Receiver
	dropped := false
	ackSequence := uint64(0)
	r = tcpreceiver.NewReceiver(e, tcpreceiver.ReceiverCallbacks{
		Send: func(pkt packetmodel.Packet) {
			if !dropped && pkt.Flag&packetmodel.FlagFIN != 0 {
				dropped = true
				return
			}
			if pkt.Flag == packetmodel.FlagACK && pkt.Ack == 1025 {
				ackSequence = pkt.Seq
			}
			eventtest.After(e, time.Millisecond, func() { s.HandlePacket(pkt) })
		},
		OnConnectionCounts: func(active, halfOpen uint32) {
			if active == 1 {
				r.CloseConnection(s.Key())
			}
		},
	})
	t.Cleanup(r.Shutdown)
	r.SetRTOConfig(rto)
	s.SetSender(func(pkt packetmodel.Packet) {
		eventtest.After(e, time.Millisecond, func() { r.HandlePacket(pkt) })
	})
	s.SetSource(newTestPayloadSource(e, 1024, 0))
	s.EstablishConnection()
	if err := e.RunUntil(100 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if !dropped || ackSequence != 2 || r.ReceivedPayloadBytes() != 1024 ||
		s.GetState().AcknowledgedPayloadBytes != 1024 || !s.StreamCompleted() {
		t.Fatalf("lost early FIN blocked the in-window payload ACK: %+v", s.GetState())
	}
}
