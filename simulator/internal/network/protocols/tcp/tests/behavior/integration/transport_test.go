package tcp_test

import (
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"testing"
	"time"

	"load-balancer/engine"
	"load-balancer/internal/test-support/event-test"

	tcpreceiver "load-balancer/internal/network/protocols/tcp/receiver"
)

// TCP endpoints can transfer and close without a client workload or backend host package.
// A small source supplies 2500 bytes; the engine delivers each direction one millisecond later.
func TestTransportEndpointsRunWithoutHostImplementations(t *testing.T) {
	e := engine.New(time.Second)
	sender := newTestSender(e)
	closeConfig := tcp.DefaultCloseConfig()
	closeConfig.MSL = time.Millisecond
	sender.SetCloseConfig(closeConfig)
	sender.SetSACKEnabled(true)

	received := 0
	confirmed := 0
	receiver := tcpreceiver.NewReceiver(e, tcpreceiver.ReceiverCallbacks{
		Send: func(packet packetmodel.Packet) {
			eventtest.After(e, time.Millisecond, func() { sender.HandlePacket(packet) })
		},
		OnPayloadReceived: func(bytes int) { received += bytes },
	})
	receiver.SetCloseConfig(closeConfig)
	receiver.SetSACKEnabled(true)
	sender.SetSender(func(packet packetmodel.Packet) {
		eventtest.After(e, time.Millisecond, func() { receiver.HandlePacket(packet) })
	})
	sender.OnPayloadAcknowledged = func(bytes int) { confirmed += bytes }
	sender.SetSource(newTestPayloadSource(e, 2500, 10*time.Millisecond))
	sender.EstablishConnection()

	if err := e.RunUntil(e.EndTime()); err != nil {
		t.Fatal(err)
	}
	if received != 2500 || confirmed != 2500 || !sender.StreamCompleted() {
		t.Fatalf("transport payload received=%d, confirmed=%d, state=%+v",
			received, confirmed, sender.GetState())
	}
	if !sender.IsTerminated() || sender.GetConnectionState().Outcome != tcp.CloseGraceful ||
		receiver.GetConnectionState(sender.Key()).State != tcp.TCPClosed || e.Pending() != 0 {
		t.Fatal("standalone TCP endpoints did not finish closing and release their timers")
	}
}
