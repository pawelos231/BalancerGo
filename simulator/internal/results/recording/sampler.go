package recording

import (
	"encoding/json"
	"math"
	"time"

	"load-balancer/internal/experiment/simulation"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/results/metrics"
)

// HistorySink accepts detached records without waiting for storage.
type HistorySink interface {
	Config() metrics.Config
	Offer(metrics.Record) bool
	CanCollect() bool
	Pressure() float64
	HistoryClosed() bool
}

// Sampler reads the world only on its owner goroutine. Its calendar never
// creates model events; the writer sees detached records, not endpoint pointers.
type Sampler struct {
	sections           []samplingSection
	nextPressureCheck  time.Time
	recorder           HistorySink
	world              *simulation.World
	sequence           uint64
	routes             map[packetmodel.ClientKey]string
	clientCursor       int
	intervalMultiplier int64
	skippedClientSlots uint64
	finished           bool
}

type samplingSection struct {
	config   metrics.Section
	kind     string
	interval time.Duration
	next     time.Duration
}

func NewSampler(world *simulation.World, recorder HistorySink) *Sampler {
	s := &Sampler{
		world: world, recorder: recorder, routes: make(map[packetmodel.ClientKey]string),
		intervalMultiplier: 1,
	}
	config := recorder.Config()
	for _, entry := range []struct {
		kind    string
		section *metrics.Section
	}{
		{metrics.KindLoadBalancer, config.History.LoadBalancer},
		{metrics.KindBackend, config.History.Backends},
		{metrics.KindClient, config.History.Clients},
	} {
		if entry.section == nil {
			continue
		}
		interval := time.Duration(math.Round(entry.section.EveryVirtualSeconds * 1e9))
		s.sections = append(s.sections, samplingSection{
			kind: entry.kind, config: *entry.section, interval: interval,
		})
	}
	world.SetObservationCallbacks(simulation.ObservationCallbacks{
		ClientCreated: s.clientCreated,
		ClientEnded:   s.clientEnded,
		ClientRouted: func(key packetmodel.ClientKey, backend string) {
			if s.recorder.HistoryClosed() {
				s.routes = nil
				return
			}
			s.routes[key] = backend
		},
	})
	return s
}

// NextObservation reports an observation deadline, independently of DES limits.
func (s *Sampler) NextObservation() (time.Duration, bool) {
	if s.finished || s.recorder.HistoryClosed() {
		return 0, false
	}
	next, found := s.world.EndTime(), false
	for _, section := range s.sections {
		if section.next <= s.world.EndTime() && (!found || section.next < next) {
			next, found = section.next, true
		}
	}
	return next, found
}

// Observe takes each due section once. A full buffer skips work immediately;
// pressure changes future virtual intervals, never the model's virtual clock.
func (s *Sampler) Observe(now time.Duration) {
	if s.finished {
		return
	}
	if s.recorder.HistoryClosed() {
		s.routes = nil
		return
	}
	s.adjustInterval()
	for i := range s.sections {
		section := &s.sections[i]
		if section.next > now {
			continue
		}
		if s.recorder.CanCollect() {
			s.observeSection(*section, now)
		}
		remaining := s.world.EndTime() - now
		if section.interval > remaining/time.Duration(s.intervalMultiplier) {
			section.next = time.Duration(math.MaxInt64)
		} else {
			section.next = now + section.interval*time.Duration(s.intervalMultiplier)
		}
	}
}

func (s *Sampler) adjustInterval() {
	now := time.Now()
	if now.Before(s.nextPressureCheck) {
		return
	}
	s.nextPressureCheck = now.Add(100 * time.Millisecond)
	pressure := s.recorder.Pressure()
	if pressure >= .75 && s.intervalMultiplier < 1<<30 {
		s.intervalMultiplier *= 2
	} else if pressure <= .25 && s.intervalMultiplier > 1 {
		s.intervalMultiplier /= 2
	}
}

func (s *Sampler) observeSection(section samplingSection, now time.Duration) {
	switch section.kind {
	case metrics.KindLoadBalancer:
		s.offerSample(section, s.world.Info().LoadBalancerID, "", metrics.SamplePeriodic, now, s.loadBalancerValues())
	case metrics.KindBackend:
		s.world.VisitBackends(func(backend simulation.BackendObservation) {
			if selected(section.config.Select, backend.State.ID, "") && s.recorder.CanCollect() {
				s.offerSample(section, backend.State.ID, "", metrics.SamplePeriodic, now, backendValues(backend), backend.NodeLifetime)
			}
		})
	case metrics.KindClient:
		// Bound one observation turn even for hundreds of thousands of clients.
		// Rotation gives every retained slot a chance on subsequent deadlines.
		count := s.world.Info().CreatedClients
		s.skippedClientSlots += uint64(max(0, count-256))
		for visited := 0; visited < min(count, 256); visited++ {
			index := s.clientCursor % count
			s.clientCursor++
			client, ok := s.world.ClientAt(index)
			if !ok || !client.Active || !selected(section.config.Select, client.ID, client.GroupID) {
				continue
			}
			if !s.recorder.CanCollect() {
				break
			}
			s.offerSample(section, client.ID, client.GroupID, metrics.SamplePeriodic, now, clientValues(client))
		}
	}
}

func selected(selection *metrics.Selection, id, group string) bool {
	if selection == nil || selection.All {
		return true
	}
	for _, candidate := range selection.IDs {
		if candidate == id {
			return true
		}
	}
	for _, candidate := range selection.Groups {
		if candidate == group {
			return true
		}
	}
	return false
}

func (s *Sampler) offerSample(
	section samplingSection, id, group, kind string, now time.Duration, source map[string]string,
	lifetimes ...uint64,
) {
	values := make(map[string]string, len(section.config.Fields))
	for _, name := range section.config.Fields {
		if value, exists := source[name]; exists {
			values[name] = value
		}
	}
	if len(values) == 0 {
		return
	}
	s.sequence++
	sample := &metrics.Sample{
		Sequence: s.sequence, EndpointKind: section.kind, EndpointID: id,
		ClientGroupID: group, SampleKind: kind, VirtualTimeNanoseconds: int64(now), Values: values,
	}
	if len(lifetimes) != 0 {
		sample.EndpointLifetime = lifetimes[0]
	}
	s.recorder.Offer(metrics.Record{Sample: sample})
}

// Complete captures unfinished clients before whole-world cleanup. Ended clients
// already emitted their single transfer record through the lifecycle callback.
func (s *Sampler) Complete() {
	if s.finished {
		return
	}
	if s.world.ObservationBoundaryComplete() {
		s.Observe(s.world.Now())
	}
	createdClients := s.world.Info().CreatedClients
	for index := 0; index < createdClients; index++ {
		if s.recorder.HistoryClosed() {
			break
		}
		if !s.recorder.CanCollect() {
			continue
		}
		client, ok := s.world.ClientAt(index)
		if ok && client.Active {
			s.recordTransfer(client)
		}
	}
	s.Detach()
}

func (s *Sampler) Detach() {
	s.finished = true
	s.world.SetObservationCallbacks(simulation.ObservationCallbacks{})
	clear(s.routes)
}

// Manifest describes deliberate thinning independently of database write gaps.
func (s *Sampler) Manifest() json.RawMessage {
	encoded, _ := json.Marshal(map[string]any{
		"sampling": map[string]any{
			"clock": "virtual", "clientSlotsPerTurn": 256,
			"skippedClientSlots":      uintText(s.skippedClientSlots),
			"finalIntervalMultiplier": s.intervalMultiplier,
		},
	})
	return encoded
}
