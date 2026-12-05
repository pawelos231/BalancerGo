package links

import (
	"math"
	"reflect"
	"testing"
	"time"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
)

type txRecord struct {
	flow   uint16
	seq    uint64
	bytes  int
	marked bool
}

type txReceiver struct{ packets []txRecord }

func (r *txReceiver) DeliverPacket(packet *packetmodel.Packet, _ PacketOwner, marked bool) {
	r.packets = append(r.packets, txRecord{packet.Key.SrcPort, packet.Seq, packet.Size, marked})
}

func submitTX(output *Output, receiver *txReceiver, flow uint16, sequence uint64, size int, state ECNState) bool {
	packet := &packetmodel.Packet{
		Key: &packetmodel.ClientKey{SrcPort: flow, Protocol: packetmodel.TCP},
		Seq: sequence, Size: size,
	}
	return output.TransmitDelivery(size, state, PacketDelivery{Receiver: receiver, Packet: packet})
}

func TestDRRByteFairnessAcrossOutputs(t *testing.T) {
	for _, separate := range []bool{false, true} {
		name := "same-output"
		if separate {
			name = "different-outputs"
		}
		t.Run(name, func(t *testing.T) { checkDRRByteFairness(t, separate) })
	}
}

func checkDRRByteFairness(t *testing.T, separate bool) {
	e := engine.New(time.Second)
	dispatcher := NewEgressWithPolicy(e, 8_000_000, TXDRR)
	output := dispatcher.AddOutput(egressLink(e, 100))
	second := output
	if separate {
		second = dispatcher.AddOutput(egressLink(e, 100))
	}
	receiver := &txReceiver{}
	output.Transmit(1, func() {})
	for i := range 12 {
		if !submitTX(output, receiver, 1, uint64(i), 1000, NotCapable) {
			t.Fatal("flow 1 was rejected")
		}
	}
	for i := range 24 {
		if !submitTX(second, receiver, 2, uint64(i), 500, NotCapable) {
			t.Fatal("flow 2 was rejected")
		}
	}
	runEgress(t, e, 6*time.Millisecond)
	wantFlows := []uint16{1, 2, 2, 2, 1, 1, 2, 2, 2}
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
	if !reflect.DeepEqual(flows, wantFlows) || bytes[1] != 3000 || bytes[2] != 3000 {
		t.Fatalf("service = %v, bytes = %v", flows, bytes)
	}
	if stats := dispatcher.Stats(); stats.QueuedPackets != 27 || stats.ForwardedPackets != 10 {
		t.Fatalf("output = %+v", stats)
	}
}

func TestDRRSharedBudgetAndBusyOutputEligibility(t *testing.T) {
	e := engine.New(2 * time.Second)
	dispatcher := NewEgressWithPolicy(e, 8_000_000, TXDRR)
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
		t.Fatalf("busy output blocked eligible traffic: packets=%v stats=%+v", receiver.packets, dispatcher.Stats())
	}
	scheduler := dispatcher.scheduler.(*drrScheduler)
	for key, flow := range scheduler.flows {
		if key.client.SrcPort == 1 && flow.deficit != 0 {
			t.Fatalf("busy flow accumulated credit: %d", flow.deficit)
		}
	}
	if stats := dispatcher.Stats(); stats.BudgetWait != 10*time.Millisecond-9*time.Microsecond || stats.BudgetBlocked {
		t.Fatalf("shared budget = %+v", stats)
	}
	runEgress(t, e, 2*time.Second)
	if len(receiver.packets) != 12 || receiver.packets[10].seq != 0 || receiver.packets[11].seq != 1 {
		t.Fatalf("slow flow order = %v", receiver.packets)
	}
}

func TestDRRFlowIdentityDirectionsAndEmptyReentry(t *testing.T) {
	e := engine.New(time.Second)
	dispatcher := NewEgressWithPolicy(e, 8_000_000, TXDRR)
	backend := dispatcher.AddDirectedOutput(egressLink(e, 10), TXToBackend)
	client := dispatcher.AddDirectedOutput(egressLink(e, 10), TXToClient)
	receiver := &txReceiver{}
	backend.Transmit(1, func() {})
	submitTX(backend, receiver, 1, 0, 500, NotCapable)
	submitTX(client, receiver, 1, 1, 500, NotCapable)
	scheduler := dispatcher.scheduler.(*drrScheduler)
	if len(scheduler.flows) != 2 {
		t.Fatalf("directions merged: %d queues", len(scheduler.flows))
	}
	runEgress(t, e, 2*time.Millisecond)
	if len(scheduler.flows) != 0 || scheduler.cursor != nil {
		t.Fatal("drained flows retained scheduling credit")
	}
	submitTX(backend, receiver, 1, 2, 500, NotCapable)
	if len(scheduler.flows) != 0 {
		t.Fatal("reentered flow did not drain")
	}
	runEgress(t, e, 3*time.Millisecond)
	if len(receiver.packets) != 3 {
		t.Fatalf("reentry lost packets: %v", receiver.packets)
	}
}

func TestDRRCapacityAndECNRemainPerOutput(t *testing.T) {
	checkFairTXCapacityAndECN(t, TXDRR)
}

func checkFairTXCapacityAndECN(t *testing.T, policy TXPolicy) {
	e := engine.New(time.Second)
	dispatcher := NewEgressWithPolicy(e, 8_000, policy)
	output := dispatcher.AddOutput(NewLink(e, Config{
		BandwidthBitsPerSecond: 8_000_000_000, QueueCapacity: 2,
		QueuePolicy: QueueThreshold, CongestionThresholdPercent: 50, CongestionSignalProbability: 1,
	}, nil))
	receiver := &txReceiver{}
	if !submitTX(output, receiver, 1, 0, 1, Capable) ||
		!submitTX(output, receiver, 1, 1, 1, Capable) ||
		submitTX(output, receiver, 2, 0, 1, NotCapable) ||
		!submitTX(output, receiver, 3, 0, 1, AlreadyMarked) ||
		submitTX(output, receiver, 4, 0, 1, Capable) {
		t.Fatal("flow queues changed shared output admission")
	}
	stats := output.Stats()
	if stats.QueuedPackets != 2 || stats.QueueDroppedPackets != 2 ||
		stats.ECNMarkedPackets != 1 || stats.CongestionDroppedPackets != 1 {
		t.Fatalf("admission = %+v", stats)
	}
	runEgress(t, e, 4*time.Millisecond)
	if len(receiver.packets) != 3 || receiver.packets[0].marked ||
		!receiver.packets[1].marked || !receiver.packets[2].marked {
		t.Fatalf("CE state = %v", receiver.packets)
	}
}

func TestDRRZeroCapacityAndStableControlClass(t *testing.T) {
	e := engine.New(time.Second)
	dispatcher := NewEgressWithPolicy(e, 8_000, TXDRR)
	output := dispatcher.AddOutput(egressLink(e, 0))
	other := dispatcher.AddOutput(egressLink(e, 2))
	if !output.Transmit(1, func() {}) || output.Transmit(1, func() {}) {
		t.Fatal("zero capacity must accept only an immediate grant")
	}
	other.Transmit(1, func() {})
	other.Transmit(1, func() {})
	scheduler := dispatcher.scheduler.(*drrScheduler)
	if len(scheduler.flows) != 1 {
		t.Fatalf("keyless traffic split into %d classes", len(scheduler.flows))
	}
	other.Retire()
	if dispatcher.Stats().QueuedPackets != 0 || len(scheduler.flows) != 0 {
		t.Fatal("retired output retained flow work")
	}
	runEgress(t, e, 2*time.Millisecond)
	if !output.Transmit(1, func() {}) {
		t.Fatal("zero-capacity output did not resume")
	}
}

func TestDRRFlowOrderAcrossOutputsCannotBypassZeroCapacity(t *testing.T) {
	checkFairTXFlowOrderAcrossOutputs(t, TXDRR)
}

func checkFairTXFlowOrderAcrossOutputs(t *testing.T, policy TXPolicy) {
	e := engine.New(time.Second)
	dispatcher := NewEgressWithPolicy(e, 8_000_000, policy)
	busy := dispatcher.AddOutput(NewLink(e, Config{BandwidthBitsPerSecond: 8_000, QueueCapacity: 2}, nil))
	unbuffered := dispatcher.AddOutput(egressLink(e, 0))
	receiver := &txReceiver{}
	submitTX(busy, receiver, 1, 0, 1000, NotCapable)
	submitTX(busy, receiver, 1, 1, 1000, NotCapable)
	runEgress(t, e, 2*time.Millisecond)
	if submitTX(unbuffered, receiver, 1, 2, 1000, NotCapable) {
		t.Fatal("an idle output bypassed an older packet of the same flow")
	}
	if !submitTX(unbuffered, receiver, 2, 0, 1000, NotCapable) {
		t.Fatal("an unrelated flow could not use the free output")
	}
}

func TestDRRLargePacketSkipsVirtualRounds(t *testing.T) {
	e := engine.New(time.Second)
	dispatcher := NewEgressWithPolicy(e, math.MaxInt64, TXDRR)
	output := dispatcher.AddOutput(NewLink(e, Config{BandwidthBitsPerSecond: math.MaxInt64}, nil))
	if !output.Transmit(math.MaxInt, func() {}) || dispatcher.Stats().ForwardedPackets != 1 {
		t.Fatal("large packet did not receive a grant")
	}
}

func TestTXPolicyDefaultsAndValidation(t *testing.T) {
	for _, policy := range []TXPolicy{"", "default", TXFIFO} {
		if stats := NewEgressWithPolicy(engine.New(time.Second), 1, policy).Stats(); stats.Policy != TXFIFO {
			t.Fatalf("effective policy = %q", stats.Policy)
		}
	}
	expectEgressPanic(t, func() { NewEgressWithPolicy(engine.New(time.Second), 1, "unknown") })
}
