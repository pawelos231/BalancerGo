package links

import (
	"testing"
	"time"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
)

func interfaceTestOutput(e *engine.Engine, dispatcher *Egress, direction TXDirection, rate int64) *Output {
	return dispatcher.AddDirectedOutput(NewLink(e, Config{
		BandwidthBitsPerSecond: rate, QueueCapacity: 100_000,
	}, nil), direction)
}

func interfaceTestEgress(e *engine.Engine, policy TXPolicy, config Config) *Egress {
	dispatcher := NewEgressWithPolicy(e, 80_000, policy)
	dispatcher.EnableInterfaces(config, config, nil, nil)
	return dispatcher
}

// A 100 ms NIC and 1000 ms access hop deliver at 1100 ms; the other NIC overlaps.
func TestInterfacesSerializeAfterSchedulingAndRunConcurrently(t *testing.T) {
	for _, policy := range []TXPolicy{TXFIFO, TXDRR, TXWFQ} {
		t.Run(string(policy), func(t *testing.T) {
			e := engine.New(3 * time.Second)
			config := Config{BandwidthBitsPerSecond: 8_000, QueueCapacity: 8}
			dispatcher := interfaceTestEgress(e, policy, config)
			backend := interfaceTestOutput(e, dispatcher, TXToBackend, 800)
			otherBackend := interfaceTestOutput(e, dispatcher, TXToBackend, 8_000)
			client := interfaceTestOutput(e, dispatcher, TXToClient, 8_000)
			arrivals := make(map[string]time.Duration)

			backend.Transmit(100, func() { arrivals["backend"] = e.Now() })
			backend.Transmit(100, func() { arrivals["busyBranch"] = e.Now() })
			otherBackend.Transmit(100, func() { arrivals["otherBackend"] = e.Now() })
			client.Transmit(100, func() { arrivals["client"] = e.Now() })

			if err := e.RunUntil(10 * time.Millisecond); err != nil {
				t.Fatal(err)
			}
			if !dispatcher.TXInterface(TXToBackend).Stats().Transmitting ||
				!dispatcher.TXInterface(TXToClient).Stats().Transmitting {
				t.Fatal("the two physical NICs should transmit concurrently")
			}
			if err := e.RunUntil(3 * time.Second); err != nil {
				t.Fatal(err)
			}

			want := map[string]time.Duration{
				"backend": 1100 * time.Millisecond, "busyBranch": 2200 * time.Millisecond,
				"otherBackend": 300 * time.Millisecond, "client": 210 * time.Millisecond,
			}
			for id, at := range want {
				if arrivals[id] != at {
					t.Errorf("%s arrival = %s; want %s", id, arrivals[id], at)
				}
			}
			if stats := dispatcher.Stats(); stats.ForwardedPackets != 4 || stats.ForwardedBytes != 400 {
				t.Fatalf("each NIC start must charge exactly one shared grant: %+v", stats)
			}
		})
	}
}

// Two branches share one waiting slot: ECN can mark it, and every rejection counts once.
func TestInterfaceAggregateCapacityAndAQMHaveOneLedger(t *testing.T) {
	for _, test := range []struct {
		name  string
		state ECNState
	}{
		{"not-ect", NotCapable}, {"ect", Capable}, {"already-ce", AlreadyMarked},
	} {
		t.Run(test.name, func(t *testing.T) {
			state := test.state
			e := engine.New(time.Second)
			dispatcher := interfaceTestEgress(e, TXFIFO, Config{
				BandwidthBitsPerSecond: 8_000, QueueCapacity: 1,
				QueuePolicy: QueueThreshold, CongestionThresholdPercent: 100, CongestionSignalProbability: 1,
			})
			first := interfaceTestOutput(e, dispatcher, TXToBackend, 8_000)
			second := interfaceTestOutput(e, dispatcher, TXToBackend, 8_000)

			first.Transmit(100, func() {})
			marked := false
			accepted := second.TransmitECN(100, state, func(ce bool) { marked = ce })

			wantAccepted := state != NotCapable
			if accepted != wantAccepted {
				t.Fatalf("admission=%v; want %v", accepted, wantAccepted)
			}
			if wantAccepted && second.Transmit(100, func() {}) {
				t.Fatal("aggregate capacity must reject a second waiter")
			}
			if err := e.RunUntil(time.Second); err != nil {
				t.Fatal(err)
			}

			stats := dispatcher.TXInterface(TXToBackend).Stats()
			global, branch := dispatcher.Stats(), second.Stats()
			if stats.QueueDroppedPackets != 1 || global.QueueDroppedPackets != 1 || branch.QueueDroppedPackets != 1 {
				t.Fatalf("one canonical drop and matching views: NIC=%+v global=%+v branch=%+v", stats, global, branch)
			}
			wantMarks := uint64(0)
			if state == Capable {
				wantMarks = 1
			}
			if stats.ECNMarkedPackets != wantMarks || marked != wantAccepted {
				t.Fatalf("new marks=%d, delivered CE=%v", stats.ECNMarkedPackets, marked)
			}
		})
	}
}

// Both waiters spend 100 ms in the buffer; neither serializer belongs in that wait.
func TestInterfaceSojournEndsAtNICStart(t *testing.T) {
	e := engine.New(time.Second)
	dispatcher := interfaceTestEgress(e, TXWFQ, Config{
		BandwidthBitsPerSecond: 8_000, QueueCapacity: 8, QueuePolicy: QueueSojournThreshold,
		CongestionSojournThreshold: 50 * time.Millisecond, CongestionSignalProbability: 1,
	})
	first := interfaceTestOutput(e, dispatcher, TXToBackend, 8_000)
	drop := interfaceTestOutput(e, dispatcher, TXToBackend, 8_000)
	mark := interfaceTestOutput(e, dispatcher, TXToBackend, 8_000)

	first.Transmit(100, func() {})
	drop.Transmit(100, func() { t.Error("Not-ECT waiter survived aggregate sojourn AQM") })
	marked := false
	mark.TransmitECN(100, Capable, func(ce bool) { marked = ce })

	if err := e.RunUntil(time.Second); err != nil {
		t.Fatal(err)
	}
	stats := dispatcher.TXInterface(TXToBackend).Stats()
	if !marked || stats.CongestionDroppedPackets != 1 || stats.ECNMarkedPackets != 1 {
		t.Fatalf("unexpected aggregate AQM: %+v, marked=%v", stats, marked)
	}
	if stats.QueueWaitNanoseconds != uint64(200*time.Millisecond) || dispatcher.Stats().ForwardedPackets != 2 {
		t.Fatalf("wait should exclude NIC/access serialization and drops consume no grant: %+v", stats)
	}
}

// Doubling TX rate halfway through a packet changes only the next serialization.
func TestInterfaceEditsFreezeActiveSerializationAndKeepAdmittedWaiters(t *testing.T) {
	e := engine.New(time.Second)
	dispatcher := interfaceTestEgress(e, TXFIFO, Config{BandwidthBitsPerSecond: 8_000, QueueCapacity: 8})
	first := interfaceTestOutput(e, dispatcher, TXToBackend, 8_000)
	second := interfaceTestOutput(e, dispatcher, TXToBackend, 8_000)
	var firstAt, secondAt time.Duration

	first.Transmit(100, func() { firstAt = e.Now() })
	second.Transmit(100, func() { secondAt = e.Now() })

	if err := e.RunUntil(50 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	tx := dispatcher.TXInterface(TXToBackend)
	tx.PrepareConfig(Config{BandwidthBitsPerSecond: 16_000, QueueCapacity: 0}, nil).Apply()
	if second.Transmit(100, func() {}) {
		t.Fatal("shrunk aggregate buffer accepted a new waiter")
	}
	if err := e.RunUntil(time.Second); err != nil {
		t.Fatal(err)
	}

	if firstAt != 200*time.Millisecond || secondAt != 250*time.Millisecond {
		t.Fatalf("active NIC duration changed or admitted waiter lost: first=%s second=%s", firstAt, secondAt)
	}
}

// One slow access branch holds 50,000 heads; opening its fast NIC updates one gate.
func TestBlockedNICReadinessRetainsFiftyThousandFlowHeads(t *testing.T) {
	for _, policy := range []TXPolicy{TXFIFO, TXDRR, TXWFQ} {
		t.Run(string(policy), func(t *testing.T) {
			e := engine.New(time.Second)
			config := Config{BandwidthBitsPerSecond: 800_000, QueueCapacity: 60_000}
			dispatcher := interfaceTestEgress(e, policy, config)
			output := interfaceTestOutput(e, dispatcher, TXToBackend, 8)

			output.Transmit(1, func() {})
			for index := 0; index < 50_000; index++ {
				key := &packetmodel.ClientKey{SrcPort: uint16(index)}
				arrival := packetArrival{packet: &packetmodel.Packet{Key: key}}
				arrival.target.receiver = arrivalCallback(func() {})
				arrival.target.kind = callbackArrivalKind
				output.transmit(1, NotCapable, &arrival, false)
			}

			if err := e.RunUntil(10 * time.Microsecond); err != nil {
				t.Fatal(err)
			}

			if dispatcher.scheduler.hasReady() || output.queued() != 50_000 {
				t.Fatal("NIC completion made busy endpoint heads eligible")
			}
			tx := dispatcher.TXInterface(TXToBackend)
			switch scheduler := tx.qdisc.scheduler.(type) {
			case *fifoScheduler:
				if scheduler.egress.readyOutputs.Len() != 0 {
					t.Fatal("busy FIFO branch retained a ready head")
				}
			case *drrScheduler:
				if scheduler.readiness.eligible != 0 || scheduler.readiness.outputs[output].heads != 50_000 {
					t.Fatal("DRR must cache all blocked heads as one branch readiness update")
				}
			case *wfqScheduler:
				if len(scheduler.ready) != 0 || len(scheduler.outputs[output].heads) != 50_000 {
					t.Fatal("WFQ must retain flow heads below the gated branch")
				}
			}
		})
	}
}

// Two flows split NIC reference service even while the separate global grant changes.
func TestInterfaceWFQClockUsesPhysicalTXRateAcrossEdits(t *testing.T) {
	e := engine.New(time.Second)
	dispatcher := interfaceTestEgress(e, TXWFQ, Config{BandwidthBitsPerSecond: 8_000, QueueCapacity: 8})
	first := interfaceTestOutput(e, dispatcher, TXToBackend, 800)
	second := interfaceTestOutput(e, dispatcher, TXToBackend, 800)

	first.Transmit(100, func() {})
	second.Transmit(100, func() {})
	tx := dispatcher.TXInterface(TXToBackend)
	clock := tx.qdisc.scheduler.(*wfqScheduler)

	if err := e.RunUntil(50 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	// 1000 B/s at the NIC, divided between two 100-byte reference flows.
	// The old 10,000 B/s global grant must never drive this reference server.
	dispatcher.PrepareForwardingConfig(1_600).Apply()
	if clock.clock != wfqBytes(25) || clock.clockAt != e.Now() {
		t.Fatalf("global grant edit changed the NIC reference clock: %+v", clock.clock)
	}
	if err := e.RunUntil(100 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	tx.PrepareConfig(Config{BandwidthBitsPerSecond: 16_000, QueueCapacity: 8}, nil).Apply()
	if clock.clock != wfqBytes(50) || clock.clockAt != e.Now() {
		t.Fatalf("TX edit failed to integrate old physical rate first: %+v", clock.clock)
	}
	if err := e.RunUntil(125 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	dispatcher.PrepareForwardingConfig(800).Apply()
	if clock.clock != wfqBytes(75) || tx.qdisc.forwardingBitsPerSecond != 16_000 {
		t.Fatalf("reference service failed to use new physical rate: %+v", clock.clock)
	}
}

// Retirement cancels its handoff, but the NIC finishes and serves another branch.
func TestRetiringReservedBranchPreservesUnrelatedNICWork(t *testing.T) {
	for _, policy := range []TXPolicy{TXFIFO, TXDRR, TXWFQ} {
		t.Run(string(policy), func(t *testing.T) {
			e := engine.New(time.Second)
			config := Config{BandwidthBitsPerSecond: 8_000, QueueCapacity: 8}
			dispatcher := interfaceTestEgress(e, policy, config)
			retiring := interfaceTestOutput(e, dispatcher, TXToBackend, 8_000)
			surviving := interfaceTestOutput(e, dispatcher, TXToBackend, 8_000)

			retiring.Transmit(100, func() { t.Error("retired active handoff arrived") })
			retiring.Transmit(100, func() { t.Error("retired queued packet arrived") })
			var arrived time.Duration
			surviving.Transmit(100, func() { arrived = e.Now() })

			if err := e.RunUntil(50 * time.Millisecond); err != nil {
				t.Fatal(err)
			}
			retiring.Retire()
			if !dispatcher.TXInterface(TXToBackend).Stats().Transmitting {
				t.Fatal("retirement canceled shared active NIC work")
			}
			if err := e.RunUntil(time.Second); err != nil {
				t.Fatal(err)
			}

			if arrived != 300*time.Millisecond || dispatcher.Stats().ForwardedPackets != 2 {
				t.Fatalf("unrelated branch blocked or retired queue spent grant: arrival=%s stats=%+v",
					arrived, dispatcher.Stats())
			}
		})
	}
}

// Zero means no waiting room; idle resources can still start a packet immediately.
func TestZeroInterfaceAndBranchCapacityAllowOnlyImmediateStarts(t *testing.T) {
	e := engine.New(time.Second)
	dispatcher := interfaceTestEgress(e, TXFIFO, Config{BandwidthBitsPerSecond: 8_000})
	backendLink := NewLink(e, Config{BandwidthBitsPerSecond: 8_000}, nil)
	clientLink := NewLink(e, Config{BandwidthBitsPerSecond: 8_000}, nil)
	backend := dispatcher.AddDirectedOutput(backendLink, TXToBackend)
	client := dispatcher.AddDirectedOutput(clientLink, TXToClient)

	if !backend.Transmit(100, func() {}) {
		t.Fatal("idle zero-capacity NIC rejected an immediate start")
	}
	if backend.Transmit(100, func() {}) {
		t.Fatal("busy zero-capacity NIC accepted a waiter")
	}
	if client.Transmit(100, func() {}) {
		t.Fatal("zero-capacity NIC accepted work while global grant was blocked")
	}
	if err := e.RunUntil(10 * time.Millisecond); err != nil {
		t.Fatal(err)
	}

	if !client.Transmit(100, func() {}) {
		t.Fatal("free independent NIC failed to start when grant reopened")
	}
	if dispatcher.Stats().QueuedPackets != 0 || dispatcher.TXInterface(TXToBackend).Stats().QueuedPackets != 0 {
		t.Fatal("active serializers occupied waiting capacity")
	}
}

// Another NIC's backlog must not keep an empty completed branch in the DRR cache.
func TestDRRReadinessReleasesEmptyOutputWithOtherGroupBacklog(t *testing.T) {
	e := engine.New(2 * time.Second)
	dispatcher := interfaceTestEgress(e, TXDRR, Config{BandwidthBitsPerSecond: 8_000, QueueCapacity: 8})
	finishing := interfaceTestOutput(e, dispatcher, TXToBackend, 8_000)
	backend := interfaceTestOutput(e, dispatcher, TXToBackend, 800)
	client := interfaceTestOutput(e, dispatcher, TXToClient, 8_000)

	finishing.Transmit(100, func() {})
	backend.Transmit(100, func() {})

	if err := e.RunUntil(50 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	dispatcher.PrepareForwardingConfig(800).Apply()
	if err := e.RunUntil(120 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	client.Transmit(100, func() {})
	if err := e.RunUntil(200 * time.Millisecond); err != nil {
		t.Fatal(err)
	}

	if dispatcher.Stats().QueuedPackets != 1 {
		t.Fatal("fixture needs other-interface backlog at empty branch completion")
	}
	cache := dispatcher.TXInterface(TXToBackend).qdisc.scheduler.(*drrScheduler).readiness
	if _, retained := cache.outputs[finishing]; retained {
		t.Fatal("empty completion retained a zero-head output")
	}
	finishing.Retire()
	if _, retained := cache.outputs[finishing]; retained {
		t.Fatal("cache retained retired empty output")
	}
}
