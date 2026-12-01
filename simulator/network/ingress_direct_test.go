package network

import (
	"reflect"
	"testing"
	"time"

	"load-balancer/engine"
)

// The travel sampler still sees packet 1 in the FIFO while its transmission starts.
// With one waiting slot, another packet on that input must be rejected during sampling.
func TestIngressTravelSamplerKeepsQueuedAdmission(t *testing.T) {
	e := engine.New(3 * time.Millisecond)
	ingress := NewIngress(NewLink(e, Config{
		BandwidthBitsPerSecond:  8_000,
		QueueCapacity:           1,
		PacketTravelTimeProfile: "travel",
	}, nil))
	clients, backends := ingress.AddInput(), ingress.AddInput()
	var arrivals []int
	samples := 0

	ingress.ConfigureRandomness(RandomBindings{
		SampleTravelTime: func() time.Duration {
			samples++
			if samples != 1 {
				return 0
			}

			// The first packet is still counted as queued and already owns the transmitter.
			if clients.Stats().QueuedPackets != 1 || ingress.Stats().QueuedPackets != 1 ||
				!clients.Stats().Transmitting {
				t.Fatal("the sampler must see the original queued packet")
			}
			if clients.Transmit(1, func() { t.Error("rejected packet arrived") }) {
				t.Fatal("the queued packet must still occupy this input's only slot")
			}

			// The other input has its own waiting slot and must run after packet 1.
			if !backends.Transmit(1, func() { arrivals = append(arrivals, 2) }) {
				t.Fatal("the other input should accept a waiting packet")
			}
			return 0
		},
	})
	clients.Transmit(1, func() { arrivals = append(arrivals, 1) })
	runLinkUntil(t, e, e.EndTime())

	if samples != 2 || !reflect.DeepEqual(arrivals, []int{1, 2}) {
		t.Fatalf("sampling or delivery order changed: samples=%d arrivals=%v", samples, arrivals)
	}
	if stats := ingress.Stats(); stats.AcceptedPackets != 2 || stats.QueueDroppedPackets != 1 ||
		stats.QueuedPackets != 0 || stats.DeliveredPackets != 2 {
		t.Fatalf("unexpected ingress totals: %+v", stats)
	}
	if backends.Stats().QueueWaitNanoseconds != uint64(time.Millisecond) {
		t.Fatal("packet 2 should wait for packet 1's one-millisecond transmission")
	}
}

// Duplication samples run after the original packet has left the waiting FIFO.
// The delayed copy must still consume the same link and retain its input counters.
func TestIngressDirectStartKeepsDuplicationOrder(t *testing.T) {
	e := engine.New(4 * time.Millisecond)
	ingress := NewIngress(NewLink(e, Config{
		BandwidthBitsPerSecond: 8_000,
		QueueCapacity:          0,
		Duplication: DuplicationConfig{
			Probability:  1,
			DelayProfile: "copy-delay",
		},
	}, nil))
	clients, backends := ingress.AddInput(), ingress.AddInput()
	samples, arrivals := 0, 0

	ingress.ConfigureRandomness(RandomBindings{
		SampleDuplicationDelay: func() time.Duration {
			samples++
			if clients.Stats().QueuedPackets != 0 || ingress.Stats().QueuedPackets != 0 ||
				!clients.Stats().Transmitting {
				t.Fatal("duplication must sample after the original has started and left its FIFO")
			}

			// The shared transmitter is busy; zero waiting slots reject another input too.
			if backends.Transmit(1, func() { t.Error("rejected packet arrived") }) {
				t.Fatal("direct start must reserve the shared transmitter")
			}
			return 2 * time.Millisecond
		},
	})
	if !clients.Transmit(1, func() { arrivals++ }) {
		t.Fatal("an idle link should admit a packet even with zero waiting slots")
	}
	if arrivals != 0 {
		t.Fatal("direct start must still deliver through engine events")
	}
	runLinkUntil(t, e, e.EndTime())

	if samples != 1 || arrivals != 2 {
		t.Fatalf("expected the original and one copy: samples=%d arrivals=%d", samples, arrivals)
	}
	if stats := clients.Stats(); stats.DeliveredPackets != 2 || stats.DuplicatedPackets != 1 ||
		stats.TransmittedBytes != 2 || stats.TravellingPackets != 0 || stats.Transmitting {
		t.Fatalf("the original and copy must retain their input attribution: %+v", stats)
	}
	if e.EventsExecuted() != 5 || e.Pending() != 0 {
		t.Fatal("expected two transmissions, two arrivals and one duplication event")
	}
}

// A missing sampler binding still fails after the same packet admission.
// Recovering that error must show the queued packet rather than an empty input.
func TestIngressUnpreparedRandomnessKeepsQueuedPacket(t *testing.T) {
	configs := map[string]Config{
		"bandwidth": {BandwidthProcess: BandwidthProcessConfig{
			ValueProfile: "bandwidth", Interval: time.Millisecond,
		}},
		"loss": {LossProcess: LossProcessConfig{
			GoodDuration: time.Millisecond, BadDuration: time.Millisecond,
		}},
		"duplication": {Duplication: DuplicationConfig{Probability: 1}},
	}

	for name, config := range configs {
		t.Run(name, func(t *testing.T) {
			config.BandwidthBitsPerSecond = 8_000
			ingress := NewIngress(NewLink(engine.New(time.Second), config, nil))
			input := ingress.AddInput()

			expectLinkPanic(t, func() { input.Transmit(1, func() {}) })

			if input.Stats().QueuedPackets != 1 || ingress.Stats().QueuedPackets != 1 ||
				ingress.Stats().AcceptedPackets != 1 {
				t.Fatal("a missing-binding error changed the state of the admitted packet")
			}
		})
	}
}
