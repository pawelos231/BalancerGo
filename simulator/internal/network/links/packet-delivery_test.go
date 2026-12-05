package links

import (
	packetmodel "load-balancer/internal/network/packet"
	"math/rand"
	"reflect"
	"testing"
	"time"

	"load-balancer/engine"
	"load-balancer/internal/test-support/event-test"
)

type deliveryQueue interface {
	TransmitECN(int, ECNState, func(bool)) bool
	TransmitDelivery(int, ECNState, PacketDelivery) bool
	TransmitArrival(int, ECNState, ArrivalDelivery) bool
	Stats() Stats
}

type deliveryTestOwner struct{ key packetmodel.ClientKey }

func (owner *deliveryTestOwner) Key() packetmodel.ClientKey { return owner.key }

type deliveryReceipt struct {
	Packet packetmodel.Packet
	Owner  PacketOwner
	Marked bool
	At     time.Duration
	Stats  Stats
}

type deliveryTestReceiver struct {
	engine         *engine.Engine
	queue          deliveryQueue
	receipts       []deliveryReceipt
	packetPointers []*packetmodel.Packet
}

func (receiver *deliveryTestReceiver) DeliverPacket(packet *packetmodel.Packet, owner PacketOwner, marked bool) {
	receiver.receipts = append(receiver.receipts, deliveryReceipt{
		Packet: *packet, Owner: owner, Marked: marked,
		At: receiver.engine.Now(), Stats: receiver.queue.Stats(),
	})
	receiver.packetPointers = append(receiver.packetPointers, packet)
}

// The event receiver retains the same immutable data for an original and its copies.
type deliveryTestArrival struct {
	owner    PacketOwner
	receiver *deliveryTestReceiver
	packet   *packetmodel.Packet
}

func (arrival *deliveryTestArrival) HandleArrival(kind ArrivalEventKind, marked bool) {
	if kind != 7 {
		panic("unexpected test arrival kind")
	}
	arrival.receiver.DeliverPacket(arrival.packet, arrival.owner, marked)
}

type deliveryCountingSource struct {
	rand.Source
	draws int
}

func (source *deliveryCountingSource) Int63() int64 {
	source.draws++
	return source.Source.Int63()
}

type deliverySnapshot struct {
	Owner      Stats
	Physical   Stats
	Ingress    Stats
	Forwarding ForwardingStats
	Executed   uint64
	Pending    int
	Draws      [5]int
}

type deliveryScenarioResult struct {
	Admissions []bool
	Receipts   []deliveryReceipt
	Snapshots  []deliverySnapshot
}

// Callbacks, packets and control events must consume the same random streams and events.
func TestPacketAndEventDeliveriesMatchCallbacks(t *testing.T) {
	owner := &deliveryTestOwner{key: packetmodel.ClientKey{SrcIP: packetmodel.MustParseIPv4("192.0.2.1"), SrcPort: 17}}
	for _, kind := range []string{"link", "input", "output"} {
		t.Run(kind, func(t *testing.T) {
			callbacks := runDeliveryScenario(t, kind, "callback", owner)
			if len(callbacks.Receipts) == 0 {
				t.Fatal("scenario did not exercise arrivals")
			}
			for _, mode := range []string{"packet", "event"} {
				deliveries := runDeliveryScenario(t, kind, mode, owner)
				if !reflect.DeepEqual(deliveries, callbacks) {
					t.Fatalf("%s delivery changed outcomes:\ndeliveries=%+v\ncallbacks=%+v", mode, deliveries, callbacks)
				}
			}
		})
	}
}

func runDeliveryScenario(t *testing.T, kind, mode string, owner PacketOwner) deliveryScenarioResult {
	t.Helper()
	e := engine.New(30 * time.Millisecond)
	loss := &deliveryCountingSource{Source: rand.NewSource(31)}
	congestion := &deliveryCountingSource{Source: rand.NewSource(47)}
	duplication := &deliveryCountingSource{Source: rand.NewSource(53)}
	config := Config{
		BandwidthBitsPerSecond: 8_000, QueueCapacity: 3,
		PacketTravelTimeProfile: 1, LossRate: 0.2,
		QueuePolicy: QueueThreshold, CongestionThresholdPercent: 25, CongestionSignalProbability: 0.45,
		Duplication: DuplicationConfig{Probability: 0.65, DelayProfile: 5},
	}
	link := NewLink(e, config, rand.New(loss))
	link.SetCongestionRNG(rand.New(congestion))
	travelDraws, delayDraws := 0, 0
	link.ConfigureRandomness(RandomBindings{
		SampleTravelTime: func() time.Duration {
			travelDraws++
			return time.Duration(travelDraws%3) * time.Millisecond
		},
		DuplicationRNG: rand.New(duplication),
		SampleDuplicationDelay: func() time.Duration {
			delayDraws++
			return time.Duration(delayDraws%3) * 700 * time.Microsecond
		},
	})
	queue, ingress, egress := makeDeliveryQueue(e, link, kind)
	receiver := &deliveryTestReceiver{engine: e, queue: queue}
	var result deliveryScenarioResult
	transmit := func(sequence uint64, state ECNState) {
		ownerKey := owner.Key()
		packet := &packetmodel.Packet{Key: &ownerKey, Seq: sequence, Size: 1, ECN: packetmodel.ECN{Codepoint: packetmodel.ECT0}}
		var accepted bool
		switch mode {
		case "packet":
			accepted = queue.TransmitDelivery(1, state, PacketDelivery{Packet: packet, Receiver: receiver, Owner: owner})
		case "event":
			context := &deliveryTestArrival{receiver: receiver, packet: packet, owner: owner}
			accepted = queue.TransmitArrival(1, state, ArrivalDelivery{Receiver: context, Kind: 7})
		default:
			accepted = queue.TransmitECN(1, state, func(marked bool) { receiver.DeliverPacket(packet, owner, marked) })
		}
		result.Admissions = append(result.Admissions, accepted)
	}
	for index, state := range []ECNState{Capable, Capable, AlreadyMarked, NotCapable, Capable, NotCapable} {
		transmit(uint64(index), state)
	}
	config.QueueCapacity = 1
	config.BandwidthBitsPerSecond = 16_000
	update := link.PrepareConfig(config, nil)
	eventtest.ConfigurationAt(e, 1500*time.Microsecond, update.Apply)
	eventtest.At(e, 4*time.Millisecond, func() { transmit(9, AlreadyMarked) })
	for _, until := range []time.Duration{0, 2 * time.Millisecond, e.EndTime()} {
		runLinkUntil(t, e, until)
		snapshot := deliverySnapshot{
			Owner: queue.Stats(), Physical: link.Stats(), Executed: e.EventsExecuted(), Pending: e.Pending(),
			Draws: [5]int{loss.draws, congestion.draws, duplication.draws, travelDraws, delayDraws},
		}
		if ingress != nil {
			snapshot.Ingress = ingress.Stats()
		}
		if egress != nil {
			snapshot.Forwarding = egress.Stats()
		}
		result.Snapshots = append(result.Snapshots, snapshot)
	}
	result.Receipts = receiver.receipts
	return result
}

// Reject an empty receiver or reserved TCP kind before changing any queue counters.
func TestEventDeliveryValidationDoesNotAdmitTraffic(t *testing.T) {
	for _, kind := range []string{"link", "input", "output"} {
		t.Run(kind, func(t *testing.T) {
			e := engine.New(time.Millisecond)
			link := NewLink(e, Config{BandwidthBitsPerSecond: 8_000, QueueCapacity: 1}, nil)
			queue, _, _ := makeDeliveryQueue(e, link, kind)
			receiver := &deliveryTestArrival{}

			invalid := []ArrivalDelivery{
				{Kind: 7},
				{Receiver: receiver},
			}
			for _, delivery := range invalid {
				expectLinkPanic(t, func() { queue.TransmitArrival(1, NotCapable, delivery) })
			}

			if queue.Stats().OfferedPackets != 0 || e.Pending() != 0 {
				t.Fatal("invalid event delivery changed queue counters or scheduled work")
			}
		})
	}
}

func makeDeliveryQueue(e *engine.Engine, link *Link, kind string) (deliveryQueue, *Ingress, *Egress) {
	switch kind {
	case "input":
		ingress := NewIngress(link)
		return ingress.AddInput(), ingress, nil
	case "output":
		egress := NewEgress(e, 6_000)
		return egress.AddOutput(link), nil, egress
	default:
		return link, nil, nil
	}
}

// A CE decision for the original must not alter the delayed copy's codepoint.
func TestPacketDeliveryDuplicateUsesOriginalECNState(t *testing.T) {
	for _, kind := range []string{"link", "input", "output"} {
		t.Run(kind, func(t *testing.T) {
			e := engine.New(15 * time.Millisecond)
			config := Config{
				BandwidthBitsPerSecond: 8_000, QueueCapacity: 1,
				QueuePolicy: QueueThreshold, CongestionSignalProbability: 1,
			}
			link := NewLink(e, config, nil)
			queue, _, _ := makeDeliveryQueue(e, link, kind)
			queue.TransmitECN(3, NotCapable, func(bool) {})
			config.Duplication = DuplicationConfig{Probability: 1, Delay: 8 * time.Millisecond}
			link.PrepareConfig(config, nil).Apply()
			link.ConfigureRandomness(RandomBindings{})
			owner := &deliveryTestOwner{key: packetmodel.ClientKey{SrcIP: packetmodel.MustParseIPv4("192.0.2.2")}}
			ownerKey2 := owner.Key()
			packet := &packetmodel.Packet{Key: &ownerKey2, Seq: 11, ECN: packetmodel.ECN{Codepoint: packetmodel.ECT0}}
			receiver := &deliveryTestReceiver{engine: e, queue: queue}
			if !queue.TransmitDelivery(1, Capable, PacketDelivery{Packet: packet, Receiver: receiver, Owner: owner}) {
				t.Fatal("original should enter the waiting FIFO")
			}
			runLinkUntil(t, e, e.EndTime())
			if len(receiver.receipts) != 2 || !receiver.receipts[0].Marked || receiver.receipts[1].Marked {
				t.Fatalf("original and copy marks = %+v", receiver.receipts)
			}
			for index, receipt := range receiver.receipts {
				if receiver.packetPointers[index] != packet || receipt.Owner != owner || !reflect.DeepEqual(receipt.Packet, *packet) {
					t.Fatalf("delivery changed the original packet or owner: %+v", receipt)
				}
			}
			if stats := queue.Stats(); stats.DuplicatedPackets != 1 || stats.DeliveredPackets != 3 || stats.ECNMarkedPackets != 1 {
				t.Fatalf("copy bypassed ordinary accounting: %+v", stats)
			}
		})
	}
}

func TestSojournMarkPreservesTypedDeliveryPacketAndOwner(t *testing.T) {
	for _, kind := range []string{"link", "input", "output"} {
		t.Run(kind, func(t *testing.T) {
			e := engine.New(20 * time.Millisecond)
			link := NewLink(e, Config{BandwidthBitsPerSecond: 8_000, QueueCapacity: 1,
				QueuePolicy: QueueSojournThreshold, CongestionSojournThreshold: time.Millisecond, CongestionSignalProbability: 1}, nil)
			queue, _, _ := makeDeliveryQueue(e, link, kind)
			queue.TransmitECN(3, NotCapable, func(bool) {})
			owner := &deliveryTestOwner{}
			packet := &packetmodel.Packet{Seq: 11, ECN: packetmodel.ECN{Codepoint: packetmodel.ECT1}}
			receiver := &deliveryTestReceiver{engine: e, queue: queue}
			queue.TransmitDelivery(1, Capable, PacketDelivery{Packet: packet, Receiver: receiver, Owner: owner})
			runLinkUntil(t, e, e.EndTime())
			if len(receiver.receipts) != 1 || !receiver.receipts[0].Marked || receiver.packetPointers[0] != packet ||
				receiver.receipts[0].Owner != owner || packet.ECN.Codepoint != packetmodel.ECT1 {
				t.Fatalf("dequeue mark changed typed delivery identity or packet: %+v", receiver.receipts)
			}
		})
	}
}

func TestPacketDeliverySurvivesQueueCompactionAndReuse(t *testing.T) {
	const initialPackets = 2050
	for _, kind := range []string{"link", "input", "output"} {
		t.Run(kind, func(t *testing.T) {
			e := engine.New(30 * time.Microsecond)
			link := NewLink(e, Config{
				BandwidthBitsPerSecond: 8_000_000_000,
				PacketTravelTime:       10 * time.Microsecond,
				QueueCapacity:          initialPackets,
			}, nil)
			var queue deliveryQueue = link
			switch kind {
			case "input":
				queue = NewIngress(link).AddInput()
			case "output":
				queue = NewEgress(e, 8_000_000_000).AddOutput(link)
			}
			receiver := &deliveryTestReceiver{engine: e, queue: queue}
			packets := make([]*packetmodel.Packet, initialPackets+2)
			transmit := func(index int) {
				packets[index] = &packetmodel.Packet{Seq: uint64(index), Size: 1}
				if !queue.TransmitDelivery(1, NotCapable, PacketDelivery{Packet: packets[index], Receiver: receiver}) {
					t.Fatalf("packet %d was rejected", index)
				}
			}
			for index := range initialPackets {
				transmit(index)
			}

			// The consumed prefix compacts before any packet can arrive.
			runLinkUntil(t, e, 1025*time.Nanosecond)
			assertDeliveryQueueReleased(t, queue, 1024)
			runLinkUntil(t, e, initialPackets*time.Nanosecond)
			assertDeliveryQueueReleased(t, queue, 0)
			for index := initialPackets; index < len(packets); index++ {
				transmit(index)
			}
			runLinkUntil(t, e, time.Duration(len(packets))*time.Nanosecond)
			assertDeliveryQueueReleased(t, queue, 0)
			if len(receiver.receipts) != 0 || link.Stats().TravellingPackets != len(packets) {
				t.Fatalf(
					"expected every packet in flight before arrivals: receipts=%d stats=%+v",
					len(receiver.receipts), link.Stats(),
				)
			}
			if !reflect.DeepEqual(link.activeTransmission, linkPacket{}) {
				t.Fatal("completed transmission retained packet references")
			}

			runLinkUntil(t, e, e.EndTime())
			if len(receiver.receipts) != len(packets) {
				t.Fatalf("received %d packets, want %d", len(receiver.receipts), len(packets))
			}
			for index, packet := range packets {
				if receiver.packetPointers[index] != packet || receiver.receipts[index].Packet.Seq != packet.Seq {
					t.Fatalf("packet %d changed across queue compaction or reuse", index)
				}
			}
			if pendingLinkArrivals(link) != 0 || e.Pending() != 0 {
				t.Fatal("completed arrivals retained pending delivery events")
			}
		})
	}
}

func assertDeliveryQueueReleased(t *testing.T, queue deliveryQueue, livePackets int) {
	t.Helper()
	var head int
	var slots []packetArrival
	switch queue := queue.(type) {
	case *Link:
		head = queue.queueHead
		for _, packet := range queue.queue[:cap(queue.queue)] {
			slots = append(slots, packet.arrival)
		}
	case *Input:
		head = queue.queueHead
		for _, packet := range queue.queue[:cap(queue.queue)] {
			slots = append(slots, packet.arrival)
		}
	case *Output:
		head = queue.queueHead
		for _, packet := range queue.queue[:cap(queue.queue)] {
			slots = append(slots, packet.arrival)
		}
	}
	if head != 0 || queue.Stats().QueuedPackets != livePackets {
		t.Fatalf(
			"queue after compaction or reuse: head=%d queued=%d, want head=0 queued=%d",
			head, queue.Stats().QueuedPackets, livePackets,
		)
	}
	for index := livePackets; index < len(slots); index++ {
		if !reflect.DeepEqual(slots[index], packetArrival{}) {
			t.Fatalf("consumed slot %d retained packet or target references", index)
		}
	}
}

func TestPacketDeliveryRejectsNilPacket(t *testing.T) {
	for _, kind := range []string{"link", "input", "output"} {
		t.Run(kind, func(t *testing.T) {
			e := engine.New(time.Second)
			link := NewLink(e, Config{BandwidthBitsPerSecond: 8_000}, nil)
			queue, _, _ := makeDeliveryQueue(e, link, kind)
			receiver := &deliveryTestReceiver{engine: e, queue: queue}
			defer func() {
				if recover() == nil {
					t.Fatal("nil packet delivery did not panic")
				}
				if queue.Stats().OfferedPackets != 0 || e.Pending() != 0 {
					t.Fatal("invalid delivery changed queue accounting or scheduled events")
				}
			}()
			queue.TransmitDelivery(1, NotCapable, PacketDelivery{Receiver: receiver})
		})
	}
}

func TestPacketDeliverySamplerSeesHeadAndCanGrowManagedQueue(t *testing.T) {
	const nestedPackets = 64
	for _, kind := range []string{"input", "output"} {
		t.Run(kind, func(t *testing.T) {
			e := engine.New(100 * time.Millisecond)
			link := NewLink(e, Config{
				BandwidthBitsPerSecond: 8_000, QueueCapacity: nestedPackets + 1,
				PacketTravelTimeProfile: 1,
			}, nil)
			var queue deliveryQueue
			if kind == "input" {
				queue = NewIngress(link).AddInput()
			} else {
				queue = NewEgress(e, 8_000).AddOutput(link)
			}
			owner := &deliveryTestOwner{key: packetmodel.ClientKey{SrcPort: 1}}
			receiver := &deliveryTestReceiver{engine: e, queue: queue}
			packets := make([]packetmodel.Packet, nestedPackets+1)
			for index := range packets {
				packets[index].Seq = uint64(index)
			}
			samples := 0
			link.ConfigureRandomness(RandomBindings{SampleTravelTime: func() time.Duration {
				samples++
				if samples != 1 {
					return time.Microsecond
				}
				if link.Ready() || queue.Stats().QueuedPackets != 1 {
					t.Fatal("start sampler must see a busy link and the queued head")
				}
				var head packetArrival
				switch queue := queue.(type) {
				case *Input:
					head = queue.queue[queue.queueHead].arrival
				case *Output:
					head = queue.queue[queue.queueHead].arrival
				}
				if head.packet != &packets[0] || head.target.owner != owner || !head.target.marked {
					t.Fatal("sampler observed a changed head packet, owner or mark")
				}
				// Appending during start replaces the queue's original backing array.
				for index := 1; index < len(packets); index++ {
					if !queue.TransmitDelivery(1, Capable, PacketDelivery{Packet: &packets[index], Receiver: receiver}) {
						t.Fatalf("reentrant packet %d was rejected", index)
					}
				}
				return time.Microsecond
			}})
			if !queue.TransmitDelivery(1, AlreadyMarked, PacketDelivery{Packet: &packets[0], Receiver: receiver, Owner: owner}) {
				t.Fatal("initial packet was rejected")
			}
			runLinkUntil(t, e, e.EndTime())
			if samples != len(packets) || len(receiver.receipts) != len(packets) {
				t.Fatalf("samples=%d receipts=%d, want %d each", samples, len(receiver.receipts), len(packets))
			}
			for index, receipt := range receiver.receipts {
				if receiver.packetPointers[index] != &packets[index] || receipt.Marked != (index == 0) ||
					(index == 0 && receipt.Owner != owner) || (index > 0 && receipt.Owner != nil) {
					t.Fatalf("delivery %d changed after sampler reentry: %+v", index, receipt)
				}
			}
		})
	}
}
