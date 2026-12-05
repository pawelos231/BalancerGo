package simulation

import (
	packetmodel "load-balancer/internal/network/packet"
	"strings"
)

// ObservationCallbacks observe births and endings on the world's owner goroutine.
// They must return immediately; storage workers receive detached copies later.
type ObservationCallbacks struct {
	ClientCreated func(ClientObservation)
	ClientEnded   func(ClientObservation)
	ClientRouted  func(packetmodel.ClientKey, string)
}

func (s *World) SetObservationCallbacks(callbacks ObservationCallbacks) {
	s.observations = callbacks
	s.lb.SetRouteObserver(callbacks.ClientRouted)
}

// ClientAt reads one client, allowing observers to scan a bounded number per turn.
func (s *World) ClientAt(index int) (ClientObservation, bool) {
	if index < 0 || index >= len(s.clients) {
		return ClientObservation{}, false
	}
	runtime := &s.clients[index]
	state := runtime.Client.GetState()
	return ClientObservation{
		ID: runtime.ID, GroupID: runtime.GroupID, Index: runtime.Index,
		Config: runtime.Config, State: state,
		Active: !runtime.Client.IsTerminated(), Completed: runtime.Client.StreamCompleted(),
		CreatedAt: runtime.CreatedAt, EndedAt: runtime.EndedAt,
		BackendID:      s.lb.BackendForClient(state.Key),
		ToLoadBalancer: runtime.ToInput.Stats(), FromLoadBalancer: runtime.Output.Stats(),
	}, true
}

func (s *World) ModelEventBudgetExhausted() bool {
	return s.engine.EventsExecuted() >= s.engine.MaxEvents
}

// ObservationBoundaryComplete prevents samples halfway through a shared timestamp.
func (s *World) ObservationBoundaryComplete() bool {
	next, pending := s.engine.NextEventTime()
	return !pending || next > s.Now()
}

// ObservationTotals counts each physical resource once, including retired links
// and backend lifetimes. Endpoint graph scopes must not be added to this total.
type ObservationTotals struct {
	NetworkOffered, NetworkDropped uint64
	CPUOffered, CPUDropped         uint64
}

func (s *World) RecordingTotals() ObservationTotals {
	totals := ObservationTotals{
		CPUOffered: s.retiredCPUOffered,
		CPUDropped: s.retiredCPUDropped,
	}
	add := func(offered, dropped uint64) {
		totals.NetworkOffered += offered
		totals.NetworkDropped += dropped
	}
	if s.ingress != nil {
		stats := s.ingress.Stats()
		add(stats.OfferedPackets, stats.QueueDroppedPackets+stats.LostPackets)
	} else {
		interfaces := s.Interfaces()
		for _, resource := range []InterfaceResourceObservation{
			interfaces.Client.RX, interfaces.Backend.RX, interfaces.Client.TX, interfaces.Backend.TX,
		} {
			add(resource.Stats.OfferedPackets, resource.Stats.QueueDroppedPackets+resource.Stats.LostPackets)
		}
	}
	for _, link := range s.links {
		stats := link.Stats()
		// NIC admissions are already in the aggregate ledger. The access hop
		// contributes only its own physical admission and later loss here.
		if s.clientReceiver != nil && link.Output != nil &&
			!(s.directReturn() && strings.HasPrefix(link.Target, "client/")) {
			stats = link.Link.Stats()
		}
		add(stats.OfferedPackets, stats.QueueDroppedPackets+stats.LostPackets)
	}
	processing := s.lb.HostStats()
	totals.CPUOffered += processing.PacketJobsOffered
	totals.CPUDropped += processing.PacketJobsDropped
	for _, backend := range s.backends {
		processing := backend.server.HostStats()
		totals.CPUOffered += processing.PacketJobsOffered
		totals.CPUDropped += processing.PacketJobsDropped
	}
	return totals
}
