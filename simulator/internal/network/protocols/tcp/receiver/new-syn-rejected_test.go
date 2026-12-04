package receiver

import (
	packetmodel "load-balancer/internal/network/packet"
	"testing"
	"time"

	"load-balancer/engine"
)

// A rejection notification may stop TCP; no connection, reply or timer follows it.
func TestNewSYNRejectionCallbackCanStopReceiver(t *testing.T) {
	e := engine.New(time.Second)
	var receiver *Receiver
	rejected, replies := 0, 0
	receiver = NewReceiver(e, ReceiverCallbacks{
		CanOpen: func() bool { return false },
		OnNewSYNRejected: func(packetmodel.Packet) {
			rejected++
			receiver.Shutdown()
		},
		Send: func(packetmodel.Packet) { replies++ },
	})
	packet := packetmodel.Packet{Key: &packetmodel.ClientKey{Protocol: packetmodel.TCP}, Flag: packetmodel.FlagSYN}
	receiver.HandlePacket(packet)
	receiver.HandlePacket(packet)
	if rejected != 1 || replies != 0 || !receiver.stopped || len(receiver.connections) != 0 || e.Pending() != 0 {
		t.Fatal("rejection callback shutdown retained protocol work or repeated notification")
	}
}

// Admission may synchronously install a replacement, so the old attempt cannot report a rejection for it.
func TestNewSYNRejectionDoesNotNotifyForReplacementConnection(t *testing.T) {
	e := engine.New(time.Second)
	packet := packetmodel.Packet{Key: &packetmodel.ClientKey{Protocol: packetmodel.TCP}, Flag: packetmodel.FlagSYN}
	var receiver *Receiver
	inside, rejected := false, 0
	receiver = NewReceiver(e, ReceiverCallbacks{
		CanOpen: func() bool {
			if inside {
				return true
			}
			inside = true
			replacement := packet
			replacement.Seq = 100
			receiver.HandlePacket(replacement)
			return false
		},
		OnNewSYNRejected: func(packetmodel.Packet) { rejected++ },
	})
	receiver.HandlePacket(packet)
	if rejected != 0 || receiver.halfOpenConnections != 1 || receiver.connections[*packet.Key].peerInitialSeq != 100 {
		t.Fatal("a replaced admission attempt notified rejection or lost its replacement")
	}
	receiver.Shutdown()
}
