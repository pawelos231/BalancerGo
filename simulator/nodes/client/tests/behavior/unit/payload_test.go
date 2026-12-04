package client_test

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"load-balancer/nodes/client"
)

// Three segments are sent before ACK; one cumulative ACK confirms the first two.
func TestAcknowledgedPayloadCountsUniqueProgress(t *testing.T) {
	h := newTransferHarness(t)
	var increments []int
	var observedTotals []uint64
	h.client.OnPayloadAcknowledged = func(bytes int) {
		increments = append(increments, bytes)
		observedTotals = append(observedTotals, h.client.GetState().AcknowledgedPayloadBytes)
	}
	var totalAtCompletion uint64
	h.client.OnStreamComplete = func() {
		totalAtCompletion = h.client.GetState().AcknowledgedPayloadBytes
	}

	assertTotal := func(want uint64) {
		t.Helper()
		if got := h.client.GetState().AcknowledgedPayloadBytes; got != want {
			t.Fatalf("acknowledged payload = %d, want %d", got, want)
		}
	}

	const finalBytes = 37
	const streamBytes = 2*tcp.SEGMENT_SIZE + finalBytes
	h.client.SendCompleteStream(streamBytes, time.Millisecond)
	h.client.EstablishConnection()
	h.runUntil(0)
	h.receive(packetmodel.FlagACK, 1)
	assertTotal(0)

	// With enough window credit, 1024 + 1024 + 37 bytes leave before any data ACK.
	h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)
	h.runUntil(3 * time.Millisecond)
	data := sentClientData(h.sent)
	if len(data) != 3 || data[0].Size != 1024 || data[1].Size != 1024 || data[2].Size != finalBytes {
		t.Fatalf("initial payload transmissions = %+v", data)
	}
	assertTotal(0)

	// ACK beyond the entire sent stream, old ACK and another flow confirm nothing.
	h.receive(packetmodel.FlagACK, 0)
	h.receive(packetmodel.FlagACK, streamBytes+2)
	otherFlow := h.client.Key()
	otherFlow.SrcPort++
	h.client.HandlePacket(packetmodel.Packet{
		Key:                &otherFlow,
		Flag:               packetmodel.FlagACK,
		Seq:                1,
		Ack:                1025,
		ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes,
	})

	// Only the oldest range is retried; merely sending it still confirms no bytes.
	h.runUntil(time.Millisecond + tcp.SEGMENT_TIMEOUT)
	data = sentClientData(h.sent)
	if len(data) != 4 || !reflect.DeepEqual(data[3], data[0]) {
		t.Fatalf("expected retransmission of the oldest segment, got %+v", data)
	}
	assertTotal(0)

	// ACK=2049 confirms both full segments in one callback; repeats add nothing.
	h.receive(packetmodel.FlagACK, 2049)
	h.receive(packetmodel.FlagACK, 2049)
	h.receive(packetmodel.FlagACK, 1025)
	assertTotal(2 * tcp.SEGMENT_SIZE)
	if h.client.StreamCompleted() {
		t.Fatal("stream completed before its partial final segment was acknowledged")
	}

	h.receive(packetmodel.FlagACK, 1+streamBytes)
	assertTotal(streamBytes)
	h.receive(packetmodel.FlagACK, 1+streamBytes)
	if !h.client.StreamCompleted() || totalAtCompletion != streamBytes {
		t.Fatalf("completion saw %d acknowledged bytes; completed = %v",
			totalAtCompletion, h.client.StreamCompleted())
	}
	if !slices.Equal(increments, []int{2 * tcp.SEGMENT_SIZE, finalBytes}) {
		t.Fatalf("payload callbacks = %v", increments)
	}
	if !slices.Equal(observedTotals, []uint64{2 * tcp.SEGMENT_SIZE, streamBytes}) {
		t.Fatalf("payload totals visible in callbacks = %v", observedTotals)
	}

	// FIN and later shutdown cannot change already confirmed payload.
	h.runUntil(h.engine.Now())
	h.receive(packetmodel.FlagFIN|packetmodel.FlagACK, 2+streamBytes)
	h.client.Shutdown()
	assertTotal(streamBytes)
	fresh := client.NewClient(
		h.engine,
		packetmodel.MustParseIPv4("10.0.0.1"),
		1000,
		packetmodel.MustParseIPv4("10.0.0.2"),
		80,
		packetmodel.TCP,
	)
	if got := fresh.GetState().AcknowledgedPayloadBytes; got != 0 {
		t.Fatalf("fresh client acknowledged payload = %d, want 0", got)
	}
}

// Shutdown preserves partial progress; a peer FIN can confirm the remaining payload.
func TestAcknowledgedPayloadRetainsPartialTransferAfterClose(t *testing.T) {
	for _, finAck := range []bool{false, true} {
		name := "shutdown"
		if finAck {
			name = "FIN ACK with outstanding data"
		}
		t.Run(name, func(t *testing.T) {
			e := engine.New(time.Second)
			c := client.NewClient(
				e,
				packetmodel.MustParseIPv4("10.0.0.1"),
				1000,
				packetmodel.MustParseIPv4("10.0.0.2"),
				80,
				packetmodel.TCP,
			)
			var data []packetmodel.Packet
			c.SetSender(func(pkt packetmodel.Packet) {
				if pkt.Flag&packetmodel.FlagPSH != 0 {
					data = append(data, pkt)
				}
			})
			c.SendCompleteStream(tcp.SEGMENT_SIZE+23, 0)
			c.EstablishConnection()
			if err := e.RunUntil(0); err != nil {
				t.Fatal(err)
			}
			cKey := c.Key()
			c.HandlePacket(packetmodel.Packet{
				Key:                &cKey,
				Flag:               packetmodel.FlagSYN | packetmodel.FlagACK,
				Ack:                1,
				ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes,
			})
			if err := e.RunUntil(0); err != nil {
				t.Fatal(err)
			}
			c.HandlePacket(packetmodel.Packet{
				Key:                &cKey,
				Flag:               packetmodel.FlagACK,
				Seq:                1,
				Ack:                1025,
				ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes,
			})
			if err := e.RunUntil(0); err != nil {
				t.Fatal(err)
			}
			if len(data) != 2 || data[1].Size != 23 {
				t.Fatalf("expected unacknowledged final data, got %+v", data)
			}
			if finAck {
				cKey2 := c.Key()
				c.HandlePacket(packetmodel.Packet{
					Key:                &cKey2,
					Flag:               packetmodel.FlagFIN | packetmodel.FlagACK,
					Seq:                1,
					Ack:                1048,
					ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes,
				})
			} else {
				c.Shutdown()
			}
			wantTotal := uint64(tcp.SEGMENT_SIZE)
			if finAck {
				wantTotal += 23
				if c.IsTerminated() || !c.StreamCompleted() {
					t.Fatalf("peer FIN failed to finish the acknowledged stream: %+v", c.GetState())
				}
				if err := e.RunUntil(0); err != nil {
					t.Fatal(err)
				}
				cKey3 := c.Key()
				c.HandlePacket(packetmodel.Packet{
					Key: &cKey3, Flag: packetmodel.FlagACK, Seq: 2, Ack: 1049,
					ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes,
				})
			}
			c.HandlePacket(packetmodel.Packet{
				Key:                &cKey,
				Flag:               packetmodel.FlagACK,
				Seq:                1,
				Ack:                1048,
				ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes,
			})
			if got := c.GetState().AcknowledgedPayloadBytes; got != wantTotal {
				t.Fatalf("closed transfer acknowledged payload = %d, want %d", got, wantTotal)
			}
			if !c.IsTerminated() || c.StreamCompleted() != finAck {
				t.Fatalf("terminated = %v, completed = %v", c.IsTerminated(), c.StreamCompleted())
			}
		})
	}
}
