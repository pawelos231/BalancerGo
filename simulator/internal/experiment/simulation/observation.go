package simulation

import (
	"strings"
	"time"

	"load-balancer/algorithms"
	measurements "load-balancer/internal/control-plane/measurements"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/host"
	network "load-balancer/internal/network/links"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"load-balancer/nodes/balancer"
	"load-balancer/nodes/server"
)

// Graph namespaces preserve resource identities across observations.
const LoadBalancerNodeID = "infrastructure/lb"

func BackendNodeID(resourceID string) string { return "backend/" + resourceID }

// Info contains scalar run configuration and measurements at the current time.
// It owns no endpoint references, mutable collections or external representation.
type Info struct {
	LoadBalancerHost              host.Stats
	Forwarding                    network.ForwardingStats
	RTO                           tcp.RTOConfig
	CongestionControl             tcp.CongestionConfig
	DelayedACK                    tcp.DelayedACKConfig
	Close                         tcp.CloseConfig
	LoadBalancerID                string
	Algorithm                     string
	WeightPolicy                  string // Base-weight source: manual or auto.
	Mode                          balancer.LBMode
	Payload                       PayloadProgress
	ConfigurationRevision         uint64 // Committed world settings, independent of telemetry revisions.
	Now                           time.Duration
	EndTime                       time.Duration
	SnapshotInterval              time.Duration
	Speed                         float64
	Seed                          int64
	ReceiveBufferBytes            int
	MSSBytes                      int
	ClientIdleTimeout             time.Duration
	BackendHalfOpenIdleTimeout    time.Duration
	BackendEstablishedIdleTimeout time.Duration
	LBHalfOpenIdleTimeout         time.Duration
	LBEstablishedIdleTimeout      time.Duration
	LBClosingIdleTimeout          time.Duration
	LBResetIdleTimeout            time.Duration
	EventsExecuted                uint64
	PendingEvents                 int
	ScheduledClients              int
	CreatedClients                int
	ActiveSources                 int
	CreatedTransferClients        int
	ScheduledTransferClients      int
	CompletedStreams              int
	ClosedClients                 int
	CompletedPayloadBytes         uint64
	SACKEnabled                   bool
	WindowScaling                 bool
	Recovery                      string
	ECNEnabled                    bool
}

type ClientObservation struct {
	Config                           scenariomodels.ClientConfig
	State                            tcp.ClientState
	ToLoadBalancer, FromLoadBalancer network.Stats
	ID, GroupID                      string
	BackendID                        string
	Index                            int
	CreatedAt, EndedAt               time.Duration
	Active, Completed                bool
}

type BackendObservation struct {
	State                            server.State
	ResourceReport                   measurements.Observation
	ToLoadBalancer, FromLoadBalancer network.Stats
	Probe                            measurements.ProbeObservation
	DeclaredWeight                   algorithms.Weight
	NodeLifetime                     uint64
	BaseWeight                       float64
	ProposedWeight                   float64
	AppliedWeight                    float64
	Capacity                         *scenariomodels.CapacityExplanation
}

type RouteObservation struct {
	BackendID string
	Key       packetmodel.ClientKey
}

type LinkObservation struct {
	DirectReturn       bool
	Config             scenariomodels.LinkConfig
	Stats              network.Stats
	ID, Source, Target string
}

type IngressInputObservation struct {
	Stats    network.Stats
	ID, Side string
	Capacity int
}

type IngressObservation struct {
	Inputs [2]IngressInputObservation
	Config scenariomodels.LinkConfig
	Stats  network.Stats
}

func (s *World) Info() Info {
	return Info{
		LoadBalancerID: s.configuration.LoadBalancer.ID, Algorithm: s.algorithm, Mode: s.lb.Mode,
		WeightPolicy:          s.fixed.BaseWeights.Policy,
		ConfigurationRevision: s.configurationRevision(),
		Now:                   s.engine.Now(), EndTime: s.engine.EndTime(),
		SnapshotInterval: s.fixed.Execution.SnapshotInterval,
		Speed:            s.fixed.Execution.Speed, Seed: s.fixed.Execution.Seed,
		ReceiveBufferBytes: s.fixed.TCP.ReceiveBufferBytes,
		MSSBytes:           s.fixed.TCP.MSSBytes,
		SACKEnabled:        s.fixed.TCP.SACKEnabled,
		WindowScaling:      s.fixed.TCP.WindowScaling,
		Recovery:           s.fixed.TCP.Recovery,
		ECNEnabled:         s.fixed.TCP.ECNEnabled,
		DelayedACK:         configuredDelayedACK(s.fixed.TCP.DelayedACK),
		CongestionControl: tcp.CongestionConfig{
			Mode:                           tcp.CongestionMode(s.fixed.TCP.CongestionControl.Mode),
			FastRetransmit:                 s.fixed.TCP.CongestionControl.FastRetransmit,
			CubicFastConvergence:           s.fixed.TCP.CongestionControl.CubicFastConvergence,
			InitialWindowSegments:          s.fixed.TCP.CongestionControl.InitialWindowSegments,
			MaximumWindowSegments:          s.fixed.TCP.CongestionControl.MaximumWindowSegments,
			InitialSlowStartThresholdBytes: s.fixed.TCP.CongestionControl.InitialSlowStartThresholdBytes,
		},
		RTO:                           configuredRTO(s.fixed.TCP.RTO),
		Close:                         configuredClose(s.fixed.TCP.Close),
		ClientIdleTimeout:             s.fixed.TCP.ClientIdleTimeout,
		BackendHalfOpenIdleTimeout:    s.fixed.TCP.BackendHalfOpenIdleTimeout,
		BackendEstablishedIdleTimeout: s.fixed.TCP.BackendEstablishedIdleTimeout,
		LBHalfOpenIdleTimeout:         s.configuration.LoadBalancer.HalfOpenIdleTimeout,
		LBEstablishedIdleTimeout:      s.configuration.LoadBalancer.EstablishedIdleTimeout,
		LBClosingIdleTimeout:          s.configuration.LoadBalancer.ClosingIdleTimeout,
		LBResetIdleTimeout:            s.configuration.LoadBalancer.ResetIdleTimeout,
		EventsExecuted:                s.engine.EventsExecuted(), PendingEvents: s.engine.Pending(),
		ScheduledClients: s.scheduledClients, CreatedClients: s.createdClients,
		ActiveSources:          s.createdClients - s.closedSources,
		CreatedTransferClients: s.createdTransferClients, ScheduledTransferClients: s.scheduledTransferClients,
		CompletedStreams: s.completedStreams, ClosedClients: s.closedClients,
		CompletedPayloadBytes: s.completedPayloadBytes, Payload: s.payload,
		Forwarding:       s.egress.Stats(),
		LoadBalancerHost: s.lb.HostStats(),
	}
}

// VisitClients follows creation order and includes historical closed clients.
func (s *World) VisitClients(visit func(ClientObservation)) {
	for _, runtime := range s.clients {
		visit(ClientObservation{
			ID: runtime.ID, GroupID: runtime.GroupID, Index: runtime.Index, Config: runtime.Config,
			State: runtime.Client.GetState(), Active: !runtime.Client.IsTerminated(),
			Completed: runtime.Client.StreamCompleted(),
		})
	}
}

// VisitBackends follows active backend registration order.
func (s *World) VisitBackends(visit func(BackendObservation)) {
	s.lb.VisitBackends(func(backend balancer.BackendView) {
		visit(BackendObservation{
			State: backend.State, DeclaredWeight: backend.DeclaredWeight,
			NodeLifetime:     backend.NodeLifetime,
			BaseWeight:       backend.BaseWeight,
			ProposedWeight:   backend.ProposedWeight,
			AppliedWeight:    backend.AppliedWeight,
			Probe:            backend.Probe,
			ResourceReport:   backend.ResourceReport,
			Capacity:         scenariomodels.CloneCapacity(s.backends[backend.State.ID].capacity),
			ToLoadBalancer:   s.backends[backend.State.ID].returnLink.Stats(),
			FromLoadBalancer: s.backends[backend.State.ID].output.Stats(),
		})
	})
}

// VisitRoutes follows backend registration, then connection table order.
func (s *World) VisitRoutes(visit func(RouteObservation)) {
	s.lb.VisitRoutes(func(backendID string, key packetmodel.ClientKey) {
		visit(RouteObservation{BackendID: backendID, Key: key})
	})
}

// VisitLinks includes historical links and follows their construction order.
func (s *World) VisitLinks(visit func(LinkObservation)) {
	for _, link := range s.links {
		visit(LinkObservation{
			ID: link.ID, Source: link.Source, Target: link.Target,
			DirectReturn: s.directReturn() && ((link.Source == LoadBalancerNodeID && strings.HasPrefix(link.Target, "client/")) ||
				(link.Target == LoadBalancerNodeID && strings.HasPrefix(link.Source, "backend/"))),
			Config: s.observedLinkConfig(link.Link.Config()), Stats: link.Stats(),
		})
	}
}

func (s *World) Ingress() IngressObservation {
	if s.ingress == nil {
		return IngressObservation{}
	}
	config := s.ingress.Config()
	return IngressObservation{
		Config: s.observedLinkConfig(config), Stats: s.ingress.Stats(),
		Inputs: [2]IngressInputObservation{
			{ID: "ingress/clients", Side: "clients", Capacity: config.QueueCapacity, Stats: s.clientIngress.Stats()},
			{ID: "ingress/backends", Side: "backends", Capacity: config.QueueCapacity, Stats: s.backendIngress.Stats()},
		},
	}
}
