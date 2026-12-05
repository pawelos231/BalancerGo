package links

import (
	"math/rand"

	"load-balancer/engine"
)

// TXInterface is a physical serializer shared by one direction's output branches.
// Its waiting buffer is the existing qdisc storage, with one aggregate capacity;
// Output capacities remain branch quotas over that same storage.
type TXInterface struct {
	stats         Stats
	queueWait     queueWaitCounter
	policyLink    *Link // Configuration and AQM randomness; no second packet queue.
	qdisc         *Egress
	egress        *Egress
	active        egressPacket
	branch        *Output
	queued        int
	transmitEvent engine.EventID
}

// EnableInterfaces selects two independent physical TX resources before outputs
// are attached. Shared-profile dispatchers never take this path.
func (e *Egress) EnableInterfaces(client, backend Config, clientRNG, backendRNG *rand.Rand) {
	if e.accessOnly || e.nextSequence != 0 {
		panic("network: interfaces require a fresh LB dispatcher")
	}
	if _, exists := e.scheduler.(*interfaceSchedulers); exists {
		panic("network: interfaces already configured")
	}
	groups := &interfaceSchedulers{}
	groups.groups[TXToBackend] = newTXInterface(e, backend, backendRNG)
	groups.groups[TXToClient] = newTXInterface(e, client, clientRNG)
	e.scheduler = groups
}

func newTXInterface(e *Egress, config Config, rng *rand.Rand) *TXInterface {
	validateInterfaceConfig(config)
	link := NewLink(e.engine, config, nil)
	link.SetCongestionRNG(rng)
	// Each physical interface owns its qdisc and WFQ reference clock. The global
	// dispatcher still owns the single abstract forwarding grant and its ledger.
	qdisc := NewEgressWithPolicy(e.engine, config.BandwidthBitsPerSecond, e.policy)
	if scheduler, ok := qdisc.scheduler.(*drrScheduler); ok {
		scheduler.readiness = &drrReadiness{outputs: make(map[*Output]drrOutputReadiness)}
	}
	return &TXInterface{egress: e, policyLink: link, qdisc: qdisc}
}

func validateInterfaceConfig(config Config) {
	if config.PacketTravelTime != 0 || config.PacketTravelTimeProfile != 0 || config.LossRate != 0 ||
		config.BandwidthProcess != (BandwidthProcessConfig{}) || config.LossProcess != (LossProcessConfig{}) ||
		config.Duplication != (DuplicationConfig{}) {
		panic("network: TX interface supports serialization and buffering only")
	}
}

// TXInterface returns a selected-profile resource, or nil for shared dispatch.
func (e *Egress) TXInterface(direction TXDirection) *TXInterface {
	groups, ok := e.scheduler.(*interfaceSchedulers)
	if !ok {
		return nil
	}
	return groups.forDirection(direction)
}

func (tx *TXInterface) Config() Config { return tx.policyLink.Config() }

func (tx *TXInterface) Stats() Stats {
	stats := tx.stats
	stats.QueuedPackets = tx.queued
	stats.Transmitting = tx.branch != nil
	stats.AvailableBandwidthBitsPerSecond = tx.Config().BandwidthBitsPerSecond
	stats.QueueWaitNanoseconds, stats.QueueWaitOverflow = tx.queueWait.snapshot(tx.egress.engine.Now(), tx.queued)
	return stats
}

type PreparedTXInterfaceConfig struct {
	tx   *TXInterface
	link PreparedConfig
}

func (tx *TXInterface) PrepareConfig(config Config, rng *rand.Rand) PreparedTXInterfaceConfig {
	validateInterfaceConfig(config)
	return PreparedTXInterfaceConfig{tx: tx, link: tx.policyLink.PrepareConfig(config, rng)}
}

// Apply leaves the active completion time frozen and retains admitted packets.
func (update PreparedTXInterfaceConfig) Apply() {
	update.link.Apply()
	update.tx.qdisc.PrepareForwardingConfig(update.tx.Config().BandwidthBitsPerSecond).Apply()
}

const interfaceTransmitEvent engine.EventKind = 1

func (tx *TXInterface) start(output *Output, packet egressPacket) {
	if tx.branch != nil || !output.ready() {
		panic("network: busy TX interface or output branch")
	}
	tx.branch = output
	tx.active = packet
	output.reserved = true
	cost, ok := trySerializationDuration(packet.sizeBytes, tx.Config().BandwidthBitsPerSecond)
	if ok && cost <= tx.egress.engine.EndTime()-tx.egress.engine.Now() {
		tx.transmitEvent = tx.egress.engine.ScheduleAt(tx.egress.engine.Now()+cost, tx, interfaceTransmitEvent)
	}
}

func (tx *TXInterface) HandleEvent(id engine.EventID, kind engine.EventKind) {
	if id == 0 || id != tx.transmitEvent || kind != interfaceTransmitEvent {
		return
	}
	tx.transmitEvent = 0
	output, packet := tx.branch, tx.active
	tx.stats.TransmittedBytes += uint64(packet.sizeBytes)
	tx.stats.DeliveredPackets++
	tx.stats.DeliveredBytes += uint64(packet.sizeBytes)
	// Keep the NIC gate closed during the endpoint's reentrant start callbacks.
	// Its reserved branch prevents a later packet from stealing this handoff.
	if !output.retired && !output.link.retired && !output.link.tryStartAdmitted(packet.sizeBytes, &packet.arrival) {
		panic("network: reserved endpoint could not start after NIC transmission")
	}
	output.reserved = false
	tx.branch = nil
	tx.active = egressPacket{}
	tx.egress.markReady(output)
	tx.egress.dispatch()
}

func (tx *TXInterface) DiscardEvent(id engine.EventID, kind engine.EventKind) {
	if id != 0 && id == tx.transmitEvent && kind == interfaceTransmitEvent {
		tx.transmitEvent = 0
	}
}
