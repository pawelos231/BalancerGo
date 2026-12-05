package links

// interfaceSchedulers checks at most two resource gates. It never removes and
// reinserts every branch when an interface becomes busy or free.
type interfaceSchedulers struct {
	groups   [2]*TXInterface
	next     int
	selected *TXInterface
}

func (s *interfaceSchedulers) forDirection(direction TXDirection) *TXInterface {
	if direction != TXToBackend && direction != TXToClient {
		panic("network: invalid TX direction")
	}
	return s.groups[direction]
}

func (s *interfaceSchedulers) allowsImmediate(output *Output, arrival packetArrival) bool {
	tx := output.interfaceTX
	return tx.branch == nil && tx.qdisc.scheduler.allowsImmediate(output, arrival)
}

func (s *interfaceSchedulers) enqueue(output *Output, packet egressPacket) {
	tx := output.interfaceTX
	tx.queueWait.account(tx.egress.engine.Now(), tx.queued)
	tx.queued++
	tx.qdisc.scheduler.enqueue(output, packet)
}

func (s *interfaceSchedulers) markReady(output *Output) {
	output.interfaceTX.qdisc.scheduler.markReady(output)
}

func (s *interfaceSchedulers) advanceClock() {
	for _, tx := range s.groups {
		if clock, ok := tx.qdisc.scheduler.(interface{ advanceClock() }); ok {
			clock.advanceClock()
		}
	}
}

func (s *interfaceSchedulers) hasReady() bool {
	for _, tx := range s.groups {
		if tx.branch == nil && tx.qdisc.scheduler.hasReady() {
			return true
		}
	}
	return false
}

// Round-robin opportunities choose a physical interface, then its qdisc chooses
// a flow. This is deliberately separate from byte fairness within each qdisc.
func (s *interfaceSchedulers) selectHead() (*Output, egressPacket) {
	for offset := range len(s.groups) {
		index := (s.next + offset) % len(s.groups)
		tx := s.groups[index]
		if tx.branch == nil && tx.qdisc.scheduler.hasReady() {
			s.selected = tx
			s.next = (index + 1) % len(s.groups)
			return tx.qdisc.scheduler.selectHead()
		}
	}
	panic("network: interface selection requires eligible work")
}

func (s *interfaceSchedulers) removeSelected(output *Output, forwarded bool) {
	tx := s.selected
	tx.queueWait.account(tx.egress.engine.Now(), tx.queued)
	tx.queued--
	tx.qdisc.scheduler.removeSelected(output, forwarded)
	s.selected = nil
}

func (s *interfaceSchedulers) discard(output *Output) {
	tx := output.interfaceTX
	tx.queueWait.account(tx.egress.engine.Now(), tx.queued)
	tx.queued -= output.queued()
	tx.qdisc.scheduler.discard(output)
}

func (s *interfaceSchedulers) clear() {
	for _, tx := range s.groups {
		tx.queueWait.account(tx.egress.engine.Now(), tx.queued)
		tx.queued = 0
		tx.qdisc.scheduler.clear()
		if tx.branch != nil {
			tx.branch.reserved = false
		}
		tx.branch = nil
		tx.active = egressPacket{}
		tx.transmitEvent = 0
	}
	s.selected = nil
}
