package network

import (
	"math"
	"testing"
	"time"

	"load-balancer/engine"
)

func TestNetworkQueueWaitIncludesPartialFIFOAndExcludesTransmissionTravel(t *testing.T) {
	for _, kind := range []string{"link", "output", "ingress"} {
		t.Run(kind, func(t *testing.T) {
			e := engine.New(20 * time.Millisecond)
			link := NewLink(e, Config{BandwidthBitsPerSecond: 8000, PacketTravelTime: 10 * time.Millisecond, QueueCapacity: 2}, nil)
			transmit, stats := link.Transmit, link.Stats
			switch kind {
			case "output":
				output := NewEgress(e, 8000).AddOutput(link)
				transmit, stats = output.Transmit, output.Stats
			case "ingress":
				ingress := NewIngress(link)
				input := ingress.AddInput()
				transmit, stats = input.Transmit, ingress.Stats
			}
			for range 3 {
				if !transmit(1, func() {}) {
					t.Fatal("packet not admitted")
				}
			}
			runLinkUntil(t, e, 500*time.Microsecond)
			partial := stats()
			if partial.QueueWaitNanoseconds != uint64(time.Millisecond) {
				t.Fatalf("partial FIFO wait = %+v", partial)
			}
			pending, executed := e.Pending(), e.EventsExecuted()
			if stats() != partial || e.Pending() != pending || e.EventsExecuted() != executed {
				t.Fatal("read changed events or queue accounting")
			}
			runLinkUntil(t, e, e.EndTime())
			if got := stats(); got.QueueWaitNanoseconds != uint64(3*time.Millisecond) || got.QueueWaitOverflow {
				t.Fatalf("serialization or travel was counted as FIFO wait: %+v", got)
			}
		})
	}
}

func TestNetworkQueueWaitRetainsAbandonedIntervalAndMarksOverflow(t *testing.T) {
	e := engine.New(20 * time.Millisecond)
	link := NewLink(e, Config{BandwidthBitsPerSecond: 8000, QueueCapacity: 2}, nil)
	for range 3 {
		link.Transmit(1, func() {})
	}
	runLinkUntil(t, e, 500*time.Microsecond)
	link.Retire()
	runLinkUntil(t, e, e.EndTime())
	if got := link.Stats(); got.QueueWaitNanoseconds != uint64(time.Millisecond) {
		t.Fatalf("retired FIFO wait changed: %+v", got)
	}
	var counter queueWaitCounter
	counter.account(time.Duration(math.MaxInt64), 3)
	if !counter.overflow {
		t.Fatal("unrepresentable aggregate FIFO wait wrapped silently")
	}
}
