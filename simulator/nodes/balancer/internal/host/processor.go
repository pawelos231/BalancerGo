// Package host owns the balancer's shared CPU and retained work contexts.
package host

import (
	"load-balancer/engine"
	resource "load-balancer/internal/host"
)

// Processor keeps packet, probe and report contexts in separate reusable stores.
// Its receiver owns work dispatch and must take a context before processing it.
// A Processor belongs to the engine owner and must not be copied after use.
type Processor[Packet, Probe, Report any] struct {
	packetWork  resource.WorkStore[Packet]
	probeWork   resource.WorkStore[Probe]
	reportWork  resource.WorkStore[Report]
	controlWork resource.WorkStore[controlContext]
	engine      *engine.Engine
	processor   *resource.Host
	receiver    resource.WorkReceiver
}

type controlContext struct {
	Receiver resource.WorkReceiver
	Token    resource.WorkToken
	Kind     resource.WorkKind
}

// New gives all work kinds one shared CPU pool and binds its existing owner.
func New[Packet, Probe, Report any](
	e *engine.Engine,
	receiver resource.WorkReceiver,
	config resource.Config,
) Processor[Packet, Probe, Report] {
	return Processor[Packet, Probe, Report]{
		engine: e, processor: resource.New(e, config), receiver: receiver,
	}
}

// SetConfig replaces the unused CPU pool before traffic starts.
// The caller checks whether the balancer is closed before configuring it.
func (p *Processor[Packet, Probe, Report]) SetConfig(config resource.Config) {
	if p.processor.Stats().OfferedPackets != 0 {
		panic("balancer: host configuration must be set before traffic starts")
	}
	processor := resource.New(p.engine, config)
	p.processor.Stop()
	p.processor = processor
}

// Stats reads counters and current capacity from the shared CPU pool.
func (p *Processor[Packet, Probe, Report]) Stats() resource.Stats {
	return p.processor.Stats()
}

// SetAvailableCores changes this balancer's packet-processing capacity.
func (p *Processor[Packet, Probe, Report]) SetAvailableCores(cores int, enabled bool) {
	p.processor.SetAvailableCores(cores, enabled)
}

// PrepareConfig edits CPU limits while preserving pending work and counters.
func (p *Processor[Packet, Probe, Report]) PrepareConfig(config resource.Config) resource.PreparedConfig {
	return p.processor.PrepareConfig(config)
}

// Stop permanently rejects new submissions and discards pending owner contexts.
func (p *Processor[Packet, Probe, Report]) Stop() {
	p.processor.Stop()
}

// SubmitPacket retains a packet context until CPU service or owner discard.
func (p *Processor[Packet, Probe, Report]) SubmitPacket(kind resource.WorkKind, context Packet) bool {
	token := p.packetWork.Put(context)
	if !p.processor.Submit(p.receiver, kind, token) {
		p.packetWork.Take(token)
		return false
	}
	return true
}

// SubmitProbe charges the same CPU and packet counters as ordinary packets.
func (p *Processor[Packet, Probe, Report]) SubmitProbe(kind resource.WorkKind, context Probe) bool {
	token := p.probeWork.Put(context)
	if !p.processor.Submit(p.receiver, kind, token) {
		p.probeWork.Take(token)
		return false
	}
	return true
}

// SubmitReport keeps larger telemetry values out of the packet context store.
func (p *Processor[Packet, Probe, Report]) SubmitReport(kind resource.WorkKind, context Report) bool {
	token := p.reportWork.Put(context)
	if !p.processor.Submit(p.receiver, kind, token) {
		p.reportWork.Take(token)
		return false
	}
	return true
}

// SubmitControl shares the CPU while excluding this task from packet counters.
// workKind identifies the owner's dispatch case; kind and token belong to receiver.
func (p *Processor[Packet, Probe, Report]) SubmitControl(
	workKind resource.WorkKind,
	receiver resource.WorkReceiver,
	kind resource.WorkKind,
	token resource.WorkToken,
) bool {
	forward := p.controlWork.Put(controlContext{Receiver: receiver, Kind: kind, Token: token})
	if !p.processor.SubmitTask(p.receiver, workKind, forward) {
		p.controlWork.Take(forward)
		return false
	}
	return true
}

// TakePacket releases a context before the owner can reenter packet processing.
func (p *Processor[Packet, Probe, Report]) TakePacket(token resource.WorkToken) (Packet, bool) {
	return p.packetWork.Take(token)
}

// TakeProbe releases a retained probe context without performing probe logic.
func (p *Processor[Packet, Probe, Report]) TakeProbe(token resource.WorkToken) (Probe, bool) {
	return p.probeWork.Take(token)
}

// TakeReport releases a retained report without invoking an observer.
func (p *Processor[Packet, Probe, Report]) TakeReport(token resource.WorkToken) (Report, bool) {
	return p.reportWork.Take(token)
}

// TakeControl releases the forwarding context before its receiver is called.
func (p *Processor[Packet, Probe, Report]) TakeControl(token resource.WorkToken) (controlContext, bool) {
	return p.controlWork.Take(token)
}
