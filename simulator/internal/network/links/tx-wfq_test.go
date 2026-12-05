package links

import (
	"math"
	"reflect"
	"testing"
	"time"

	"load-balancer/engine"
)

func checkWFQClock(t *testing.T, actual, expected wfqTag) {
	t.Helper()
	// Each fixed-point division rounds down by less than 2^-64 byte rounds.
	if expected.less(actual) || (wfqTag{0, 0, 4}).less(expected.subtract(actual)) {
		t.Fatalf("virtual clock = %v, want %v within four fractional units", actual, expected)
	}
}

func TestWFQByteFairnessAcrossOutputs(t *testing.T) {
	for _, separate := range []bool{false, true} {
		name := "same-output"
		if separate {
			name = "different-outputs"
		}
		t.Run(name, func(t *testing.T) {
			e := engine.New(time.Second)
			dispatcher := NewEgressWithPolicy(e, 8_000_000, TXWFQ)
			first := dispatcher.AddOutput(egressLink(e, 100))
			second := first
			if separate {
				second = dispatcher.AddOutput(egressLink(e, 100))
			}
			receiver := &txReceiver{}
			first.Transmit(1, func() {})
			for i := range 12 {
				submitTX(first, receiver, 1, uint64(i), 1000, NotCapable)
			}
			for i := range 24 {
				submitTX(second, receiver, 2, uint64(i), 500, NotCapable)
			}
			runEgress(t, e, 6*time.Millisecond)
			var flows []uint16
			bytes := map[uint16]int{}
			next := map[uint16]uint64{}
			for _, packet := range receiver.packets {
				flows = append(flows, packet.flow)
				bytes[packet.flow] += packet.bytes
				if packet.seq != next[packet.flow] {
					t.Fatalf("flow %d reordered at packet %d", packet.flow, packet.seq)
				}
				next[packet.flow]++
			}
			want := []uint16{2, 1, 2, 2, 1, 2, 2, 1, 2}
			if !reflect.DeepEqual(flows, want) || bytes[1] != 3000 || bytes[2] != 3000 {
				t.Fatalf("service = %v, bytes = %v", flows, bytes)
			}
		})
	}
}

func TestTXPolicyComparisonWithPersistentBacklog(t *testing.T) {
	for _, policy := range []TXPolicy{TXFIFO, TXDRR, TXWFQ} {
		t.Run(string(policy), func(t *testing.T) {
			e := engine.New(time.Second)
			output := NewEgressWithPolicy(e, 8_000_000, policy).AddOutput(egressLink(e, 100))
			receiver := &txReceiver{}
			output.Transmit(1, func() {})
			for i := range 12 {
				submitTX(output, receiver, 1, uint64(i), 1000, NotCapable)
			}
			for i := range 24 {
				submitTX(output, receiver, 2, uint64(i), 500, NotCapable)
			}
			runEgress(t, e, 6*time.Millisecond)
			bytes := map[uint16]int{}
			for _, packet := range receiver.packets {
				bytes[packet.flow] += packet.bytes
			}
			want := map[uint16]int{1: 3000, 2: 3000}
			if policy == TXFIFO {
				want = map[uint16]int{1: 6000}
			}
			if !reflect.DeepEqual(bytes, want) {
				t.Fatalf("service = %v, want %v", bytes, want)
			}
		})
	}
}

func TestWFQReferenceBacklogOutlivesPhysicalQueue(t *testing.T) {
	e := engine.New(time.Second)
	dispatcher := NewEgressWithPolicy(e, 8_000, TXWFQ)
	output := dispatcher.AddOutput(egressLink(e, 10))
	receiver := &txReceiver{}
	submitTX(output, receiver, 1, 0, 10, NotCapable)
	submitTX(output, receiver, 2, 0, 20, NotCapable)
	scheduler := dispatcher.scheduler.(*wfqScheduler)
	runEgress(t, e, 15*time.Millisecond)
	scheduler.advanceClock()
	checkWFQClock(t, scheduler.clock, wfqTag{0, 7, 1 << 63})
	if output.queued() != 0 || len(scheduler.gps) != 2 {
		t.Fatalf("reference service followed physical departures: clock=%v active=%d queued=%d", scheduler.clock, len(scheduler.gps), output.queued())
	}
	runEgress(t, e, 25*time.Millisecond)
	scheduler.advanceClock()
	checkWFQClock(t, scheduler.clock, wfqBytes(15))
	if len(scheduler.gps) != 1 || len(scheduler.flows) != 1 {
		t.Fatalf("clock did not split at the first reference completion: %v", scheduler.clock)
	}
	runEgress(t, e, 40*time.Millisecond)
	scheduler.advanceClock()
	if scheduler.clock != wfqBytes(20) || len(scheduler.flows) != 0 {
		t.Fatalf("idle reference accumulated credit: %v", scheduler.clock)
	}
	submitTX(output, receiver, 1, 1, 1, NotCapable)
	if len(scheduler.gps) != 1 || scheduler.gps[0].finish != wfqBytes(21) {
		t.Fatal("an idle flow did not restart from current virtual time")
	}
}

func TestWFQEarlyFlowReentryPreservesReferenceFinish(t *testing.T) {
	e := engine.New(2 * time.Second)
	dispatcher := NewEgressWithPolicy(e, 8_000, TXWFQ)
	output := dispatcher.AddOutput(egressLink(e, 10))
	receiver := &txReceiver{}
	submitTX(output, receiver, 1, 0, 1000, NotCapable)
	submitTX(output, receiver, 2, 0, 1000, NotCapable)
	runEgress(t, e, time.Millisecond)
	submitTX(output, receiver, 1, 1, 1, NotCapable)
	scheduler := dispatcher.scheduler.(*wfqScheduler)
	for key, flow := range scheduler.flows {
		if key.client.SrcPort == 1 && flow.finish != wfqBytes(1001) {
			t.Fatalf("physical drain reset a still-active GPS flow: %v", flow.finish)
		}
	}
}

func TestWFQClockUsesOldRateBeforeTimelineEdit(t *testing.T) {
	e := engine.New(time.Second)
	dispatcher := NewEgressWithPolicy(e, 8_000, TXWFQ)
	output := dispatcher.AddOutput(egressLink(e, 10))
	receiver := &txReceiver{}
	submitTX(output, receiver, 1, 0, 10, NotCapable)
	submitTX(output, receiver, 2, 0, 20, NotCapable)
	runEgress(t, e, 5*time.Millisecond)
	dispatcher.PrepareForwardingConfig(16_000).Apply()
	scheduler := dispatcher.scheduler.(*wfqScheduler)
	checkWFQClock(t, scheduler.clock, wfqTag{0, 2, 1 << 63})
	if dispatcher.nextGrantAt != 10*time.Millisecond {
		t.Fatalf("edit retroactively changed old service or grant: clock=%v grant=%v", scheduler.clock, dispatcher.nextGrantAt)
	}
	runEgress(t, e, 15*time.Millisecond)
	scheduler.advanceClock()
	checkWFQClock(t, scheduler.clock, wfqBytes(15))
	if dispatcher.Stats().ForwardedPackets != 2 {
		t.Fatalf("edited reference rate = %v, forwarding=%+v", scheduler.clock, dispatcher.Stats())
	}
}

func TestWFQSkipsBusyOutputEvenWithAnEarlierFinish(t *testing.T) {
	e := engine.New(2 * time.Second)
	dispatcher := NewEgressWithPolicy(e, 8_000_000, TXWFQ)
	slow := dispatcher.AddOutput(NewLink(e, Config{BandwidthBitsPerSecond: 8_000, QueueCapacity: 20}, nil))
	fast := dispatcher.AddOutput(egressLink(e, 20))
	receiver := &txReceiver{}
	submitTX(slow, receiver, 1, 0, 1000, NotCapable)
	submitTX(slow, receiver, 1, 1, 1000, NotCapable)
	for i := range 10 {
		submitTX(fast, receiver, 2, uint64(i), 1000, NotCapable)
	}
	runEgress(t, e, 12*time.Millisecond)
	if len(receiver.packets) != 10 || dispatcher.Stats().ForwardedBytes != 11_000 {
		t.Fatalf("busy output blocked eligible later finishes: packets=%v stats=%+v", receiver.packets, dispatcher.Stats())
	}
	runEgress(t, e, 2*time.Second)
	if len(receiver.packets) != 12 || receiver.packets[10].seq != 0 || receiver.packets[11].seq != 1 {
		t.Fatalf("busy flow reordered: %v", receiver.packets)
	}
}

func TestWFQFinishTiesUseAdmissionSequence(t *testing.T) {
	for range 10 {
		e := engine.New(time.Second)
		dispatcher := NewEgressWithPolicy(e, 8_000_000, TXWFQ)
		output := dispatcher.AddOutput(egressLink(e, 10))
		receiver := &txReceiver{}
		output.Transmit(1, func() {})
		for _, flow := range []uint16{3, 1, 2} {
			submitTX(output, receiver, flow, 0, 1000, NotCapable)
		}
		runEgress(t, e, 4*time.Millisecond)
		var flows []uint16
		for _, packet := range receiver.packets {
			flows = append(flows, packet.flow)
		}
		if !reflect.DeepEqual(flows, []uint16{3, 1, 2}) {
			t.Fatalf("finish tie reordered: %v", flows)
		}
	}
}

func TestWFQLargeTagsKeepOneByteDifferences(t *testing.T) {
	e := engine.New(time.Second)
	dispatcher := NewEgressWithPolicy(e, math.MaxInt64, TXWFQ)
	output := dispatcher.AddOutput(NewLink(e, Config{BandwidthBitsPerSecond: math.MaxInt64, QueueCapacity: 2}, nil))
	receiver := &txReceiver{}
	output.Transmit(1, func() {})
	submitTX(output, receiver, 1, 0, 1<<53+1, NotCapable)
	submitTX(output, receiver, 2, 0, 1<<53, NotCapable)
	runEgress(t, e, 20*time.Millisecond)
	if len(receiver.packets) != 2 || receiver.packets[0].flow != 2 || receiver.packets[1].flow != 1 {
		t.Fatalf("large finish labels collapsed to an admission tie: %v", receiver.packets)
	}
	large := wfqBytes(math.MaxInt).add(wfqBytes(math.MaxInt)).add(wfqBytes(math.MaxInt))
	if large != (wfqTag{1, 1<<63 - 3, 0}) ||
		large.subtract(wfqBytes(math.MaxInt)).divide(2) != wfqBytes(math.MaxInt) {
		t.Fatalf("large byte arithmetic = %v", large)
	}
	if wfqService(time.Nanosecond, 1).divide(1<<25) == (wfqTag{}) {
		t.Fatal("sub-byte reference progress lost precision")
	}
}

func TestWFQCapacityAndECNRemainPerOutput(t *testing.T) {
	checkFairTXCapacityAndECN(t, TXWFQ)
	checkFairTXFlowOrderAcrossOutputs(t, TXWFQ)
}

func TestWFQZeroCapacityControlClassAndDirections(t *testing.T) {
	e := engine.New(time.Second)
	dispatcher := NewEgressWithPolicy(e, 8_000, TXWFQ)
	output := dispatcher.AddOutput(egressLink(e, 0))
	other := dispatcher.AddDirectedOutput(egressLink(e, 4), TXToClient)
	if !output.Transmit(1, func() {}) || output.Transmit(1, func() {}) {
		t.Fatal("zero capacity must accept only an immediate grant")
	}
	other.Transmit(1, func() {})
	other.Transmit(1, func() {})
	receiver := &txReceiver{}
	submitTX(other, receiver, 1, 0, 1, NotCapable)
	backend := dispatcher.AddDirectedOutput(egressLink(e, 1), TXToBackend)
	submitTX(backend, receiver, 1, 0, 1, NotCapable)
	scheduler := dispatcher.scheduler.(*wfqScheduler)
	controlClasses, tcpDirections := 0, 0
	for key, flow := range scheduler.flows {
		if key.control == other {
			controlClasses++
			if len(flow.queue)-flow.head != 2 {
				t.Fatal("keyless messages did not share one FIFO")
			}
		}
		if key.client.SrcPort == 1 {
			tcpDirections++
		}
	}
	if controlClasses != 1 || tcpDirections != 2 {
		t.Fatalf("flow classes = %d control, %d TCP directions", controlClasses, tcpDirections)
	}
	other.Retire()
	backend.Retire()
	if dispatcher.Stats().QueuedPackets != 0 {
		t.Fatal("retired outputs retained flow packets")
	}
	runEgress(t, e, 2*time.Millisecond)
	if !output.Transmit(0, func() {}) {
		t.Fatal("a zero-size control packet could not start after idle")
	}
}

func TestWFQRetirementKeepsUnrelatedReferenceBacklog(t *testing.T) {
	e := engine.New(time.Second)
	dispatcher := NewEgressWithPolicy(e, 8_000, TXWFQ)
	first := dispatcher.AddOutput(egressLink(e, 1))
	second := dispatcher.AddOutput(egressLink(e, 1))
	receiver := &txReceiver{}
	submitTX(first, receiver, 1, 0, 10, NotCapable)
	submitTX(second, receiver, 2, 0, 20, NotCapable)
	runEgress(t, e, 5*time.Millisecond)
	second.Retire()
	scheduler := dispatcher.scheduler.(*wfqScheduler)
	if len(scheduler.gps) != 1 || scheduler.gps[0].key.client.SrcPort != 1 {
		t.Fatal("retiring one queue erased unrelated packetized service debt")
	}
	runEgress(t, e, 10*time.Millisecond)
	scheduler.advanceClock()
	checkWFQClock(t, scheduler.clock, wfqTag{0, 7, 1 << 63})
	if dispatcher.Stats().QueuedPackets != 0 || dispatcher.Stats().ForwardedPackets != 1 {
		t.Fatal("retirement consumed a forwarding grant")
	}
}

func TestWFQRetirementPreservesForwardedFinishFromAnotherOutput(t *testing.T) {
	e := engine.New(time.Second)
	dispatcher := NewEgressWithPolicy(e, 8_000, TXWFQ)
	first := dispatcher.AddOutput(egressLink(e, 2))
	retiring := dispatcher.AddOutput(egressLink(e, 1))
	receiver := &txReceiver{}
	submitTX(first, receiver, 1, 0, 10, NotCapable)
	submitTX(retiring, receiver, 1, 1, 20, NotCapable)
	runEgress(t, e, 5*time.Millisecond)
	retiring.Retire()
	scheduler := dispatcher.scheduler.(*wfqScheduler)
	if len(scheduler.gps) != 1 || scheduler.gps[0].finish != wfqBytes(10) {
		t.Fatal("retirement forgot reference service owed by the forwarded packet")
	}
	if scheduler.outputs[retiring] != nil || len(scheduler.outputs) != 1 {
		t.Fatal("retirement retained an empty output after removing its heads")
	}
	submitTX(first, receiver, 2, 0, 4, NotCapable)
	submitTX(first, receiver, 1, 2, 1, NotCapable)
	var finishes = map[uint16]wfqTag{}
	for key, flow := range scheduler.flows {
		finishes[key.client.SrcPort] = flow.finish
	}
	checkWFQClock(t, finishes[2], wfqBytes(9))
	if finishes[1] != wfqBytes(11) {
		t.Fatalf("returning flow finish = %v, want 11", finishes[1])
	}
	runEgress(t, e, 16*time.Millisecond)
	var flows []uint16
	for _, packet := range receiver.packets {
		flows = append(flows, packet.flow)
	}
	if !reflect.DeepEqual(flows, []uint16{1, 2, 1}) {
		t.Fatalf("retired tail changed reference ordering: %v", flows)
	}
}

func TestWFQDequeueDropDoesNotAdvanceForwardedFinish(t *testing.T) {
	e := engine.New(time.Second)
	dispatcher := NewEgressWithPolicy(e, 8_000, TXWFQ)
	first := dispatcher.AddOutput(egressLink(e, 1))
	retiring := dispatcher.AddOutput(egressLink(e, 1))
	receiver := &txReceiver{}
	// Hold dispatch so the first selected head can take the AQM drop path.
	dispatcher.dispatching = true
	submitTX(first, receiver, 1, 0, 10, NotCapable)
	submitTX(retiring, receiver, 1, 1, 20, NotCapable)
	dispatcher.dispatching = false
	scheduler := dispatcher.scheduler.(*wfqScheduler)
	output, _ := scheduler.selectHead()
	scheduler.removeSelected(output, false)
	dispatcher.stats.QueuedPackets--
	if scheduler.selected != nil || dispatcher.Stats().ForwardedPackets != 0 ||
		dispatcher.nextGrantAt != 0 {
		t.Fatal("a dequeue drop consumed physical service or a forwarding grant")
	}
	retiring.Retire()
	if len(scheduler.gps) != 0 || len(scheduler.flows) != 0 {
		t.Fatal("a dropped head was retained as forwarded reference debt")
	}
}

// Dropping the only queued packet must not penalize that flow when it returns.
// After dropping A's 10 bytes, returning A(1 byte) precedes new B(4 bytes).
func TestWFQFinalDequeueDropReleasesUnsentReferenceDebt(t *testing.T) {
	e := engine.New(time.Second)
	dispatcher := NewEgressWithPolicy(e, 8_000, TXWFQ)
	output := dispatcher.AddOutput(egressLink(e, 4))
	receiver := &txReceiver{}
	dispatcher.dispatching = true
	submitTX(output, receiver, 1, 0, 10, NotCapable)
	dispatcher.dispatching = false
	scheduler := dispatcher.scheduler.(*wfqScheduler)
	selected, _ := scheduler.selectHead()
	scheduler.removeSelected(selected, false)
	dispatcher.stats.QueuedPackets--
	if len(scheduler.gps) != 0 || len(scheduler.flows) != 0 {
		t.Fatal("an unsent dropped tail retained reference backlog")
	}

	runEgress(t, e, 5*time.Millisecond)
	dispatcher.dispatching = true
	submitTX(output, receiver, 2, 0, 4, NotCapable)
	submitTX(output, receiver, 1, 1, 1, NotCapable)
	dispatcher.dispatching = false
	dispatcher.dispatch()
	runEgress(t, e, 12*time.Millisecond)
	if len(receiver.packets) != 2 || receiver.packets[0].flow != 1 || receiver.packets[1].flow != 2 {
		t.Fatalf("dropped reference debt changed reentry order: %v", receiver.packets)
	}
}

func TestWFQManyFlowsAtOneBackend(t *testing.T) {
	const flowCount = 50_000
	e := engine.New(time.Second)
	dispatcher := NewEgressWithPolicy(e, 8_000_000, TXWFQ)
	output := dispatcher.AddOutput(egressLink(e, flowCount+1))
	receiver := &txReceiver{}
	output.Transmit(1, func() {})
	for flow := 1; flow <= flowCount; flow++ {
		if !submitTX(output, receiver, uint16(flow), 0, 1000, NotCapable) {
			t.Fatalf("flow %d was rejected", flow)
		}
	}
	submitTX(output, receiver, flowCount+1, 0, 1, NotCapable)
	runEgress(t, e, 3*time.Microsecond)
	if len(receiver.packets) != 2 || receiver.packets[0].flow != flowCount+1 ||
		receiver.packets[1].flow != 1 {
		t.Fatalf("shared-output finishes were not updated after selection: %v", receiver.packets)
	}
	if output.Stats().QueuedPackets != flowCount-1 {
		t.Fatal("flow selection changed the shared waiting limit")
	}
}
