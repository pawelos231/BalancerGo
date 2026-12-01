package network

import (
	"reflect"
	"testing"
	"time"

	"load-balancer/engine"
)

// A travel sampler still observes the starting packet in its output FIFO.
func TestEgressTravelSamplerKeepsQueuedAdmission(t *testing.T) {
	e := engine.New(3 * time.Millisecond)
	dispatcher := NewEgress(e, 8_000)
	output := dispatcher.AddOutput(NewLink(e, Config{
		BandwidthBitsPerSecond:  8_000,
		QueueCapacity:           1,
		PacketTravelTimeProfile: "travel",
	}, nil))
	other := dispatcher.AddOutput(NewLink(e, Config{
		BandwidthBitsPerSecond: 8_000,
		QueueCapacity:          1,
	}, nil))
	var arrivals []int
	samples := 0
	output.ConfigureRandomness(RandomBindings{SampleTravelTime: func() time.Duration {
		samples++
		if output.Stats().QueuedPackets != 1 || dispatcher.Stats().QueuedPackets != 1 ||
			!output.Stats().Transmitting || !dispatcher.dispatching {
			t.Fatal("the travel sampler must observe the original queued admission during dispatch")
		}
		if output.Transmit(1, func() { t.Error("rejected packet arrived") }) {
			t.Fatal("the starting packet must still occupy this output's only waiting slot")
		}
		if !other.Transmit(1, func() { arrivals = append(arrivals, 2) }) {
			t.Fatal("another output should accept a waiting packet during dispatch")
		}
		if dispatcher.Stats().ForwardedPackets != 0 {
			t.Fatal("nested admission must wait for the current dispatch to finish starting its packet")
		}
		return 0
	}})
	output.Transmit(1, func() { arrivals = append(arrivals, 1) })
	runEgress(t, e, e.EndTime())

	if samples != 1 || !reflect.DeepEqual(arrivals, []int{1, 2}) {
		t.Fatalf("sampling or delivery order changed: samples=%d arrivals=%v", samples, arrivals)
	}
	if stats := dispatcher.Stats(); stats.ForwardedPackets != 2 || stats.ForwardedBytes != 2 ||
		stats.QueuedPackets != 0 || stats.QueueDroppedPackets != 1 || stats.BudgetWait != time.Millisecond {
		t.Fatalf("unexpected shared forwarding counters: %+v", stats)
	}
	if other.Stats().QueueWaitNanoseconds != uint64(time.Millisecond) {
		t.Fatal("the nested packet must wait for the first shared grant")
	}
}

// Duplication runs after transmission, grant reservation, and dispatch cleanup.
func TestEgressDirectStartKeepsDuplicationOrder(t *testing.T) {
	e := engine.New(6 * time.Millisecond)
	dispatcher := NewEgress(e, 8_000)
	output := dispatcher.AddOutput(NewLink(e, Config{
		BandwidthBitsPerSecond: 16_000,
		QueueCapacity:          0,
		Duplication: DuplicationConfig{
			Probability:  1,
			DelayProfile: "copy-delay",
		},
	}, nil))
	other := dispatcher.AddOutput(NewLink(e, Config{
		BandwidthBitsPerSecond: 8_000,
		QueueCapacity:          1,
	}, nil))
	var arrivals []string
	samples := 0
	output.ConfigureRandomness(RandomBindings{SampleDuplicationDelay: func() time.Duration {
		samples++
		if output.Stats().QueuedPackets != 0 || dispatcher.Stats().QueuedPackets != 0 ||
			!output.Stats().Transmitting || dispatcher.dispatching {
			t.Fatal("duplication must sample after the original has started and dispatch has finished")
		}
		if dispatcher.Stats().ForwardedPackets != 1 || dispatcher.nextGrantAt != 2*time.Millisecond ||
			dispatcher.budgetWaiting || dispatcher.wakeEvent != 0 {
			t.Fatal("duplication must observe the completed forwarding grant and wake bookkeeping")
		}
		if !other.Transmit(1, func() { arrivals = append(arrivals, "other@"+e.Now().String()) }) {
			t.Fatal("a free output should accept a packet behind the reserved shared grant")
		}
		if dispatcher.Stats().ForwardedPackets != 1 || !dispatcher.Stats().BudgetBlocked || dispatcher.wakeEvent == 0 {
			t.Fatal("nested admission bypassed the original grant or missed its budget wake")
		}
		return 3 * time.Millisecond
	}})
	if !output.Transmit(2, func() { arrivals = append(arrivals, "original@"+e.Now().String()) }) {
		t.Fatal("an idle output should transmit even with zero waiting slots")
	}
	if len(arrivals) != 0 {
		t.Fatal("direct transmission must deliver through engine events")
	}
	runEgress(t, e, e.EndTime())

	want := []string{"original@1ms", "other@3ms", "original@4ms"}
	if samples != 1 || !reflect.DeepEqual(arrivals, want) {
		t.Fatalf("sampling or delivery order changed: samples=%d arrivals=%v", samples, arrivals)
	}
	if stats := dispatcher.Stats(); stats.ForwardedPackets != 3 || stats.ForwardedBytes != 5 ||
		stats.QueuedPackets != 0 || stats.BudgetWait != 2*time.Millisecond || stats.BudgetBlocked {
		t.Fatalf("unexpected original, nested packet, and copy counters: %+v", stats)
	}
	if stats := output.Stats(); stats.DeliveredPackets != 2 || stats.DuplicatedPackets != 1 ||
		stats.TransmittedBytes != 4 || stats.QueueWaitNanoseconds != 0 {
		t.Fatalf("unexpected output counters: %+v", stats)
	}
	if other.Stats().QueueWaitNanoseconds != uint64(2*time.Millisecond) || dispatcher.wakeEvent != 0 || e.Pending() != 0 {
		t.Fatal("the nested packet's queue wait or wake cleanup changed")
	}
}

// Direct starts close unfinished budget intervals and cancel obsolete wakes.
func TestEgressDirectStartClosesBudgetWaitAndCancelsWake(t *testing.T) {
	e := engine.New(10 * time.Millisecond)
	dispatcher := NewEgress(e, 8_000)
	output := dispatcher.AddOutput(NewLink(e, Config{BandwidthBitsPerSecond: 8_000}, nil))
	dispatcher.nextGrantAt = time.Millisecond
	dispatcher.budgetWaiting = true
	dispatcher.wakeAt = 5 * time.Millisecond
	dispatcher.wakeEvent = e.ScheduleAt(dispatcher.wakeAt, dispatcher, egressWakeEvent)
	runEgress(t, e, time.Millisecond)

	output.Transmit(1, func() {})
	if stats := dispatcher.Stats(); stats.BudgetWait != time.Millisecond || stats.BudgetBlocked ||
		stats.ForwardedPackets != 1 || stats.QueuedPackets != 0 {
		t.Fatalf("direct start did not close the old budget wait: %+v", stats)
	}
	if dispatcher.budgetWaiting || dispatcher.dispatching || dispatcher.wakeEvent != 0 || e.Pending() != 1 {
		t.Fatal("direct start left obsolete budget bookkeeping or lost its transmission event")
	}
	runEgress(t, e, e.EndTime())
	if e.EventsExecuted() != 2 || output.Stats().DeliveredPackets != 1 {
		t.Fatal("the canceled budget wake executed or the direct packet failed to arrive")
	}
}

// Unprepared random settings still fail with the original packet left queued.
func TestEgressUnpreparedRandomnessKeepsQueuedPacket(t *testing.T) {
	configs := map[string]Config{
		"bandwidth": {BandwidthProcess: BandwidthProcessConfig{
			ValueProfile: "bandwidth", Interval: time.Millisecond,
		}},
		"loss": {LossProcess: LossProcessConfig{
			GoodDuration: time.Millisecond, BadDuration: time.Millisecond,
		}},
		"duplication":          {Duplication: DuplicationConfig{Probability: 1}},
		"disabled duplication": {Duplication: DuplicationConfig{Delay: time.Nanosecond}},
	}
	for name, config := range configs {
		t.Run(name, func(t *testing.T) {
			config.BandwidthBitsPerSecond = 8_000
			e := engine.New(time.Second)
			dispatcher := NewEgress(e, 8_000)
			output := dispatcher.AddOutput(NewLink(e, config, nil))
			dispatcher.wakeAt = time.Millisecond
			dispatcher.wakeEvent = e.ScheduleAt(dispatcher.wakeAt, dispatcher, egressWakeEvent)

			expectEgressPanic(t, func() { output.Transmit(1, func() {}) })

			if stats := output.Stats(); stats.QueuedPackets != 1 || stats.AcceptedPackets != 1 || stats.Transmitting {
				t.Fatalf("missing bindings changed the admitted packet: %+v", stats)
			}
			if stats := dispatcher.Stats(); stats.QueuedPackets != 1 || stats.ForwardedPackets != 0 {
				t.Fatalf("missing bindings changed forwarding counters: %+v", stats)
			}
			if dispatcher.dispatching || dispatcher.budgetWaiting || dispatcher.wakeEvent != 0 || e.Pending() != 0 {
				t.Fatal("the failed start did not run dispatch cleanup")
			}
		})
	}
}
