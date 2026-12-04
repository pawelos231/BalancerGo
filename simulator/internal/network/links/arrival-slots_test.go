package links

import (
	packetmodel "load-balancer/internal/network/packet"
	"testing"
	"time"

	"load-balancer/engine"
)

// Cancel the first arrival, then reuse its slot for another packet.
// The old event and context must neither deliver nor discard the replacement.
func TestArrivalSlotReuseRejectsOldEvent(t *testing.T) {
	e := engine.New(20 * time.Nanosecond)
	link := newArrivalSlotTestLink(e)
	receiver := &deliveryTestReceiver{engine: e, queue: link}
	send := func(sequence uint64) {
		link.TransmitDelivery(1, NotCapable, PacketDelivery{
			Packet: &packetmodel.Packet{Seq: sequence}, Receiver: receiver,
		})
	}

	send(1)
	runLinkUntil(t, e, time.Nanosecond)
	oldID := link.arrivalSlots[0].eventID
	if !e.Cancel(oldID) || link.arrivalSlots[0] != (arrivalSlot{}) {
		t.Fatal("cancelled arrival retained its packet or event")
	}

	send(2)
	runLinkUntil(t, e, 2*time.Nanosecond)
	newID := link.arrivalSlots[0].eventID
	if newID == 0 || newID == oldID || len(link.arrivalSlots) != 1 {
		t.Fatal("new arrival did not reuse the slot with a fresh event")
	}
	before := link.Stats()
	link.HandleContextEvent(oldID, linkArrivalEvent, 1)
	link.DiscardContextEvent(oldID, linkArrivalEvent, 1)
	if link.Stats() != before || link.arrivalSlots[0].eventID != newID {
		t.Fatal("stale arrival changed the replacement or link counters")
	}

	runLinkUntil(t, e, e.EndTime())
	if len(receiver.receipts) != 1 || receiver.receipts[0].Packet.Seq != 2 {
		t.Fatal("replacement arrival was lost or the cancelled packet was delivered")
	}
}

// A packet delivery can immediately queue more traffic, including growing storage.
// Its former slot must already be empty before that receiver is called.
func TestArrivalReleasesSlotBeforeReentrantTraffic(t *testing.T) {
	e := engine.New(30 * time.Nanosecond)
	link := newArrivalSlotTestLink(e)
	delivered := 0
	link.Transmit(1, func() {
		delivered++
		if link.arrivalSlots[0] != (arrivalSlot{}) {
			t.Fatal("delivery retained its slot while calling the receiver")
		}
		for i := 0; i < 4; i++ {
			link.Transmit(1, func() { delivered++ })
		}
	})
	runLinkUntil(t, e, e.EndTime())
	if delivered != 5 || pendingLinkArrivals(link) != 0 || e.Pending() != 0 {
		t.Fatalf("reentrant traffic left deliveries=%d pending=%d", delivered, e.Pending())
	}
	for _, slot := range link.arrivalSlots {
		if slot != (arrivalSlot{}) {
			t.Fatal("completed arrival retained packet references")
		}
	}
}

// Many packets may be travelling together while the transmitter handles the next.
// Retirement must cancel every stored arrival, including slots beyond the first grow.
func TestRetireReleasesAllArrivalSlots(t *testing.T) {
	e := engine.New(30 * time.Nanosecond)
	link := newArrivalSlotTestLink(e)
	link.config.PacketTravelTime = 20 * time.Nanosecond
	for i := 0; i < 8; i++ {
		link.Transmit(1, func() { t.Error("retired link delivered a packet") })
	}
	runLinkUntil(t, e, 8*time.Nanosecond)
	if pendingLinkArrivals(link) != 8 {
		t.Fatal("test did not keep all eight packets in flight")
	}

	link.Retire()
	link.Retire()
	if len(link.arrivalSlots) != 0 || len(link.freeArrivalSlots) != 0 || e.Pending() != 0 {
		t.Fatal("retirement retained an arrival slot or pending event")
	}
	runLinkUntil(t, e, e.EndTime())
}

// Clear forgets old ownership; the next packet may use the same context number.
// Even after DiscardPending drops the buffer, the old ID cannot touch that packet.
func TestArrivalContextRejectsOldIDAfterClearAndBufferReset(t *testing.T) {
	e := engine.New(20 * time.Nanosecond)
	link := newArrivalSlotTestLink(e)
	link.Transmit(1, func() { t.Error("cleared packet was delivered") })
	runLinkUntil(t, e, time.Nanosecond)
	oldID := link.arrivalSlots[0].eventID
	e.Clear()
	link.DiscardPending()

	delivered := false
	link.Transmit(1, func() { delivered = true })
	runLinkUntil(t, e, 2*time.Nanosecond)
	newID := link.arrivalSlots[0].eventID
	link.HandleContextEvent(oldID, linkArrivalEvent, 1)
	link.DiscardContextEvent(oldID, linkArrivalEvent, 1)
	link.HandleContextEvent(newID, linkArrivalEvent, 0)
	link.HandleContextEvent(newID, linkArrivalEvent, ^engine.EventContext(0))
	if delivered || link.arrivalSlots[0].eventID != newID {
		t.Fatal("old or invalid context changed the replacement packet")
	}
	runLinkUntil(t, e, e.EndTime())
	if !delivered {
		t.Fatal("new packet did not survive buffer reset")
	}
}

func newArrivalSlotTestLink(e *engine.Engine) *Link {
	return NewLink(e, Config{
		BandwidthBitsPerSecond: 8_000_000_000,
		PacketTravelTime:       5 * time.Nanosecond,
		QueueCapacity:          16,
	}, nil)
}
