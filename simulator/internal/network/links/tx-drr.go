package links

import (
	"container/list"

	packetmodel "load-balancer/internal/network/packet"
)

// TXDirection separates the two directions of a TCP connection.
type TXDirection uint8

const (
	TXToBackend TXDirection = iota
	TXToClient
)

const drrQuantumBytes uint64 = 1500

type txFlowKey struct {
	client    packetmodel.ClientKey
	direction TXDirection
	control   *Output
}

type flowPacket struct {
	packet egressPacket
	output *Output
}

type txFlow struct {
	key     txFlowKey
	queue   []flowPacket
	head    int
	deficit uint64
	// One visit can send several packets; add its quantum only once.
	visitOpen bool
	element   *list.Element
}

// drrScheduler shares one byte round across all currently eligible flow heads.
// A busy physical output freezes its flows' credit until they become eligible.
type drrScheduler struct {
	flows    map[txFlowKey]*txFlow
	active   list.List
	cursor   *list.Element
	selected *txFlow // selectHead holds this flow until removeSelected releases its head.
}

func flowKey(output *Output, packet egressPacket) txFlowKey {
	key := txFlowKey{direction: output.direction}
	if packet.arrival.packet != nil && packet.arrival.packet.Key != nil {
		key.client = *packet.arrival.packet.Key
	} else {
		// Keyless probes and callback traffic share one stable class per output.
		key.control = output
	}
	return key
}

func (s *drrScheduler) allowsImmediate(output *Output, arrival packetArrival) bool {
	return s.flows[flowKey(output, egressPacket{arrival: arrival})] == nil
}

func (s *drrScheduler) enqueue(output *Output, packet egressPacket) {
	if s.flows == nil {
		s.flows = make(map[txFlowKey]*txFlow)
	}
	key := flowKey(output, packet)
	flow := s.flows[key]
	if flow == nil {
		flow = &txFlow{key: key}
		flow.element = s.active.PushBack(flow)
		s.flows[key] = flow
		if s.cursor == nil {
			s.cursor = flow.element
		}
	}
	flow.queue = append(flow.queue, flowPacket{packet: packet, output: output})
	output.flowQueued++
}

func (*drrScheduler) markReady(*Output) {}

func flowReady(flow *txFlow) bool {
	output := flow.queue[flow.head].output
	return !output.retired && output.link.Ready()
}

func (s *drrScheduler) hasReady() bool {
	for element := s.active.Front(); element != nil; element = element.Next() {
		if flowReady(element.Value.(*txFlow)) {
			return true
		}
	}
	return false
}

func (s *drrScheduler) advance() {
	s.cursor = s.cursor.Next()
	if s.cursor == nil {
		s.cursor = s.active.Front()
	}
}

func (s *drrScheduler) selectHead() (*Output, egressPacket) {
	for {
		rounds := ^uint64(0)
		for range s.active.Len() {
			flow := s.cursor.Value.(*txFlow)
			if !flowReady(flow) {
				s.advance()
				continue
			}
			if !flow.visitOpen {
				flow.deficit += drrQuantumBytes
				flow.visitOpen = true
			}
			head := flow.queue[flow.head]
			if uint64(head.packet.sizeBytes) <= flow.deficit {
				s.selected = flow
				return head.output, head.packet
			}
			flow.visitOpen = false
			missing := uint64(head.packet.sizeBytes) - flow.deficit
			rounds = min(rounds, (missing+drrQuantumBytes-1)/drrQuantumBytes)
			s.advance()
		}
		if rounds == ^uint64(0) {
			panic("network: DRR selection requires an eligible flow")
		}
		// Skip complete byte rounds instead of looping once per quantum for jumbo packets.
		if rounds > 1 {
			for element := s.active.Front(); element != nil; element = element.Next() {
				flow := element.Value.(*txFlow)
				if flowReady(flow) {
					flow.deficit += (rounds - 1) * drrQuantumBytes
				}
			}
		}
	}
}

func (s *drrScheduler) removeSelected(output *Output, forwarded bool) {
	flow := s.selected
	output.queueWait.account(output.egress.engine.Now(), output.queued())
	if forwarded {
		flow.deficit -= uint64(flow.queue[flow.head].packet.sizeBytes)
	}
	flow.queue[flow.head] = flowPacket{}
	flow.head++
	output.flowQueued--
	if flow.head == len(flow.queue) {
		s.removeFlow(flow)
	} else if flow.head >= 1024 && flow.head >= len(flow.queue)-flow.head {
		remaining := copy(flow.queue, flow.queue[flow.head:])
		clear(flow.queue[remaining:])
		flow.queue = flow.queue[:remaining]
		flow.head = 0
	}
	s.selected = nil
}

func (s *drrScheduler) removeFlow(flow *txFlow) {
	if s.cursor == flow.element {
		s.advance()
	}
	s.active.Remove(flow.element)
	if s.active.Len() == 0 {
		s.cursor = nil
	}
	delete(s.flows, flow.key)
}

func (s *drrScheduler) discard(output *Output) {
	for _, flow := range s.flows {
		waiting := flow.queue[flow.head:]
		kept := waiting[:0]
		for _, packet := range waiting {
			if packet.output != output {
				kept = append(kept, packet)
			}
		}
		clear(waiting[len(kept):])
		flow.queue = kept
		flow.head = 0
		if len(kept) == 0 {
			s.removeFlow(flow)
		}
	}
	output.flowQueued = 0
}

func (s *drrScheduler) clear() {
	*s = drrScheduler{}
}
