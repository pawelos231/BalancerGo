package links

import "container/list"

const drrQuantumBytes uint64 = 1500

type txFlow struct {
	flowFIFO[flowPacket]
	key     txFlowKey
	deficit uint64
	// One visit can send several packets; add its quantum only once.
	visitOpen bool
	element   *list.Element
}

// drrScheduler shares one byte round across all currently eligible flow heads.
// A busy physical output freezes its flows' credit until they become eligible.
type drrScheduler struct {
	flows     map[txFlowKey]*txFlow
	active    list.List
	cursor    *list.Element
	selected  *txFlow       // selectHead holds this flow until removeSelected releases its head.
	readiness *drrReadiness // Separate NICs cache eligible head counts by branch.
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
	wasEmpty := flow.empty()
	flow.push(flowPacket{packet: packet, output: output})
	output.flowQueued++
	if wasEmpty {
		s.addReadyHead(output)
	}
}

func (s *drrScheduler) markReady(output *Output) {
	if s.readiness != nil {
		s.readiness.refresh(output)
	}
}

func flowReady(flow *txFlow) bool {
	output := flow.queue[flow.head].output
	return output.ready()
}

func (s *drrScheduler) hasReady() bool {
	if s.readiness != nil {
		return s.readiness.eligible > 0
	}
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
	s.removeReadyHead(output)
	output.queueWait.account(output.egress.engine.Now(), output.queued())
	if forwarded {
		flow.deficit -= uint64(flow.queue[flow.head].packet.sizeBytes)
	}
	flow.pop()
	output.flowQueued--
	if flow.empty() {
		s.removeFlow(flow)
	} else {
		s.addReadyHead(flow.queue[flow.head].output)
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
		s.removeReadyHead(flow.queue[flow.head].output)
		flow.retain(func(packet flowPacket) bool { return packet.output != output })
		if flow.empty() {
			s.removeFlow(flow)
		} else {
			s.addReadyHead(flow.queue[flow.head].output)
		}
	}
	output.flowQueued = 0
}

func (s *drrScheduler) clear() {
	cache := s.readiness != nil
	*s = drrScheduler{}
	if cache {
		s.readiness = &drrReadiness{outputs: make(map[*Output]drrOutputReadiness)}
	}
}
