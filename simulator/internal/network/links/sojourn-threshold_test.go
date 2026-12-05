package links

import (
	"math/rand"
	"reflect"
	"testing"
	"time"

	"load-balancer/engine"
)

// Every owner sees the same FIFO wait, independently of serialization and travel.
func TestSojournThresholdSignalsAtDequeueAndPreservesAdmission(t *testing.T) {
	for _, owner := range congestionQueueOwners {
		t.Run(owner.name, func(t *testing.T) {
			e := engine.New(30 * time.Millisecond)
			link := NewLink(e, Config{
				BandwidthBitsPerSecond: 8_000, PacketTravelTime: 5 * time.Millisecond, QueueCapacity: 4,
				QueuePolicy: QueueSojournThreshold, CongestionSojournThreshold: 2 * time.Millisecond,
				CongestionSignalProbability: 1,
			}, nil)
			queue := owner.make(e, link)
			var marks []bool
			var arrivals []time.Duration
			arrive := func(marked bool) {
				marks = append(marks, marked)
				arrivals = append(arrivals, e.Now())
			}
			for _, state := range []ECNState{Capable, Capable, Capable, AlreadyMarked, NotCapable} {
				if !queue.TransmitECN(1, state, arrive) {
					t.Fatal("an idle packet and four waiting packets should be admitted")
				}
			}
			if queue.TransmitECN(1, Capable, arrive) {
				t.Fatal("sojourn signaling must preserve the hard full-queue drop")
			}
			before := queue.Stats()
			if before.ECNMarkedPackets != 0 || before.CongestionDroppedPackets != 0 || before.QueueDroppedPackets != 1 {
				t.Fatalf("sojourn was guessed at admission: %+v", before)
			}
			runLinkUntil(t, e, time.Millisecond)
			if queue.Stats().ECNMarkedPackets != 0 {
				t.Fatal("a one-millisecond wait is below threshold")
			}
			runLinkUntil(t, e, 2*time.Millisecond)
			if queue.Stats().ECNMarkedPackets != 1 {
				t.Fatal("the actual two-millisecond wait must mark exactly at threshold")
			}
			runLinkUntil(t, e, e.EndTime())
			stats := queue.Stats()
			if stats.OfferedPackets != 6 || stats.AcceptedPackets != 5 || stats.QueueDroppedPackets != 2 ||
				stats.CongestionDroppedPackets != 1 || stats.ECNMarkedPackets != 1 ||
				stats.TransmittedBytes != 4 || stats.DeliveredPackets != 4 || stats.QueuedPackets != 0 ||
				stats.QueueWaitNanoseconds != uint64(10*time.Millisecond) {
				t.Fatalf("dequeue changed admission totals, repeated a signal or consumed bandwidth for a drop: %+v", stats)
			}
			if !reflect.DeepEqual(marks, []bool{false, false, true, true}) ||
				!reflect.DeepEqual(arrivals, []time.Duration{6 * time.Millisecond, 7 * time.Millisecond, 8 * time.Millisecond, 9 * time.Millisecond}) {
				t.Fatalf("marks=%v arrivals=%v", marks, arrivals)
			}
			switch queue := queue.(type) {
			case *Input:
				shared := queue.ingress.Stats()
				if shared.ECNMarkedPackets != 1 || shared.CongestionDroppedPackets != 1 || shared.QueueDroppedPackets != 2 {
					t.Fatalf("ingress aggregate lost dequeue signals: %+v", shared)
				}
			case *Output:
				shared := queue.egress.Stats()
				if shared.ECNMarkedPackets != 1 || shared.CongestionDroppedPackets != 1 || shared.QueueDroppedPackets != 2 || shared.ForwardedPackets != 4 {
					t.Fatalf("egress aggregate charged a dropped packet or lost signals: %+v", shared)
				}
			}
		})
	}
}

func TestSojournDropsDrainWaitingHeadsAtTheSameVirtualTime(t *testing.T) {
	for _, owner := range congestionQueueOwners {
		t.Run(owner.name, func(t *testing.T) {
			e := engine.New(10 * time.Millisecond)
			link := NewLink(e, Config{
				BandwidthBitsPerSecond: 8_000, QueueCapacity: 3,
				QueuePolicy: QueueSojournThreshold, CongestionSojournThreshold: time.Millisecond,
				CongestionSignalProbability: 1,
			}, nil)
			queue := owner.make(e, link)
			queue.Transmit(1, func() {})
			for range 2 {
				if !queue.Transmit(1, func() { t.Error("NotECT dequeue drop arrived") }) {
					t.Fatal("NotECT packets must be admitted before their wait is known")
				}
			}
			var arrived time.Duration
			queue.TransmitECN(1, Capable, func(marked bool) {
				if !marked {
					t.Error("remaining capable head was not marked")
				}
				arrived = e.Now()
			})
			runLinkUntil(t, e, e.EndTime())
			stats := queue.Stats()
			if arrived != 2*time.Millisecond || stats.TransmittedBytes != 2 || stats.CongestionDroppedPackets != 2 || stats.QueueWaitNanoseconds != uint64(3*time.Millisecond) {
				t.Fatalf("drop did not release its head immediately: arrival=%v stats=%+v", arrived, stats)
			}
		})
	}
}

func TestSojournIncludesSharedIngressAndForwardingBudgetWait(t *testing.T) {
	t.Run("another-input", func(t *testing.T) {
		e := engine.New(20 * time.Millisecond)
		link := NewLink(e, Config{
			BandwidthBitsPerSecond: 8_000, QueueCapacity: 1,
			QueuePolicy: QueueSojournThreshold, CongestionSojournThreshold: 5 * time.Millisecond, CongestionSignalProbability: 1,
		}, nil)
		ingress := NewIngress(link)
		ingress.AddInput().Transmit(10, func() {})
		input := ingress.AddInput()
		input.TransmitECN(1, Capable, func(marked bool) {
			if !marked || e.Now() != 11*time.Millisecond {
				t.Errorf("shared ingress mark=%v arrival=%v", marked, e.Now())
			}
		})
		runLinkUntil(t, e, e.EndTime())
		if input.Stats().ECNMarkedPackets != 1 || ingress.Stats().ECNMarkedPackets != 1 {
			t.Fatal("waiting behind another input was not measured")
		}
	})
	t.Run("forwarding-budget", func(t *testing.T) {
		e := engine.New(20 * time.Millisecond)
		egress := NewEgress(e, 8_000)
		config := Config{
			BandwidthBitsPerSecond: 8_000_000, QueueCapacity: 1,
			QueuePolicy: QueueSojournThreshold, CongestionSojournThreshold: 5 * time.Millisecond, CongestionSignalProbability: 1,
		}
		egress.AddOutput(NewLink(e, config, nil)).Transmit(10, func() {})
		output := egress.AddOutput(NewLink(e, config, nil))
		output.TransmitECN(1, Capable, func(marked bool) {
			if !marked || e.Now() != 10*time.Millisecond+time.Microsecond {
				t.Errorf("budget mark=%v arrival=%v", marked, e.Now())
			}
		})
		runLinkUntil(t, e, e.EndTime())
		if output.Stats().ECNMarkedPackets != 1 || output.Stats().QueueWaitNanoseconds != uint64(10*time.Millisecond) || egress.Stats().ECNMarkedPackets != 1 {
			t.Fatal("waiting for a grant on an idle link was not measured")
		}
	})
}

func TestSojournSignalProbabilityDrawsOnlyAtEligibleDequeue(t *testing.T) {
	for _, owner := range congestionQueueOwners {
		t.Run(owner.name, func(t *testing.T) {
			e := engine.New(10 * time.Millisecond)
			config := Config{BandwidthBitsPerSecond: 8_000, QueueCapacity: 3, QueuePolicy: QueueSojournThreshold,
				CongestionSojournThreshold: 2 * time.Millisecond, CongestionSignalProbability: 0.5}
			link := NewLink(e, config, nil)
			source := &congestionCountingSource{Source: rand.NewSource(7)}
			link.SetCongestionRNG(rand.New(source))
			queue := owner.make(e, link)
			for _, state := range []ECNState{Capable, Capable, Capable, AlreadyMarked} {
				queue.TransmitECN(1, state, func(bool) {})
			}
			queue.TransmitECN(1, Capable, func(bool) { t.Error("overflow arrived") })
			if source.draws != 0 {
				t.Fatal("sojourn policy sampled during admission")
			}
			runLinkUntil(t, e, e.EndTime())
			if source.draws != 1 {
				t.Fatalf("random draws=%d; only the unmarked head at threshold is eligible", source.draws)
			}
		})
	}
}

func TestSojournThresholdValidation(t *testing.T) {
	for _, threshold := range []time.Duration{-1, 0} {
		t.Run(threshold.String(), func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("sojourn policy accepted a nonpositive threshold")
				}
			}()
			NewLink(engine.New(time.Second), Config{BandwidthBitsPerSecond: 8_000,
				QueuePolicy: QueueSojournThreshold, CongestionSojournThreshold: threshold}, nil)
		})
	}
}

func TestSojournZeroCapacityAllowsOnlyImmediatePackets(t *testing.T) {
	for _, owner := range congestionQueueOwners {
		t.Run(owner.name, func(t *testing.T) {
			e := engine.New(20 * time.Millisecond)
			link := NewLink(e, Config{BandwidthBitsPerSecond: 8_000, PacketTravelTime: 10 * time.Millisecond,
				QueuePolicy: QueueSojournThreshold, CongestionSojournThreshold: time.Nanosecond, CongestionSignalProbability: 1}, nil)
			queue := owner.make(e, link)
			var marks []bool
			arrive := func(marked bool) { marks = append(marks, marked) }
			if !queue.TransmitECN(1, Capable, arrive) || queue.TransmitECN(1, Capable, arrive) {
				t.Fatal("zero capacity must permit an immediate transmission and reject a waiting arrival")
			}
			runLinkUntil(t, e, time.Millisecond)
			if !queue.TransmitECN(1, Capable, arrive) {
				t.Fatal("travel time must not consume the transmitter or a waiting slot")
			}
			runLinkUntil(t, e, e.EndTime())
			stats := queue.Stats()
			if !reflect.DeepEqual(marks, []bool{false, false}) || stats.ECNMarkedPackets != 0 || stats.CongestionDroppedPackets != 0 || stats.QueueDroppedPackets != 1 {
				t.Fatalf("immediate packets were signaled: marks=%v stats=%+v", marks, stats)
			}
		})
	}
}

func TestSojournPolicyEditUsesOriginalEnqueueTime(t *testing.T) {
	for _, owner := range congestionQueueOwners {
		t.Run(owner.name, func(t *testing.T) {
			e := engine.New(20 * time.Millisecond)
			config := Config{BandwidthBitsPerSecond: 8_000, QueueCapacity: 2}
			link := NewLink(e, config, nil)
			queue := owner.make(e, link)
			queue.Transmit(4, func() {})
			var marked bool
			queue.TransmitECN(1, Capable, func(mark bool) { marked = mark })
			queue.Transmit(1, func() { t.Error("old NotECT head arrived") })
			runLinkUntil(t, e, 2*time.Millisecond)
			config.QueuePolicy = QueueSojournThreshold
			config.CongestionSojournThreshold = 3 * time.Millisecond
			config.CongestionSignalProbability = 1
			link.PrepareConfig(config, nil).Apply()
			runLinkUntil(t, e, e.EndTime())
			stats := queue.Stats()
			if !marked || stats.ECNMarkedPackets != 1 || stats.CongestionDroppedPackets != 1 || stats.AcceptedPackets != 3 || stats.TransmittedBytes != 5 {
				t.Fatalf("edit forgot original waiting time or capability: marked=%v stats=%+v", marked, stats)
			}
		})
	}
}
