package links

import packetmodel "load-balancer/internal/network/packet"

// TXDirection separates the two directions of a TCP connection.
type TXDirection uint8

const (
	TXToBackend TXDirection = iota
	TXToClient
)

type txFlowKey struct {
	client    packetmodel.ClientKey
	direction TXDirection
	control   *Output
}

type flowPacket struct {
	packet egressPacket
	output *Output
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

// flowFIFO owns waiting packet storage; Output retains admission and capacity.
type flowFIFO[T any] struct {
	queue []T
	head  int
}

func (fifo *flowFIFO[T]) empty() bool { return fifo.head == len(fifo.queue) }

func (fifo *flowFIFO[T]) push(packet T) { fifo.queue = append(fifo.queue, packet) }

func (fifo *flowFIFO[T]) pop() {
	var zero T
	fifo.queue[fifo.head] = zero
	fifo.head++
	remaining := len(fifo.queue) - fifo.head
	if remaining == 0 {
		fifo.queue = fifo.queue[:0]
		fifo.head = 0
	} else if fifo.head >= 1024 && fifo.head >= remaining {
		copy(fifo.queue, fifo.queue[fifo.head:])
		clear(fifo.queue[remaining:])
		fifo.queue = fifo.queue[:remaining]
		fifo.head = 0
	}
}

func (fifo *flowFIFO[T]) retain(keep func(T) bool) {
	waiting := fifo.queue[fifo.head:]
	retained := waiting[:0]
	for _, packet := range waiting {
		if keep(packet) {
			retained = append(retained, packet)
		}
	}
	clear(waiting[len(retained):])
	fifo.queue = retained
	fifo.head = 0
}
