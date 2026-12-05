package links

func (output *Output) transmitInterface(sizeBytes int, state ECNState, arrival *packetArrival, duplicate bool) bool {
	if sizeBytes < 0 {
		panic("network: packet size must not be negative")
	}
	arrival.validate()
	validateECNState(state)
	if output.retired || output.link.retired {
		return false
	}
	tx := output.interfaceTX
	e := output.egress
	validateSerializationDuration(sizeBytes, output.link.config.BandwidthBitsPerSecond)
	validateSerializationDuration(sizeBytes, tx.Config().BandwidthBitsPerSecond)
	validateSerializationDuration(sizeBytes, e.forwardingBitsPerSecond)
	canStartNow := output.ready() && output.queued() == 0 && tx.branch == nil &&
		!e.budgetUnavailable() && !e.scheduler.hasReady() && !e.dispatching &&
		e.scheduler.allowsImmediate(output, *arrival)
	full := output.queued() >= output.link.config.QueueCapacity || tx.queued >= tx.Config().QueueCapacity
	accepted := canStartNow || !full
	if accepted && e.nextSequence == ^uint64(0) {
		panic("network: egress enqueue sequence overflow")
	}
	arrival.target.marked = state == AlreadyMarked
	arrival.target.ecnCapable = state != NotCapable
	selected := false
	if accepted && !canStartNow && !arrival.target.marked {
		// Hard limits win first; aggregate AQM precedes the branch policy, and a
		// packet selected once needs no second signal or random draw.
		selected = tx.policyLink.shouldSignalCongestion(tx.queued + 1)
		if !selected {
			selected = output.link.shouldSignalCongestion(output.queued() + 1)
		}
	}
	tx.recordOffered(output, sizeBytes)
	if !accepted || selected && state == NotCapable {
		tx.recordDrop(output, sizeBytes, selected)
		return false
	}
	if selected {
		arrival.target.marked = true
		tx.recordMark(output, sizeBytes)
	}
	output.stats.AcceptedPackets++
	output.stats.AcceptedBytes += uint64(sizeBytes)
	tx.stats.AcceptedPackets++
	tx.stats.AcceptedBytes += uint64(sizeBytes)
	e.nextSequence++
	e.stats.QueuedPackets++
	output.queueWait.account(e.engine.Now(), output.queued())
	e.scheduler.enqueue(output, egressPacket{
		arrival: *arrival, sizeBytes: sizeBytes,
		queuedAt: e.engine.Now(), sequence: e.nextSequence,
	})
	e.markReady(output)
	e.dispatch()
	if duplicate && output.link.config.Duplication.Probability != 0 {
		output.link.scheduleDuplicate(sizeBytes, state, *arrival, duplicateOwner{output: output})
	}
	return true
}

func (tx *TXInterface) recordOffered(output *Output, size int) {
	for _, stats := range []*Stats{&tx.stats, &output.stats} {
		stats.OfferedPackets++
		stats.OfferedBytes += uint64(size)
	}
}

func (tx *TXInterface) recordDrop(output *Output, size int, congestion bool) {
	for _, stats := range []*Stats{&tx.stats, &output.stats} {
		stats.QueueDroppedPackets++
		stats.QueueDroppedBytes += uint64(size)
		if congestion {
			stats.CongestionDroppedPackets++
			stats.CongestionDroppedBytes += uint64(size)
		}
	}
	e := tx.egress
	e.stats.QueueDroppedPackets++
	e.stats.QueueDroppedBytes += uint64(size)
	if congestion {
		e.stats.CongestionDroppedPackets++
		e.stats.CongestionDroppedBytes += uint64(size)
	}
}

func (tx *TXInterface) recordMark(output *Output, size int) {
	for _, stats := range []*Stats{&tx.stats, &output.stats} {
		stats.ECNMarkedPackets++
		stats.ECNMarkedBytes += uint64(size)
	}
	tx.egress.stats.ECNMarkedPackets++
	tx.egress.stats.ECNMarkedBytes += uint64(size)
}

func (tx *TXInterface) signalSojourn(output *Output, packet *egressPacket) bool {
	action := tx.policyLink.sojournCongestion(packet.queuedAt, &packet.arrival)
	if action == noCongestionAction {
		action = output.link.sojournCongestion(packet.queuedAt, &packet.arrival)
	}
	if action == markCongestion {
		tx.recordMark(output, packet.sizeBytes)
	}
	if action == dropCongestion {
		tx.recordDrop(output, packet.sizeBytes, true)
	}
	return action == dropCongestion
}
