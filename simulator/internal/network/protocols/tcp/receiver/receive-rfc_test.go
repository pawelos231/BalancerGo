package receiver

import (
	"testing"

	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
)

// The peer has sent through 9, but [1,5) is missing. Its independent FIN ACK
// uses SND.NXT=9, which is still inside our positive receive window.
func TestReceiverFINACKAcceptsSequenceInsideWindowWithDataGap(t *testing.T) {
	test := newACKTestReceiver(t, nil)
	test.data(5, 4)
	test.receiver.CloseConnection(test.key)
	test.receiver.HandlePacket(packetmodel.Packet{
		Key: &test.key, Flag: packetmodel.FlagACK, Seq: 9, Ack: 2,
	})
	conn := test.receiver.connectionForKey(&test.key)
	if conn.state != tcp.TCPFinWait2 || conn.finEvent != 0 || conn.receiver.nextExpectedSeq != 1 {
		t.Fatalf("in-window FIN ACK did not confirm the sending half: %+v", conn)
	}
}

func TestReceiverOrdinaryACKSequenceWindow(t *testing.T) {
	for _, testCase := range []struct {
		name   string
		window uint32
		seq    uint64
		accept bool
	}{
		{"old", 8, 0, false},
		{"left edge", 8, 1, true},
		{"last position", 8, 8, true},
		{"right edge", 8, 9, false},
		{"zero window exact", 0, 1, true},
		{"zero window future", 0, 2, false},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			test := newACKTestReceiver(t, nil)
			conn := test.receiver.connectionForKey(&test.key)
			conn.receiver.capacity = testCase.window
			test.receiver.CloseConnection(test.key)
			test.receiver.HandlePacket(packetmodel.Packet{
				Key: &test.key, Flag: packetmodel.FlagACK, Seq: testCase.seq, Ack: 2,
			})
			if conn.finAcked != testCase.accept {
				t.Fatalf("SEQ=%d window=%d FIN acknowledged=%v", testCase.seq, testCase.window, conn.finAcked)
			}
		})
	}
}
