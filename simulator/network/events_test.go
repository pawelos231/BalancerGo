package network

import (
	"testing"
	"time"

	"load-balancer/engine"
	"load-balancer/model"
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
		Packet: &model.Packet{Seq: 7}, Receiver: receiver,
	})
	runLinkUntil(t, e, time.Nanosecond)
	if len(link.arrivalEvents) != 1 || len(link.random.copyEvents) != 1 {
		t.Fatal("expected one travelling packet and one delayed copy")
	}
	var arrivalID engine.EventID
	for id := range link.arrivalEvents {
		arrivalID = id
	}
	before := link.Stats()
	e.Clear()
	link.HandleEvent(arrivalID, linkArrivalEvent)
	if len(link.arrivalEvents) != 0 || len(link.random.copyEvents) != 0 ||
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
		Packet: &model.Packet{Seq: 7}, Receiver: receiver,
	})
	runLinkUntil(t, e, e.EndTime())
	if len(link.arrivalEvents) != 0 || len(link.random.copyEvents) != 0 ||
		link.Stats().TravellingPackets != 1 || len(receiver.receipts) != 0 {
		t.Fatal("beyond-horizon work retained event context or changed travelling count")
	}
}
