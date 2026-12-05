package receiver

import (
	"math"

	packetmodel "load-balancer/internal/network/packet"
)

// SetSACKEnabled allows range reports when the client's first SYN offers SACK.
func (r *Receiver) SetSACKEnabled(enabled bool) {
	if r.trafficStarted || len(r.connections) != 0 {
		panic("tcp: SACK must be configured before traffic")
	}
	r.sackEnabled = enabled
}

// recordSACKArrival puts the block touched by this segment first, then repeats recent blocks.
// Receiving [9,13) after [5,9) reports their merged block [5,13).
func (conn *receiveConnection) recordSACKArrival(start, end uint64) {
	if !conn.sackPermitted {
		return
	}

	// RFC 2018 section 4: the triggering segment's buffered block comes first.
	for index, received := range conn.receiver.ranges {
		if received.start < end && received.end > start {
			order := conn.receiver.nextSACKOrder()
			conn.receiver.ranges[index].sackOrder = order
			break
		}
	}

	// Keep the newest four first-reported ranges. A merge replaces its old
	// ranges with the triggering block; untouched ranges retain their recency.
	// This also remembers older blocks when the latest four all merge into one.
	var recent [packetmodel.MaxSACKBlocks]byteRange
	count := 0
	for _, received := range conn.receiver.ranges {
		position := count
		for position > 0 && received.sackOrder > recent[position-1].sackOrder {
			position--
		}
		if position == len(recent) {
			continue
		}
		if count < len(recent) {
			count++
		}
		copy(recent[position+1:count], recent[position:count-1])
		recent[position] = received
	}

	// Keep storage absent until the first gap, then reuse it for later reports.
	if conn.sackRecent == nil && count > 0 {
		conn.sackRecent = new([packetmodel.MaxSACKBlocks]packetmodel.SACKBlock)
	}
	if conn.sackRecent != nil {
		clear(conn.sackRecent[:])
		for index, received := range recent[:count] {
			conn.sackRecent[index] = packetmodel.SACKBlock{Start: received.start, End: received.end}
		}
	}
	conn.sackRecentCount = count
}

// nextSACKOrder keeps only one ordinal per buffered range, with no report history
// allocations.
func (buffer *receiveBuffer) nextSACKOrder() uint64 {
	if buffer.sackClock == math.MaxUint64 {
		panic("tcp: SACK recency clock exhausted")
	}
	buffer.sackClock++
	return buffer.sackClock
}

// sackBlocks copies the current report so an in-flight ACK cannot change later.
func (conn *receiveConnection) sackBlocks() (*[packetmodel.MaxSACKBlocks]packetmodel.SACKBlock, uint8) {
	if conn.sackRecentCount == 0 {
		return nil, 0
	}
	blocks := *conn.sackRecent
	return &blocks, uint8(conn.sackRecentCount)
}
