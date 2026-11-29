package network_test

import (
	"slices"
	"testing"
	"time"

	"load-balancer/engine"
	"load-balancer/internal/testsupport/eventtest"
	"load-balancer/network"
)

func runNetworkUntil(t *testing.T, e *engine.Engine, at time.Duration) {
	t.Helper()
	if err := e.RunUntil(at); err != nil {
		t.Fatal(err)
	}
}

// Two queued bytes sample travel separately: the second can arrive before the first.
func TestTravelProfileSamplesAtTransmissionStart(t *testing.T) {
	e := engine.New(20 * time.Millisecond)
	link := network.NewLink(e, network.Config{
		BandwidthBitsPerSecond:  8_000,
		QueueCapacity:           2,
		PacketTravelTimeProfile: "jitter",
	}, nil)
	draws := 0
	link.ConfigureRandomness(network.RandomBindings{
		SampleTravelTime: func() time.Duration {
			draws++
			if draws == 1 {
				return 10 * time.Millisecond
			}
			return 0
		},
	})
	var arrived []int
	link.Transmit(1, func() { arrived = append(arrived, 1) })
	link.Transmit(1, func() { arrived = append(arrived, 2) })
	if draws != 1 {
		t.Fatal("the waiting packet sampled travel before transmission started")
	}

	// Observing either the configuration or counters must never consume samples.
	for range 5 {
		_ = link.Config()
		_ = link.Stats()
	}
	if draws != 1 {
		t.Fatal("observation changed the random stream")
	}
	runNetworkUntil(t, e, 12*time.Millisecond)
	if draws != 2 || !slices.Equal(arrived, []int{2, 1}) {
		t.Fatalf("draws=%d arrivals=%v, want two samples and [2 1]", draws, arrived)
	}
}

// A rate change at 1 ms affects queued work, while the active byte keeps its duration.
func TestBandwidthPeriodsPreserveActiveSerialization(t *testing.T) {
	e := engine.New(4 * time.Millisecond)
	config := network.Config{
		BandwidthBitsPerSecond: 1_000_000,
		QueueCapacity:          2,
		BandwidthProcess: network.BandwidthProcessConfig{
			ValueProfile: "rate", Interval: time.Millisecond,
		},
	}
	link := network.NewLink(e, config, nil)
	draws := 0
	bindings := network.RandomBindings{
		SampleBandwidth: func() int64 {
			draws++
			if draws == 1 {
				return 8_000
			}
			return 16_000
		},
	}
	link.ConfigureRandomness(bindings)
	var arrivals []time.Duration
	link.Transmit(2, func() { arrivals = append(arrivals, e.Now()) })
	link.Transmit(1, func() { arrivals = append(arrivals, e.Now()) })
	runNetworkUntil(t, e, time.Millisecond)
	if link.Stats().AvailableBandwidthBitsPerSecond != 16_000 {
		t.Fatal("the next virtual period did not change available bandwidth")
	}

	// An unrelated queue edit must not restart the period or draw a new rate.
	config.QueueCapacity = 3
	link.PrepareConfig(config, nil).Apply()
	link.ConfigureRandomness(bindings)
	if draws != 2 {
		t.Fatal("an unchanged bandwidth process was restarted")
	}
	runNetworkUntil(t, e, 3*time.Millisecond)
	want := []time.Duration{2 * time.Millisecond, 2500 * time.Microsecond}
	if !slices.Equal(arrivals, want) {
		t.Fatalf("arrivals=%v, want %v", arrivals, want)
	}
}

// At 2 ms, the new 32-kbit/s period must begin before a queued byte starts.
// The two-byte packet already in flight still finishes at its original 2-ms deadline.
func TestBandwidthBoundaryPrecedesQueuedPacketStart(t *testing.T) {
	e := engine.New(4 * time.Millisecond)
	link := network.NewLink(e, network.Config{
		BandwidthBitsPerSecond: 32_000,
		QueueCapacity:          1,
		BandwidthProcess: network.BandwidthProcessConfig{
			ValueProfile: "rates", Interval: time.Millisecond,
		},
	}, nil)
	rates := []int64{8_000, 16_000, 32_000}
	nextRate := 0
	link.ConfigureRandomness(network.RandomBindings{
		SampleBandwidth: func() int64 {
			rate := rates[min(nextRate, len(rates)-1)]
			nextRate++
			return rate
		},
	})
	var arrivals []time.Duration
	link.Transmit(2, func() { arrivals = append(arrivals, e.Now()) })
	link.Transmit(1, func() { arrivals = append(arrivals, e.Now()) })

	runNetworkUntil(t, e, 3*time.Millisecond)
	want := []time.Duration{2 * time.Millisecond, 2250 * time.Microsecond}
	if !slices.Equal(arrivals, want) {
		t.Fatalf("arrivals=%v, want %v; queued work used the previous period's rate", arrivals, want)
	}
}

// The middle byte starts in a bad period and is lost; good-period bytes arrive.
func TestLossPeriodsProduceCorrelatedLosses(t *testing.T) {
	e := engine.New(4 * time.Millisecond)
	link := network.NewLink(e, network.Config{
		BandwidthBitsPerSecond: 16_000,
		LossProcess: network.LossProcessConfig{
			GoodLossRate: 0, BadLossRate: 1,
			GoodDuration: time.Millisecond, BadDuration: time.Millisecond,
		},
	}, nil)
	link.ConfigureRandomness(network.RandomBindings{})
	var arrived []int
	for index, at := range []time.Duration{0, 1100 * time.Microsecond, 2100 * time.Microsecond} {
		packet := index
		eventtest.At(e, at, func() {
			link.Transmit(1, func() { arrived = append(arrived, packet) })
		})
	}
	runNetworkUntil(t, e, 3*time.Millisecond)
	if !slices.Equal(arrived, []int{0, 2}) || link.Stats().LostPackets != 1 {
		t.Fatalf("arrivals=%v stats=%+v", arrived, link.Stats())
	}
}

// A queued byte starting at 3 ms belongs to the good period [3 ms, 5 ms).
// Its predecessor's earlier-scheduled completion must not make it capture the bad rate.
func TestLossBoundaryPrecedesQueuedPacketStart(t *testing.T) {
	e := engine.New(6 * time.Millisecond)
	link := network.NewLink(e, network.Config{
		BandwidthBitsPerSecond: 8_000,
		QueueCapacity:          1,
		LossProcess: network.LossProcessConfig{
			GoodLossRate: 0, BadLossRate: 1,
			GoodDuration: 2 * time.Millisecond, BadDuration: time.Millisecond,
		},
	}, nil)
	link.ConfigureRandomness(network.RandomBindings{})
	var arrivals []time.Duration
	link.Transmit(3, func() { arrivals = append(arrivals, e.Now()) })
	link.Transmit(1, func() { arrivals = append(arrivals, e.Now()) })

	runNetworkUntil(t, e, 4*time.Millisecond)
	want := []time.Duration{3 * time.Millisecond, 4 * time.Millisecond}
	if !slices.Equal(arrivals, want) || link.Stats().LostPackets != 0 {
		t.Fatalf("arrivals=%v losses=%d; queued work captured the preceding bad period",
			arrivals, link.Stats().LostPackets)
	}
}

// Duplication creates one queueing copy, with two transmissions and no recursive copies.
func TestDuplicateConsumesTheAutonomousLink(t *testing.T) {
	e := engine.New(4 * time.Millisecond)
	link := network.NewLink(e, network.Config{
		BandwidthBitsPerSecond: 8_000, QueueCapacity: 1,
		Duplication: network.DuplicationConfig{Probability: 1},
	}, nil)
	link.ConfigureRandomness(network.RandomBindings{})
	var arrivals []time.Duration
	link.Transmit(1, func() { arrivals = append(arrivals, e.Now()) })
	runNetworkUntil(t, e, e.EndTime())
	stats := link.Stats()
	if !slices.Equal(arrivals, []time.Duration{time.Millisecond, 2 * time.Millisecond}) ||
		stats.DuplicatedPackets != 1 || stats.TransmittedBytes != 2 || stats.OfferedPackets != 2 {
		t.Fatalf("arrivals=%v stats=%+v", arrivals, stats)
	}
}

// A generated copy can overflow the same zero-slot queue as any other packet.
func TestDuplicateCanOverflowItsQueue(t *testing.T) {
	e := engine.New(4 * time.Millisecond)
	link := network.NewLink(e, network.Config{
		BandwidthBitsPerSecond: 8_000,
		Duplication:            network.DuplicationConfig{Probability: 1},
	}, nil)
	link.ConfigureRandomness(network.RandomBindings{})
	link.Transmit(1, func() {})
	runNetworkUntil(t, e, e.EndTime())
	stats := link.Stats()
	if stats.DuplicatedPackets != 1 || stats.QueueDroppedPackets != 1 || stats.DeliveredPackets != 1 {
		t.Fatalf("copy bypassed ordinary admission: %+v", stats)
	}
}

// The copy waits for a second shared grant, even though the physical link is faster.
func TestDuplicateConsumesTheSharedEgressBudget(t *testing.T) {
	e := engine.New(4 * time.Millisecond)
	link := network.NewLink(e, network.Config{
		BandwidthBitsPerSecond: 16_000, QueueCapacity: 2,
		Duplication: network.DuplicationConfig{Probability: 1},
	}, nil)
	link.ConfigureRandomness(network.RandomBindings{})
	egress := network.NewEgress(e, 8_000)
	output := egress.AddOutput(link)
	var arrivals []time.Duration
	output.Transmit(1, func() { arrivals = append(arrivals, e.Now()) })
	runNetworkUntil(t, e, e.EndTime())
	if !slices.Equal(arrivals, []time.Duration{500 * time.Microsecond, 1500 * time.Microsecond}) ||
		egress.Stats().ForwardedPackets != 2 {
		t.Fatalf("copy escaped the shared budget: arrivals=%v stats=%+v", arrivals, egress.Stats())
	}
}

// The shared incoming receiver also serializes both the original and its copy.
func TestDuplicateConsumesTheSharedIngressLink(t *testing.T) {
	e := engine.New(4 * time.Millisecond)
	link := network.NewLink(e, network.Config{
		BandwidthBitsPerSecond: 8_000, QueueCapacity: 2,
		Duplication: network.DuplicationConfig{Probability: 1},
	}, nil)
	link.ConfigureRandomness(network.RandomBindings{})
	ingress := network.NewIngress(link)
	input := ingress.AddInput()
	input.Transmit(1, func() {})
	runNetworkUntil(t, e, e.EndTime())
	if ingress.Stats().DeliveredPackets != 2 || input.Stats().DuplicatedPackets != 1 ||
		ingress.Stats().TransmittedBytes != 2 {
		t.Fatalf("input=%+v shared=%+v", input.Stats(), ingress.Stats())
	}
}

// Removing a path cancels its periods and any copy not yet admitted.
func TestRetireCancelsRandomWork(t *testing.T) {
	e := engine.New(time.Second)
	link := network.NewLink(e, network.Config{
		BandwidthBitsPerSecond: 8_000,
		BandwidthProcess:       network.BandwidthProcessConfig{ValueProfile: "rate", Interval: time.Millisecond},
		Duplication:            network.DuplicationConfig{Probability: 1, Delay: time.Millisecond},
	}, nil)
	link.ConfigureRandomness(network.RandomBindings{SampleBandwidth: func() int64 { return 8_000 }})
	link.Transmit(1, func() { t.Error("a retired path delivered a packet") })
	link.Retire()
	if e.Pending() != 0 {
		t.Fatalf("retired path retained %d events", e.Pending())
	}
	runNetworkUntil(t, e, e.EndTime())
	if link.Stats().DuplicatedPackets != 0 {
		t.Fatal("retirement generated a new copy")
	}
}
