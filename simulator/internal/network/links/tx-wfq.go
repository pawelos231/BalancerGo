package links

import (
	"container/heap"
	"time"
)

type wfqPacket struct {
	flowPacket
	finish wfqTag
}

type wfqFlow struct {
	flowFIFO[wfqPacket]
	key           txFlowKey
	finish        wfqTag
	lastForwarded wfqTag
	order         uint64
	gpsIndex      int
	headIndex     int
	headOutput    *wfqOutput
}

// WFQ orders packet finishes in an equal-weight GPS reference server.
// Physical outputs constrain actual eligibility, independently of that reference.
type wfqScheduler struct {
	egress   *Egress
	flows    map[txFlowKey]*wfqFlow
	outputs  map[*Output]*wfqOutput
	ready    wfqReadyOutputs
	gps      gpsFlows
	clock    wfqTag
	clockAt  time.Duration
	selected *wfqFlow
}

func (s *wfqScheduler) allowsImmediate(output *Output, arrival packetArrival) bool {
	flow := s.flows[flowKey(output, egressPacket{arrival: arrival})]
	return flow == nil || flow.empty()
}

func (s *wfqScheduler) enqueue(output *Output, packet egressPacket) {
	s.advanceClock()
	if s.flows == nil {
		s.flows = make(map[txFlowKey]*wfqFlow)
	}
	key := flowKey(output, packet)
	flow := s.flows[key]
	if flow == nil {
		flow = &wfqFlow{key: key, order: packet.sequence, gpsIndex: -1, headIndex: -1}
		s.flows[key] = flow
	}
	start := flow.finish
	if start.less(s.clock) {
		start = s.clock
	}
	flow.finish = start.add(wfqBytes(packet.sizeBytes))
	wasEmpty := flow.empty()
	flow.push(wfqPacket{flowPacket: flowPacket{packet: packet, output: output}, finish: flow.finish})
	output.flowQueued++
	if wasEmpty {
		s.registerHead(flow)
	}
	if flow.gpsIndex >= 0 {
		heap.Fix(&s.gps, flow.gpsIndex)
	} else if s.clock.less(flow.finish) {
		heap.Push(&s.gps, flow)
	}
}

func (s *wfqScheduler) markReady(output *Output) {
	s.advanceClock()
	s.refreshReadyOutput(s.outputs[output])
}

func (s *wfqScheduler) hasReady() bool { return len(s.ready) > 0 }

// Pick the earliest finish among ready outputs; packet admission breaks ties.
// Each output contributes only its best flow head, even with many queued flows.
func (s *wfqScheduler) selectHead() (*Output, egressPacket) {
	s.advanceClock()
	if len(s.ready) == 0 {
		panic("network: WFQ selection requires an eligible flow")
	}
	output := heap.Pop(&s.ready).(*wfqOutput)
	s.selected = output.heads[0]
	head := s.selected.queue[s.selected.head]
	return head.output, head.packet
}

func (s *wfqScheduler) removeSelected(output *Output, forwarded bool) {
	flow := s.selected
	output.queueWait.account(s.egress.engine.Now(), output.queued())
	if forwarded {
		flow.lastForwarded = flow.queue[flow.head].finish
	}
	s.unregisterHead(flow)
	flow.pop()
	output.flowQueued--
	if !flow.empty() {
		s.registerHead(flow)
	}
	if !forwarded && flow.empty() {
		// A dropped tail owes no future service; earlier forwarded packets still do.
		flow.finish = flow.lastForwarded
		s.refreshReferenceTail(flow)
	}
	// An empty packet FIFO can still owe service in the GPS reference.
	if flow.empty() && flow.gpsIndex < 0 {
		delete(s.flows, flow.key)
	}
	s.selected = nil
}

// Integrate reference service at the current shared rate. Two active flows each
// advance at half the byte rate; after one finishes, the other gets the full rate.
func (s *wfqScheduler) advanceClock() {
	now := s.egress.engine.Now()
	service := wfqService(now-s.clockAt, s.egress.forwardingBitsPerSecond)
	s.clockAt = now
	for len(s.gps) > 0 && service != (wfqTag{}) {
		count := uint64(len(s.gps)) // Every flow has TX weight 1 in this version.
		next := s.clock.add(service.divide(count))
		finish := s.gps[0].finish
		if next.less(finish) {
			s.clock = next
			return
		}
		service = service.subtract(finish.subtract(s.clock).multiply(count))
		s.clock = finish
		// Split at reference completions before distributing the remaining service.
		for len(s.gps) > 0 && !s.clock.less(s.gps[0].finish) {
			flow := heap.Pop(&s.gps).(*wfqFlow)
			if flow.empty() {
				delete(s.flows, flow.key)
			}
		}
	}
}

func (s *wfqScheduler) discard(output *Output) {
	s.advanceClock()
	for _, flow := range s.flows {
		if flow.empty() {
			continue
		}
		affected := false
		for _, packet := range flow.queue[flow.head:] {
			if packet.output == output {
				affected = true
				break
			}
		}
		if !affected {
			continue
		}
		s.unregisterHead(flow)
		flow.retain(func(packet wfqPacket) bool { return packet.output != output })
		flow.finish = flow.lastForwarded
		if !flow.empty() {
			tail := flow.queue[len(flow.queue)-1].finish
			if flow.finish.less(tail) {
				flow.finish = tail
			}
			s.registerHead(flow)
		}
		s.refreshReferenceTail(flow)
		if flow.empty() && flow.gpsIndex < 0 {
			delete(s.flows, flow.key)
		}
	}
	// No head still targets this output; reference-only flows own their own debt.
	delete(s.outputs, output)
	output.flowQueued = 0
}

// Replacing a tail can shorten its reference backlog without erasing prior service.
func (s *wfqScheduler) refreshReferenceTail(flow *wfqFlow) {
	if flow.gpsIndex < 0 {
		return
	}
	if s.clock.less(flow.finish) {
		heap.Fix(&s.gps, flow.gpsIndex)
	} else {
		heap.Remove(&s.gps, flow.gpsIndex)
	}
}

func (s *wfqScheduler) clear() {
	*s = wfqScheduler{egress: s.egress, clockAt: s.egress.engine.Now()}
}

// gpsFlows tracks reference backlog, including packets already sent physically.
// A tail finish change updates one heap entry; it does not add a simulation event.
type gpsFlows []*wfqFlow

func (flows gpsFlows) Len() int { return len(flows) }
func (flows gpsFlows) Less(i, j int) bool {
	if flows[i].finish == flows[j].finish {
		return flows[i].order < flows[j].order
	}
	return flows[i].finish.less(flows[j].finish)
}
func (flows gpsFlows) Swap(i, j int) {
	flows[i], flows[j] = flows[j], flows[i]
	flows[i].gpsIndex = i
	flows[j].gpsIndex = j
}
func (flows *gpsFlows) Push(value any) {
	flow := value.(*wfqFlow)
	flow.gpsIndex = len(*flows)
	*flows = append(*flows, flow)
}
func (flows *gpsFlows) Pop() any {
	last := len(*flows) - 1
	flow := (*flows)[last]
	(*flows)[last] = nil
	*flows = (*flows)[:last]
	flow.gpsIndex = -1
	return flow
}
