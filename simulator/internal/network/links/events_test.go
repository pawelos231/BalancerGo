package links

import (
	packetmodel "load-balancer/internal/network/packet"
	"testing"
	"time"

	"load-balancer/engine"
)

func TestClearReleasesLinkEventsWithoutPhysicalProgress(t *testing.T) {
	e := engine.New(10 * time.Nanosecond)
	link := NewLink(e, Config{
		BandwidthBitsPerSecond: 8_000_000_000,
		PacketTravelTime:       5 * time.Nanosecond,
		Duplication:            DuplicationConfig{Probability: 1, Delay: 2 * time.Nanosecond},
	}, nil)
	link.ConfigureRandomness(RandomBindings{})
	receiver := &deliveryTestReceiver{engine: e, queue: link}
	link.TransmitDelivery(1, NotCapable, PacketDelivery{
		Packet: &packetmodel.Packet{Seq: 7}, Receiver: receiver,
	})
	runLinkUntil(t, e, time.Nanosecond)
	if pendingLinkArrivals(link) != 1 || len(link.random.copyEvents) != 1 {
		t.Fatal("expected one travelling packet and one delayed copy")
	}
	arrivalID := link.arrivalSlots[0].eventID
	before := link.Stats()
	e.Clear()
	link.HandleContextEvent(arrivalID, linkArrivalEvent, 1)
	if pendingLinkArrivals(link) != 0 || len(link.random.copyEvents) != 0 ||
		link.Stats() != before || len(receiver.receipts) != 0 || e.Pending() != 0 {
		t.Fatal("discard retained delivery state or advanced the link")
	}
}

func TestBeyondHorizonArrivalAndCopyKeepNoEventContext(t *testing.T) {
	e := engine.New(time.Nanosecond)
	link := NewLink(e, Config{
		BandwidthBitsPerSecond: 8_000_000_000,
		PacketTravelTime:       5 * time.Nanosecond,
		Duplication:            DuplicationConfig{Probability: 1, Delay: 5 * time.Nanosecond},
	}, nil)
	link.ConfigureRandomness(RandomBindings{})
	receiver := &deliveryTestReceiver{engine: e, queue: link}
	link.TransmitDelivery(1, NotCapable, PacketDelivery{
		Packet: &packetmodel.Packet{Seq: 7}, Receiver: receiver,
	})
	runLinkUntil(t, e, e.EndTime())
	if pendingLinkArrivals(link) != 0 || len(link.random.copyEvents) != 0 ||
		link.Stats().TravellingPackets != 1 || len(receiver.receipts) != 0 {
		t.Fatal("beyond-horizon work retained event context or changed travelling count")
	}
}

func pendingLinkArrivals(link *Link) int {
	pending := 0
	for _, slot := range link.arrivalSlots {
		if slot.eventID != 0 {
			pending++
		}
	}
	return pending
}
