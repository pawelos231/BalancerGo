package simulation

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"load-balancer/algorithms"
	"load-balancer/engine"
	"load-balancer/internal/control-plane"
	measurements "load-balancer/internal/control-plane/measurements"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/host"
	network "load-balancer/internal/network/links"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"load-balancer/internal/randomness"
	"load-balancer/nodes/balancer"
)

// World owns the protocol endpoints, network and virtual-time measurements.
// All access, including observation, belongs to one owner goroutine.
type World struct {
	controlHistory   controlplane.HistoryRing
	fixed            scenariomodels.NormalizedFixedConfig
	configuration    scenariomodels.NormalizedState
	controlSummary   controlplane.Summary
	traffic          trafficSampler
	links            []namedLink
	clientGroupOrder []*runtimeClientGroup
	clients          []runtimeClient
	observations     ObservationCallbacks

	algorithm         string
	payload           PayloadProgress
	controlGlobalHold controlplane.Reason
	engine            *engine.Engine
	timeline          *timelineRuntime
	lb                *balancer.LoadBalancer
	randomGenerators  *randomness.RandomGenerators
	algorithmRNG      *rand.Rand

	egress            *network.Egress
	returnEgress      *network.Egress
	directClients     map[*packetmodel.ClientKey]*directReturnPath
	ingress           *network.Ingress
	clientReceiver    *network.Ingress
	backendReceiver   *network.Ingress
	clientIngress     *network.Input
	backendIngress    *network.Input
	backends          map[string]*runtimeBackend
	clientGroups      map[string]*runtimeClientGroup
	retiredCPUOffered uint64
	retiredCPUDropped uint64

	scheduledClients         int
	createdClients           int
	createdTransferClients   int
	scheduledTransferClients int
	completedStreams         int
	closedClients            int
	closedSources            int
	completedPayloadBytes    uint64
	cpuAvailability          map[string]*cpuAvailabilityRuntime
	backendAvailability      map[string]*backendAvailabilityRuntime
	resourceReports          *measurements.Config
	controlPlane             *controlPlaneRuntime
	nextControlProbeID       uint64 // Never reused across controller replacements or backend lifetimes.
	controlBackends          map[string]*controlBackendState
	stopped                  bool
}

// namedLink identifies a physical path and its optional LB output.
// Managed outputs supply queue counters; incoming links keep their own FIFO.
type namedLink struct {
	ID     string
	Source string
	Target string
	Link   *network.Link
	Output *network.Output
}

// Stats includes the queue owned by the LB when this is an outgoing link.
func (link namedLink) Stats() network.Stats {
	if link.Output != nil {
		return link.Output.Stats()
	}
	return link.Link.Stats()
}

// newWorld installs timeline reservations before scheduling any client births.
func newWorld(
	fixed scenariomodels.NormalizedFixedConfig,
	initial scenariomodels.NormalizedState,
	timeline *timelineRuntime,
	reservations []clientGroupReservation,
	backends []preparedBackend,
) *World {
	execution := fixed.Execution
	e := engine.New(execution.Duration)
	e.MaxEvents = execution.MaxEvents

	s := &World{
		fixed:            fixed,
		configuration:    initial,
		timeline:         timeline,
		algorithm:        initial.LoadBalancer.Algorithm,
		engine:           e,
		randomGenerators: randomness.NewRandomGenerators(execution.Seed),
		backends:         make(map[string]*runtimeBackend, len(initial.Backends)),
	}
	s.algorithmRNG = s.randomGenerators.Stream("algorithm", randomness.Selection)

	s.lb = balancer.NewLoadBalancer(
		e,
		configuredForwardingMode(fixed.LoadBalancer.ForwardingMode),
		s.newRoutingAlgorithm(initial.LoadBalancer),
		s.randomGenerators.Stream("balancer", randomness.PacketLoss),
	)
	s.lb.SetHealthCheckConfig(measurements.HealthCheckConfig{
		Interval:         fixed.HealthChecks.Interval,
		Timeout:          fixed.HealthChecks.Timeout,
		FailureThreshold: fixed.HealthChecks.FailureThreshold,
		SuccessThreshold: fixed.HealthChecks.SuccessThreshold,
	})
	s.lb.SetMappingTimeouts(configuredMappingTimeouts(initial.LoadBalancer))
	s.lb.SetHostConfig(s.cpuHostConfig(s.loadBalancerCPUID(), configuredHost(initial.LoadBalancer.Host)))
	s.egress = network.NewEgressWithPolicy(e, initial.LoadBalancer.ForwardingBitsPerSecond, network.TXPolicy(fixed.LoadBalancer.EgressPolicy))
	if interfaces := initial.LoadBalancer.Interfaces; interfaces != nil {
		s.egress.EnableInterfaces(
			configuredLink(interfaces.Client.TX, s.timeline.plan),
			configuredLink(interfaces.Backend.TX, s.timeline.plan),
			s.randomGenerators.Stream("interface/client/tx", randomness.Congestion),
			s.randomGenerators.Stream("interface/backend/tx", randomness.Congestion),
		)
	}
	if s.lb.Mode != balancer.LBModeNAT {
		s.returnEgress = network.NewAccessEgress(e)
		s.directClients = make(map[*packetmodel.ClientKey]*directReturnPath)
	}

	// Two input queues share one physical receiver before LB processing.
	if interfaces := initial.LoadBalancer.Interfaces; interfaces != nil {
		s.connectSeparateIngress(*interfaces)
	} else {
		s.connectIngress(initial.LoadBalancer.Ingress)
	}
	for _, backend := range backends {
		s.addBackend(backend)
	}

	s.initializeClients(reservations)
	s.SampleTraffic()
	return s
}

// A policy switch starts a fresh cycle; random selectors keep their own cached streams.
func (s *World) newRoutingAlgorithm(config scenariomodels.NormalizedLoadBalancerConfig) algorithms.Algorithm {
	switch config.Algorithm {
	case "roundRobin":
		return &algorithms.RoundRobin{}
	case "random":
		return &algorithms.Random{RNG: s.algorithmRNG}
	case "weightedRoundRobin":
		return &algorithms.WeightedRoundRobin{}
	case "leastConnections":
		return &algorithms.LeastConnections{}
	case "weightedLeastConnections":
		return &algorithms.WeightedLeastConnections{}
	case "powerOfTwoChoices":
		return &algorithms.PowerOfTwoChoices{
			RNG: s.randomGenerators.Stream("algorithm/power-of-two-choices", randomness.Selection),
		}
	case "sourceHashing":
		return &algorithms.SourceHashing{}
	case "flowHashing":
		return &algorithms.FlowHashing{}
	case "consistentHashing":
		return &algorithms.ConsistentHashing{VirtualNodes: config.HashVirtualNodes}
	case "maglev":
		return &algorithms.Maglev{TableSize: config.MaglevTableSize}
	case "shortestExpectedDelay":
		return &algorithms.ShortestExpectedDelay{}
	case "neverQueue":
		return &algorithms.NeverQueue{}
	default:
		panic("simulation: unvalidated routing algorithm: " + config.Algorithm)
	}
}

// Advance executes events through until, checking cancellation between batches.
func (s *World) Advance(ctx context.Context, until time.Duration) error {
	for {
		reached, err := s.AdvanceBatch(ctx, until)
		if err != nil || reached {
			return err
		}
	}
}

// AdvanceBatch executes up to 4096 events, then gives control back to the caller.
// A false result means more events remain before until, including at the same time.
func (s *World) AdvanceBatch(ctx context.Context, until time.Duration) (bool, error) {
	if s.stopped {
		return true, nil
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}

	const batchSize uint64 = 4096
	limit := s.engine.MaxEvents
	defer func() { s.engine.MaxEvents = limit }()
	executed := s.engine.EventsExecuted()
	if executed < limit && limit-executed > batchSize {
		s.engine.MaxEvents = executed + batchSize
	}

	err := s.engine.RunUntil(until)
	if errors.Is(err, engine.ErrEventLimit) && s.engine.EventsExecuted() < limit {
		return false, nil
	}
	return err == nil, err
}

// Only probabilistic signaling needs another random source; tail drop adds none.
func (s *World) configureCongestionRNG(link *network.Link, id string, config scenariomodels.LinkConfig) {
	probability := config.CongestionSignalProbability
	if (config.QueuePolicy == "threshold" || config.QueuePolicy == "sojournThreshold") && probability > 0 && probability < 1 {
		link.SetCongestionRNG(s.randomGenerators.Stream(id, randomness.Congestion))
	}
}

// addLink creates one directed path with its own settings, FIFO and RNG.
func (s *World) addLink(
	id, source, target string,
	config scenariomodels.LinkConfig,
) *network.Link {
	link := network.NewLink(
		s.engine,
		configuredLink(config, s.timeline.plan),
		s.randomGenerators.Stream(id, randomness.PacketLoss),
	)
	s.configureCongestionRNG(link, id, config)
	s.configureRandomNetworkLink(link, id, link.Config())

	s.links = append(s.links, namedLink{
		ID:     id,
		Source: source,
		Target: target,
		Link:   link,
	})
	return link
}

func configuredMappingTimeouts(config scenariomodels.NormalizedLoadBalancerConfig) balancer.TimeoutConfig {
	return balancer.TimeoutConfig{
		HalfOpen:    config.HalfOpenIdleTimeout,
		Established: config.EstablishedIdleTimeout,
		Closing:     config.ClosingIdleTimeout,
		Reset:       config.ResetIdleTimeout,
	}
}

func configuredHost(config scenariomodels.NormalizedHostConfig) host.Config {
	// Older direct AddBackend callers leave the newly added host field empty.
	if config.Cores == 0 && config.PacketProcessingTime == 0 && config.QueueCapacity == 0 {
		return host.DefaultConfig()
	}
	return host.Config{
		AvailabilityEnabled:         config.Availability.Enabled(),
		Cores:                       config.Cores,
		PacketProcessingTime:        config.PacketProcessingTime,
		PacketProcessingTimeProfile: config.PacketProcessingTimeProfile,
		QueueCapacity:               config.QueueCapacity,
	}
}

func configuredDelayedACK(config scenariomodels.NormalizedDelayedACKConfig) tcp.DelayedACKConfig {
	return tcp.DelayedACKConfig{
		Enabled:        config.Enabled,
		SegmentsPerACK: config.SegmentsPerACK,
		MaxDelay:       config.MaxDelay,
	}
}

func configuredRTO(config scenariomodels.NormalizedRTOConfig) tcp.RTOConfig {
	return tcp.RTOConfig{
		Mode: tcp.RTOMode(config.Mode), ExponentialBackoff: config.ExponentialBackoff,
		InitialTimeout: config.InitialTimeout, MinimumTimeout: config.MinimumTimeout,
		MaximumTimeout: config.MaximumTimeout,
	}
}

func configuredClose(config scenariomodels.NormalizedCloseConfig) tcp.CloseConfig {
	return tcp.CloseConfig{
		MSL: config.MSL, FinWaitTimeout: config.FinWaitTimeout, MaxFINRetries: config.MaxFINRetries,
	}
}

// connectIngress creates two waiting queues served by one shared input link.
func (s *World) connectIngress(config scenariomodels.LinkConfig) {
	link := network.NewLink(
		s.engine,
		configuredLink(config, s.timeline.plan),
		s.randomGenerators.Stream("link/infrastructure/ingress", randomness.PacketLoss),
	)
	s.configureCongestionRNG(link, "link/infrastructure/ingress", config)
	s.configureRandomNetworkLink(link, "link/infrastructure/ingress", link.Config())
	s.ingress = network.NewIngress(link)
	s.clientIngress = s.ingress.AddInput()
	s.backendIngress = s.ingress.AddInput()
}

// addOutput registers one directed path in the shared LB dispatcher.
// Its configured queue belongs to Output; the physical link has no second FIFO.
func (s *World) addOutput(
	id, source, target string,
	config scenariomodels.LinkConfig,
	direction network.TXDirection,
) *network.Output {
	link := s.addLink(id, source, target, config)
	dispatcher := s.egress
	if s.directReturn() && strings.HasPrefix(target, "client/") {
		dispatcher = s.returnEgress
	}
	output := dispatcher.AddDirectedOutput(link, direction)
	s.links[len(s.links)-1].Output = output
	return output
}

// SetAlgorithm rejects changes outside the admitted scenario timeline.
func (*World) SetAlgorithm(string) error { return ErrTimelineManualMutation }

func (s *World) Now() time.Duration     { return s.engine.Now() }
func (s *World) EndTime() time.Duration { return s.engine.EndTime() }
func (s *World) EventsExecuted() uint64 { return s.engine.EventsExecuted() }
func (s *World) PendingEvents() int     { return s.engine.Pending() }
func (s *World) ScheduleAt(
	at time.Duration,
	target engine.EventReceiver,
	kind engine.EventKind,
) engine.EventID {
	return s.engine.ScheduleAt(at, target, kind)
}
func (s *World) ScheduleAfter(
	delay time.Duration,
	target engine.EventReceiver,
	kind engine.EventKind,
) engine.EventID {
	return s.engine.ScheduleAfter(delay, target, kind)
}

// AddBackend connects a backend using the world's event and network wiring.
func (s *World) AddBackend(config scenariomodels.NormalizedBackend) {
	prepared, err := prepareBackend(config)
	if err != nil {
		panic(err)
	}
	s.addBackend(prepared)
}

// StopBackend represents a silent crash; only this backend's local state is cleared.
func (s *World) StopBackend(id string) error {
	for _, srv := range s.lb.GetServers() {
		if srv.ID == id {
			s.stopResourceReports(s.backends[id])
			srv.Shutdown()
			return nil
		}
	}
	return fmt.Errorf("balancer: server %s not found", id)
}

func (s *World) MarkBackendFailed(id string) error {
	if backend := s.backends[id]; backend != nil && backend.present {
		backend.forcedUnavailable = true
		s.applyPhysicalAvailability(backend)
		return nil
	}
	for _, srv := range s.lb.GetServers() {
		if srv.ID == id {
			srv.MarkFailed()
			return nil
		}
	}
	return fmt.Errorf("balancer: server %s not found", id)
}

func (s *World) ClearConnections() { s.lb.ClearConnectionTable() }

func (s *World) StopClient(id string) error {
	for _, runtime := range s.clients {
		if runtime.ID == id {
			runtime.Client.Shutdown()
			return nil
		}
	}
	return fmt.Errorf("simulation: client %s not found", id)
}

// Stop is the explicit exception that shuts down every endpoint and discards network work.
func (s *World) Stop() {
	if s.stopped {
		return
	}
	s.stopped = true
	s.observations = ObservationCallbacks{}
	s.lb.SetRouteObserver(nil)
	s.stopControlPlane()

	for _, runtime := range s.clients {
		runtime.Client.Shutdown()
	}
	for _, backend := range s.lb.GetServers() {
		s.stopResourceReports(s.backends[backend.ID])
		backend.Shutdown()
	}
	s.lb.Shutdown()

	// Drop arrivals, queued packets and periodic callbacks together.
	s.engine.Clear()
	s.clientGroups = nil
	s.clientGroupOrder = nil
	for _, link := range s.links {
		if link.Output != nil {
			link.Output.DiscardPending()
		}
		link.Link.DiscardPending()
	}
	if s.ingress != nil {
		s.ingress.DiscardPending()
	} else {
		s.clientReceiver.DiscardPending()
		s.backendReceiver.DiscardPending()
	}
	s.egress.DiscardPending()
	if s.returnEgress != nil {
		s.returnEgress.DiscardPending()
	}
}
