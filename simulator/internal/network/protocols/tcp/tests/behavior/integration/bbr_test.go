package tcp_test

import (
	"testing"
	"time"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	tcpreceiver "load-balancer/internal/network/protocols/tcp/receiver"
	"load-balancer/internal/test-support/event-test"
)

// Two separated losses exercise selective repair; every retry and new payload
// must still leave at a distinct virtual pacing deadline.
func TestBBRv1PacesNewDataAndLossRepairs(t *testing.T) {
	e := engine.New(time.Second)
	source := newTestSender(e)
	config := tcp.DefaultCongestionConfig()
	config.Mode, config.InitialWindowSegments = tcp.CongestionBBR, 20
	source.SetCongestionConfig(config)
	source.SetSACKEnabled(true)
	confirmed := 0
	receiver := tcpreceiver.NewReceiver(e, tcpreceiver.ReceiverCallbacks{
		Send: func(packet packetmodel.Packet) {
			eventtest.After(e, time.Millisecond, func() { source.HandlePacket(packet) })
		},
	})
	receiver.SetSACKEnabled(true)
	var times []time.Duration
	dropped := map[uint64]bool{}
	source.SetSender(func(packet packetmodel.Packet) {
		if packet.Size > 0 {
			times = append(times, e.Now())
			if (packet.Seq == 1025 || packet.Seq == 4097) && !dropped[packet.Seq] {
				dropped[packet.Seq] = true
				return
			}
		}
		eventtest.After(e, time.Millisecond, func() { receiver.HandlePacket(packet) })
	})
	source.OnPayloadAcknowledged = func(bytes int) { confirmed += bytes }
	source.SetSource(newTestPayloadSource(e, 200*1024, 0))
	source.EstablishConnection()
	if err := e.RunUntil(e.EndTime()); err != nil {
		t.Fatal(err)
	}
	state := source.GetState()
	if !source.StreamCompleted() || confirmed != 200*1024 || len(dropped) != 2 ||
		state.Transfer.DataRetransmissions < 2 || state.Congestion.BBR == nil {
		t.Fatalf("paced loss recovery failed: %+v", state)
	}
	for index := 1; index < len(times); index++ {
		if times[index] <= times[index-1] {
			t.Fatalf("unpaced data/retry at %v", times[index])
		}
	}
	source.Shutdown()
	receiver.Shutdown()
}
