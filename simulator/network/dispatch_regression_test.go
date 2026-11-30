package network

import (
	"testing"
	"time"

	"load-balancer/engine"
)

// A sampler changes the link to 4 kbit/s and no loss while returning 10 ms travel.
// One byte then arrives after 2 ms of transmission plus the sampled 10 ms.
func TestLinkTravelSamplerReconfigurationKeepsTravelAndUpdatesTransmission(t *testing.T) {
	for _, processes := range []bool{false, true} {
		name := "scalar limits"
		if processes {
			name = "random processes"
		}
		t.Run(name, func(t *testing.T) {
			e := engine.New(20 * time.Millisecond)
			config := Config{
				BandwidthBitsPerSecond:  8_000,
				PacketTravelTimeProfile: "travel",
				LossRate:                1,
			}
			link := NewLink(e, config, nil)
			link.ConfigureRandomness(RandomBindings{
				SampleTravelTime: func() time.Duration {
					// Reconfigure while sampling; this packet keeps its sampled travel time.
					if link.Ready() {
						t.Fatal("the travel sampler must see the transmitter as busy")
					}
					config.PacketTravelTimeProfile = ""
					config.PacketTravelTime = 15 * time.Millisecond
					if processes {
						config.BandwidthProcess = BandwidthProcessConfig{
							ValueProfile: "bandwidth", Interval: time.Second,
						}
						config.LossProcess = LossProcessConfig{
							GoodDuration: time.Second, BadDuration: time.Second,
							BadLossRate: 1,
						}
					} else {
						config.BandwidthBitsPerSecond = 4_000
						config.LossRate = 0
					}
					link.PrepareConfig(config, nil).Apply()
					link.ConfigureRandomness(RandomBindings{SampleBandwidth: func() int64 { return 4_000 }})
					return 10 * time.Millisecond
				},
			})
			var arrivedAt time.Duration
			link.Transmit(1, func() { arrivedAt = e.Now() })
			runLinkUntil(t, e, e.EndTime())

			if arrivedAt != 12*time.Millisecond {
				t.Fatalf("arrival = %v, want sampled travel plus the new serialization rate (12ms)", arrivedAt)
			}
			if stats := link.Stats(); stats.DeliveredPackets != 1 || stats.LostPackets != 0 {
				t.Fatalf("the packet did not use the loss settings installed by its sampler: %+v", stats)
			}
		})
	}
}

// Even with duplication probability zero, a configured delay requires bindings.
func TestLinkDisabledDuplicationDelayStillRequiresBindings(t *testing.T) {
	e := engine.New(time.Second)
	link := NewLink(e, Config{
		BandwidthBitsPerSecond: 8_000,
		Duplication:            DuplicationConfig{Delay: time.Nanosecond},
	}, nil)
	expectLinkPanic(t, func() { link.Transmit(1, func() {}) })
	if !link.Ready() || e.Pending() != 0 {
		t.Fatal("missing bindings changed transmitter or event state before failing")
	}
}

func TestTravelSamplerSwitchesBetweenScalarAndProfileLoss(t *testing.T) {
	process := LossProcessConfig{
		GoodDurationProfile: "good", BadDurationProfile: "bad", BadLossRate: 1,
	}
	for _, startWithProcess := range []bool{false, true} {
		name := "enable profile process"
		if startWithProcess {
			name = "disable profile process"
		}
		t.Run(name, func(t *testing.T) {
			e := engine.New(2 * time.Millisecond)
			config := Config{
				BandwidthBitsPerSecond: 8_000, PacketTravelTimeProfile: "travel", LossRate: 1,
			}
			if startWithProcess {
				config.LossProcess = process
			}
			link := NewLink(e, config, nil)
			travelSamples, periodSamples := 0, 0
			bindings := RandomBindings{SampleGoodDuration: func() time.Duration {
				periodSamples++
				return time.Second
			}, SampleBadDuration: func() time.Duration { return time.Second }}
			bindings.SampleTravelTime = func() time.Duration {
				travelSamples++
				if startWithProcess {
					config.LossProcess = LossProcessConfig{}
				} else {
					config.LossProcess = process
				}
				link.PrepareConfig(config, nil).Apply()
				link.ConfigureRandomness(bindings)
				return 0
			}
			link.ConfigureRandomness(bindings)
			arrivals := 0
			link.Transmit(1, func() { arrivals++ })
			runLinkUntil(t, e, e.EndTime())
			wantArrivals, wantLosses := 1, uint64(0)
			if startWithProcess {
				wantArrivals, wantLosses = 0, 1
			}
			if arrivals != wantArrivals || link.Stats().LostPackets != wantLosses || travelSamples != 1 || periodSamples != 1 {
				t.Fatalf("arrivals=%d stats=%+v travel samples=%d period samples=%d", arrivals, link.Stats(), travelSamples, periodSamples)
			}
		})
	}
}

// An empty dispatcher must still record an unfinished wait or cancel a stale wake.
func TestEgressEmptyDispatchClosesBudgetWaitAndCancelsWake(t *testing.T) {
	for _, waiting := range []bool{true, false} {
		name := "obsolete wake"
		if waiting {
			name = "unfinished budget wait"
		}
		t.Run(name, func(t *testing.T) {
			e := engine.New(10 * time.Nanosecond)
			dispatcher := NewEgress(e, 8_000_000_000)
			dispatcher.nextGrantAt = 8 * time.Nanosecond

			// Test each kind of pending bookkeeping independently of queued packets.
			if waiting {
				dispatcher.budgetWaiting = true
			} else {
				dispatcher.wakeAt = dispatcher.nextGrantAt
				dispatcher.wakeEvent = e.ScheduleAt(dispatcher.wakeAt, dispatcher, egressWakeEvent)
			}
			runEgress(t, e, 3*time.Nanosecond)
			dispatcher.dispatch()
			runEgress(t, e, e.EndTime())

			wantWait := time.Duration(0)
			if waiting {
				wantWait = 3 * time.Nanosecond
			}
			if stats := dispatcher.Stats(); stats.BudgetWait != wantWait || stats.BudgetBlocked {
				t.Fatalf("empty dispatch did not close its budget wait: %+v", stats)
			}
			if dispatcher.budgetWaiting || dispatcher.wakeEvent != 0 || e.Pending() != 0 || e.EventsExecuted() != 0 {
				t.Fatal("empty dispatch left budget bookkeeping or executed an obsolete wake")
			}
		})
	}
}
