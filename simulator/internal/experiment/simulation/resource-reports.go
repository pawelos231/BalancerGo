package simulation

import (
	"errors"

	"load-balancer/engine"
	"load-balancer/internal/host"
	measurements "load-balancer/internal/control-plane/measurements"
	network "load-balancer/internal/network/links"
)

// backendResourceReports retains one local sampling baseline and at most one collection job.
type backendResourceReports struct {
	collector         measurements.Collector
	collectionWork    host.WorkStore[uint64]
	world             *World
	backend           *runtimeBackend
	tick              engine.EventID
	generation        uint64
	sequence          uint64
	collectionPending bool
}

// EnableResourceReports starts optional resource collection on the engine owner.
// Static runs pay no collection or transport cost until reports are explicitly requested.
func (s *World) EnableResourceReports(config measurements.Config) error {
	if config.Interval <= 0 {
		return errors.New("simulation: resource report interval must be positive")
	}
	if s.stopped {
		return errors.New("simulation: cannot enable resource reports after Stop")
	}
	if s.resourceReports != nil {
		return errors.New("simulation: resource reports are already enabled")
	}
	s.resourceReports = &config
	for _, srv := range s.lb.GetServers() {
		s.startResourceReports(s.backends[srv.ID])
	}
	return nil
}

// A new backend starts its window at insertion rather than inheriting another lifetime's counters.
func (s *World) startResourceReports(backend *runtimeBackend) {
	if backend == nil || !backend.present || backend.server.Killed {
		return
	}
	current := &backendResourceReports{
		world: s, backend: backend,
		collector: measurements.NewCollector(s.engine.Now(), resourceReportCounters(backend, backend.server.HostStats())),
	}
	backend.resourceReports = current
	s.scheduleResourceReport(current)
}

func resourceReportCounters(backend *runtimeBackend, cpu host.Stats) measurements.Counters {
	return measurements.Counters{
		Host: cpu, Receive: backend.output.Stats(), Return: backend.returnLink.Stats(),
		ReturnQueueCapacity: backend.returnLink.Config().QueueCapacity,
	}
}

// The nominal cadence keeps one future tick; busy collection ticks are coalesced.
func (s *World) scheduleResourceReport(current *backendResourceReports) {
	current.tick = s.engine.ScheduleAfter(s.resourceReports.Interval, current, resourceReportEvent)
}

func (s *World) collectResourceReport(backend *runtimeBackend, current *backendResourceReports) {
	if current.collectionPending {
		return
	}
	current.collectionPending = true
	current.generation++
	generation := current.generation
	token := current.collectionWork.Put(generation)
	if !backend.server.CollectResourceReport(current, resourceCollectionCPUWork, token) {
		current.collectionWork.Take(token)
		if current.validCollection(generation) {
			current.collectionPending = false
		}
	}
}

func (current *backendResourceReports) validCollection(generation uint64) bool {
	return !current.world.stopped && current.backend.present && current.backend.resourceReports == current &&
		current.collectionPending && current.generation == generation
}

func (current *backendResourceReports) HandleWork(token host.WorkToken, kind host.WorkKind) {
	if kind != resourceCollectionCPUWork {
		return
	}
	generation, ok := current.collectionWork.Take(token)
	if !ok || !current.validCollection(generation) {
		return
	}
	s, backend := current.world, current.backend
	if backend.server.Killed || !backend.server.Active {
		return
	}
	cpu := backend.server.HostStats()
	current.collectionPending = false
	current.sequence++
	report, ok := current.collector.Sample(s.engine.Now(), current.sequence, resourceReportCounters(backend, cpu))
	if ok {
		s.sendResourceReport(backend, report)
	}
}

func (current *backendResourceReports) DiscardWork(token host.WorkToken, kind host.WorkKind) {
	if kind == resourceCollectionCPUWork {
		current.collectionWork.Take(token)
	}
}

// Report loss never rolls back the local window; emitted reports survive physical crashes.
func (s *World) sendResourceReport(backend *runtimeBackend, report measurements.Report) {
	delivery := network.ArrivalDelivery{
		Receiver: &resourceReportDelivery{report: report, world: s, backend: backend},
		Kind:     resourceReportReturnArrival,
	}
	backend.returnLink.TransmitArrival(measurements.ReportWireSizeBytes, network.NotCapable, delivery)
}

// Local cancellation does not invalidate a report that has already entered the network.
func (s *World) invalidateResourceCollection(backend *runtimeBackend) {
	if current := backend.resourceReports; current != nil {
		current.generation++
		current.collectionPending = false
	}
}

func (s *World) stopResourceReports(backend *runtimeBackend) {
	if backend == nil || backend.resourceReports == nil {
		return
	}
	current := backend.resourceReports
	s.engine.Cancel(current.tick)
	current.tick = 0
	s.invalidateResourceCollection(backend)
	backend.resourceReports = nil
}
