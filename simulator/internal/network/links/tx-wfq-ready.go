package links

import "container/heap"

type wfqOutput struct {
	output     *Output
	heads      wfqHeads
	readyIndex int
}

func (s *wfqScheduler) registerHead(flow *wfqFlow) {
	output := flow.queue[flow.head].output
	if s.outputs == nil {
		s.outputs = make(map[*Output]*wfqOutput)
	}
	state := s.outputs[output]
	if state == nil {
		state = &wfqOutput{output: output, readyIndex: -1}
		s.outputs[output] = state
	}
	flow.headOutput = state
	heap.Push(&state.heads, flow)
	s.refreshReadyOutput(state)
}

func (s *wfqScheduler) unregisterHead(flow *wfqFlow) {
	state := flow.headOutput
	heap.Remove(&state.heads, flow.headIndex)
	flow.headOutput = nil
	s.refreshReadyOutput(state)
}

// A busy transmitter removes one output entry; its flow heap stays intact.
func (s *wfqScheduler) refreshReadyOutput(state *wfqOutput) {
	if state == nil {
		return
	}
	eligible := len(state.heads) > 0 && !state.output.retired && state.output.link.Ready()
	if state.readyIndex >= 0 {
		if eligible {
			heap.Fix(&s.ready, state.readyIndex)
		} else {
			heap.Remove(&s.ready, state.readyIndex)
		}
	} else if eligible {
		heap.Push(&s.ready, state)
	}
}

func wfqHeadLess(left, right *wfqFlow) bool {
	l := left.queue[left.head]
	r := right.queue[right.head]
	if l.finish == r.finish {
		return l.packet.sequence < r.packet.sequence
	}
	return l.finish.less(r.finish)
}

type wfqHeads []*wfqFlow

func (heads wfqHeads) Len() int           { return len(heads) }
func (heads wfqHeads) Less(i, j int) bool { return wfqHeadLess(heads[i], heads[j]) }
func (heads wfqHeads) Swap(i, j int) {
	heads[i], heads[j] = heads[j], heads[i]
	heads[i].headIndex = i
	heads[j].headIndex = j
}
func (heads *wfqHeads) Push(value any) {
	flow := value.(*wfqFlow)
	flow.headIndex = len(*heads)
	*heads = append(*heads, flow)
}
func (heads *wfqHeads) Pop() any {
	last := len(*heads) - 1
	flow := (*heads)[last]
	(*heads)[last] = nil
	*heads = (*heads)[:last]
	flow.headIndex = -1
	return flow
}

type wfqReadyOutputs []*wfqOutput

func (outputs wfqReadyOutputs) Len() int { return len(outputs) }
func (outputs wfqReadyOutputs) Less(i, j int) bool {
	return wfqHeadLess(outputs[i].heads[0], outputs[j].heads[0])
}
func (outputs wfqReadyOutputs) Swap(i, j int) {
	outputs[i], outputs[j] = outputs[j], outputs[i]
	outputs[i].readyIndex = i
	outputs[j].readyIndex = j
}
func (outputs *wfqReadyOutputs) Push(value any) {
	output := value.(*wfqOutput)
	output.readyIndex = len(*outputs)
	*outputs = append(*outputs, output)
}
func (outputs *wfqReadyOutputs) Pop() any {
	last := len(*outputs) - 1
	output := (*outputs)[last]
	(*outputs)[last] = nil
	*outputs = (*outputs)[:last]
	output.readyIndex = -1
	return output
}
