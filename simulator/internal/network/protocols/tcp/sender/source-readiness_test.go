package sender

import (
	"reflect"
	"testing"
	"time"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	congestioncontrol "load-balancer/internal/network/protocols/tcp/congestion-control"
)

// Unsent bytes without a usable deadline cannot grow CUBIC or create a send.
// An explicit source wakeup later makes those same bytes available normally.
func TestCubicUnavailableSourceWaitsForWakeup(t *testing.T) {
	e := engine.New(time.Second)
	c := newTestSender(e)
	t.Cleanup(c.Shutdown)
	c.SetIdleTimeout(0)
	config := tcp.DefaultCongestionConfig()
	config.Mode = tcp.CongestionCubic
	config.InitialWindowSegments = 8
	config.InitialSlowStartThresholdBytes = 2 * tcp.SEGMENT_SIZE
	c.SetCongestionConfig(config)
	source := newTestPayloadSource(e, 16*tcp.SEGMENT_SIZE, 0)
	c.SetSource(source)
	dataPackets := 0
	c.SetSender(func(packet packetmodel.Packet) {
		if packet.Size > 0 {
			dataPackets++
		}
	})
	c.EstablishConnection()
	if err := e.RunUntil(0); err != nil {
		t.Fatal(err)
	}
	c.HandlePacket(packetmodel.Packet{
		Key: c.key, Flag: packetmodel.FlagSYN | packetmodel.FlagACK, Ack: 1,
		ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes,
	})
	if err := e.RunUntil(0); err != nil {
		t.Fatal(err)
	}
	if dataPackets != 8 || source.remaining != 8*tcp.SEGMENT_SIZE {
		t.Fatalf("initial window did not fill: packets=%d remaining=%d", dataPackets, source.remaining)
	}

	source.withinRun = false
	if err := e.RunUntil(100 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	before := c.GetCongestionState().CongestionWindowBytes
	ack := packetmodel.Packet{
		Key: c.key, Flag: packetmodel.FlagACK, Seq: 1, Ack: 1025,
		ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes,
	}
	c.HandlePacket(ack)
	if after := c.GetCongestionState().CongestionWindowBytes; after != before {
		t.Fatalf("unavailable source grew cwnd from %d to %d", before, after)
	}
	if err := e.RunUntil(200 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if dataPackets != 8 || c.sendEvent != 0 {
		t.Fatalf("unavailable source scheduled payload: packets=%d event=%d", dataPackets, c.sendEvent)
	}

	source.withinRun, source.readyAt = true, e.Now()
	c.SourceReady()
	if err := e.RunUntil(e.Now()); err != nil {
		t.Fatal(err)
	}
	if dataPackets != 9 || source.remaining != 7*tcp.SEGMENT_SIZE {
		t.Fatalf("wakeup did not use restored credit: packets=%d remaining=%d", dataPackets, source.remaining)
	}
	ack.Ack = 2049
	c.HandlePacket(ack)
	if after := c.GetCongestionState().CongestionWindowBytes; after <= before {
		t.Fatalf("available source did not resume CUBIC growth: before=%d after=%d", before, after)
	}
}

// Observation preserves custom query order and reports unavailable positive demand
// to both CUBIC and BBR, whose rate samples must retain application limitation.
func TestSenderObservationRetainsSourceUnavailability(t *testing.T) {
	for _, mode := range []tcp.CongestionMode{tcp.CongestionCubic, tcp.CongestionBBR} {
		t.Run(string(mode), func(t *testing.T) {
			c, source := newQuerySender(t, false)
			config := tcp.DefaultCongestionConfig()
			config.Mode = mode
			c.SetCongestionConfig(config)
			c.nextSendSeq = 1025
			source.withinRun, source.readyAt = false, 20*time.Millisecond
			var observed []congestioncontrol.SenderState
			c.congestion.policy = senderObservationPolicy{Policy: c.congestion.policy, observed: &observed}
			c.observeSender()
			want := congestioncontrol.SenderState{
				ReadyAt: source.readyAt, FlightBytes: 1024,
				ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes,
			}
			if !reflect.DeepEqual(observed, []congestioncontrol.SenderState{want}) {
				t.Fatalf("unavailable source observation=%v, want %v", observed, want)
			}
			if !reflect.DeepEqual(source.reads, []string{"deadline", "remaining"}) {
				t.Fatalf("custom query order changed: %v", source.reads)
			}
			if mode == tcp.CongestionBBR {
				c.recordDeliverySend(1025, 1024, false)
				if c.bbr.limitedUntil == 0 || !c.bbr.records[0].applicationLimited {
					t.Fatal("unavailable source lost BBR application-limited history")
				}
			}
		})
	}
}
