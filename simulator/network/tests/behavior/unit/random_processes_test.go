package network_test

import (
	"slices"
	"testing"
	"time"

	"load-balancer/engine"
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

// At 2 ms, the new 32-kbit/s period must begin before a queued byte starts.
// The two-byte packet already in flight still finishes at its original 2-ms deadline.

// The middle byte starts in a bad period and is lost; good-period bytes arrive.

// A queued byte starting at 3 ms belongs to the good period [3 ms, 5 ms).
// Its predecessor's earlier-scheduled completion must not make it capture the bad rate.

// Duplication creates one queueing copy, with two transmissions and no recursive copies.

// A generated copy can overflow the same zero-slot queue as any other packet.

// The copy waits for a second shared grant, even though the physical link is faster.

// The shared incoming receiver also serializes both the original and its copy.

// Removing a path cancels its periods and any copy not yet admitted.
