package receiver

import packetmodel "load-balancer/internal/network/packet"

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

	var recent [packetmodel.MaxSACKBlocks]packetmodel.SACKBlock
	count := 0
	include := func(received byteRange) {
		block := packetmodel.SACKBlock{Start: received.start, End: received.end}
		for _, existing := range recent[:count] {
			if existing == block {
				return
			}
		}
		if count < len(recent) {
			recent[count] = block
			count++
		}
	}

	// RFC 2018 section 4: the triggering segment's buffered block comes first.
	for _, received := range conn.receiver.ranges {
		if received.start < end && received.end > start {
			include(received)
			break
		}
	}

	// Old reports may now belong to a larger merged range, or have been consumed.
	if conn.sackRecentCount > 0 {
		for _, previous := range conn.sackRecent[:conn.sackRecentCount] {
			if count == len(recent) {
				break
			}
			for _, received := range conn.receiver.ranges {
				if received.start < previous.End && received.end > previous.Start {
					include(received)
					break
				}
			}
		}
	}
	for _, received := range conn.receiver.ranges {
		if count == len(recent) {
			break
		}
		include(received)
	}

	// Keep storage absent until the first gap, then reuse it for later reports.
	if conn.sackRecent == nil && count > 0 {
		conn.sackRecent = new([packetmodel.MaxSACKBlocks]packetmodel.SACKBlock)
	}
	if conn.sackRecent != nil {
		*conn.sackRecent = recent
	}
	conn.sackRecentCount = count
}

// sackBlocks copies the current report so an in-flight ACK cannot change later.
func (conn *receiveConnection) sackBlocks() (*[packetmodel.MaxSACKBlocks]packetmodel.SACKBlock, uint8) {
	if conn.sackRecentCount == 0 {
		return nil, 0
	}
	blocks := *conn.sackRecent
	return &blocks, uint8(conn.sackRecentCount)
}
