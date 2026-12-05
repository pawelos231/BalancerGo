package links

import "container/heap"

// TXPolicy selects packets eligible for the shared LB forwarding budget.
type TXPolicy string

const (
	TXFIFO TXPolicy = "fifo"
	TXDRR  TXPolicy = "drr"
	TXWFQ  TXPolicy = "wfq"
)

type txScheduler interface {
	allowsImmediate(*Output, packetArrival) bool
	enqueue(*Output, egressPacket)
	markReady(*Output)
	hasReady() bool
	// Select one eligible head and hold that choice until removeSelected.
	selectHead() (*Output, egressPacket)
	// Release that head; forwarded=false preserves credit after an AQM drop.
	removeSelected(output *Output, forwarded bool)
	discard(*Output)
	clear()
}

// fifoScheduler keeps the historical per-output FIFO and oldest-ready-head heap.
type fifoScheduler struct{ egress *Egress }

func (*fifoScheduler) allowsImmediate(*Output, packetArrival) bool { return true }

func (s *fifoScheduler) enqueue(output *Output, packet egressPacket) {
	output.queue = append(output.queue, packet)
}

func (s *fifoScheduler) markReady(output *Output) {
	eligible := !output.retired && output.queued() > 0 && output.link.Ready()
	if eligible && output.readyIndex < 0 {
		heap.Push(&s.egress.readyOutputs, output)
	}
	if !eligible && output.readyIndex >= 0 {
		heap.Remove(&s.egress.readyOutputs, output.readyIndex)
	}
}

func (s *fifoScheduler) hasReady() bool { return s.egress.readyOutputs.Len() > 0 }

func (s *fifoScheduler) selectHead() (*Output, egressPacket) {
	output := heap.Pop(&s.egress.readyOutputs).(*Output)
	return output, output.queue[output.queueHead]
}

func (*fifoScheduler) removeSelected(output *Output, _ bool) { output.removeHead() }

func (s *fifoScheduler) discard(output *Output) {
	if output.readyIndex >= 0 {
		heap.Remove(&s.egress.readyOutputs, output.readyIndex)
	}
}

func (s *fifoScheduler) clear() { s.egress.readyOutputs = nil }
