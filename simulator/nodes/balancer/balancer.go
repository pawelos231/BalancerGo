// Package balancer models L4 forwarding. Its methods belong to the engine's
// owner goroutine; HTTP handlers must enqueue commands instead of calling them.
package balancer

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"load-balancer/algorithms"
	"load-balancer/engine"
	measurements "load-balancer/internal/control-plane/measurements"
	"load-balancer/internal/host"
	packetmodel "load-balancer/internal/network/packet"
	backendstate "load-balancer/nodes/balancer/internal/backend"
	"load-balancer/nodes/balancer/internal/connections"
	hostwork "load-balancer/nodes/balancer/internal/host"
	"load-balancer/nodes/client"
	"load-balancer/nodes/server"
)

const CleanupInterval = 5 * time.Second

type LoadBalancer struct {
	cpu         hostwork.Processor[packetWorkContext, probeWorkContext, reportWorkContext]
	connections connections.Table
	health      backendstate.Checks

	timeouts               TimeoutConfig
	servers                []*server.Server
	Mode                   LBMode
	algo                   algorithms.Algorithm
	chaos                  ChaosConfig
	engine                 *engine.Engine
	rng                    *rand.Rand
	backendOutputs         map[*server.Server]*PacketOutput
	cleanup                engine.EventID
	delayedPackets         map[engine.EventID]packetForwardContext
	delayedProbes          map[engine.EventID]probeForwardContext
	probeObserver          func(string, measurements.ProbeObservation)
	controlProbeObserver   func(*server.Server, measurements.Probe)
	resourceReportObserver func(string, measurements.Observation)
	routeObserver          func(packetmodel.ClientKey, string)
	nextBackendLifetime    uint64
	closed                 bool
}

func NewLoadBalancer(
	e *engine.Engine,
	mode LBMode,
	algo algorithms.Algorithm,
	rng *rand.Rand,
) *LoadBalancer {
	if e == nil || algo == nil || rng == nil {
		panic("balancer: engine, algorithm and RNG are required")
	}
	lb := &LoadBalancer{
		engine: e, Mode: mode, algo: algo, rng: rng,
		connections:    connections.New(),
		backendOutputs: make(map[*server.Server]*PacketOutput),
		timeouts: TimeoutConfig{
			HalfOpen:    DefaultLBHalfOpenIdleTimeout,
			Established: DefaultLBEstablishedIdleTimeout,
			Closing:     DefaultLBClosingIdleTimeout,
			Reset:       DefaultLBResetIdleTimeout,
		},
	}
	lb.cpu = hostwork.New[packetWorkContext, probeWorkContext, reportWorkContext](
		e, lb, host.DefaultConfig(),
	)
	lb.health = backendstate.NewChecks(e, lb)
	lb.scheduleCleanup()
	return lb
}

func (lb *LoadBalancer) AddClient(cl *client.Client, output *PacketOutput) error {
	if lb.closed {
		return errors.New("balancer: cannot add client")
	}
	return lb.connections.AddClient(cl, output)
}

// HasClient checks the exact instance with a pointer hash instead of hashing its tuple.
// A replaced client fails this check even when its tuple matches the new client's key.
func (lb *LoadBalancer) HasClient(cl *client.Client) bool {
	return !lb.closed && lb.connections.HasClient(cl)
}

func (lb *LoadBalancer) GetClient(key packetmodel.ClientKey) *client.Client {
	return lb.connections.GetClient(key)
}

// BackendForClient reads one route without copying the whole connection table.
func (lb *LoadBalancer) BackendForClient(key packetmodel.ClientKey) string {
	if backend := lb.connections.Backend(key); backend != nil {
		return backend.ID
	}
	return ""
}

// BackendEndpointForClient reads the pinned instance, including a retired backend.
// A replacement with the same ID must not change an existing route's wire headers.
func (lb *LoadBalancer) BackendEndpointForClient(key packetmodel.ClientKey) (address string, port uint16, found bool) {
	if backend := lb.connections.Backend(key); backend != nil {
		return backend.Address, backend.Port, true
	}
	return "", 0, false
}

// SetRouteObserver reports a newly pinned route without changing packet handling.
func (lb *LoadBalancer) SetRouteObserver(observe func(packetmodel.ClientKey, string)) {
	lb.routeObserver = observe
}

func (lb *LoadBalancer) AddServer(srv *server.Server, output *PacketOutput) error {
	if lb.closed || srv == nil || !output.ValidFor(OutputToBackend) {
		return errors.New("balancer: cannot add server")
	}
	for _, existing := range lb.servers {
		if existing == srv || existing.ID == srv.ID {
			return fmt.Errorf("balancer: duplicate server: %s", srv.ID)
		}
	}
	if lb.nextBackendLifetime == ^uint64(0) {
		panic("balancer: backend lifetime overflow")
	}
	lb.nextBackendLifetime++
	lb.servers = append(lb.servers, srv)
	lb.backendOutputs[srv] = output
	lb.health.Register(srv, lb.nextBackendLifetime)
	return nil
}

// SetBackendDraining controls new mappings without interrupting pinned traffic.
// Health remains the result of the most recent probe, independent of this policy.
func (lb *LoadBalancer) SetBackendDraining(srv *server.Server, draining bool) {
	check := lb.health.Get(srv)
	if check == nil || check.Draining == draining {
		return
	}
	check.Draining = draining
	if draining {
		srv.StartDrain()
	} else {
		srv.StopDrain()
	}
}

// RetireServer removes a backend from new selection and stops its local work.
// Existing routes and their outputs stay pinned until ordinary mapping cleanup.
func (lb *LoadBalancer) RetireServer(srv *server.Server) {
	check := lb.health.Get(srv)
	if check == nil {
		return
	}
	lb.health.Retire(srv)
	for index, backend := range lb.servers {
		if backend == srv {
			copy(lb.servers[index:], lb.servers[index+1:])
			lb.servers[len(lb.servers)-1] = nil
			lb.servers = lb.servers[:len(lb.servers)-1]
			break
		}
	}
	srv.Shutdown()
	if lb.connections.Count(srv) == 0 {
		lb.connections.DropEmptyBackend(srv)
		delete(lb.backendOutputs, srv)
	}
}

func (lb *LoadBalancer) HandleClientPacket(pkt *packetmodel.Packet) {
	if lb.closed || pkt == nil || pkt.Key == nil {
		return
	}

	registration := lb.connections.RegistrationForKey(pkt.Key)
	cl, connection := registration.Client, registration.Connection

	lb.cpu.SubmitPacket(balancerClientPacketWork, packetWorkContext{
		packet: pkt, client: cl, connection: connection,
	})
}

// processClientPacket changes routing state only after the host has finished its work.
func (lb *LoadBalancer) processClientPacket(
	pkt *packetmodel.Packet,
	registration connections.Registration,
) {
	cl, connection := registration.Client, registration.Connection
	srv := registration.Server
	baseFlags := pkt.Flag &^ (packetmodel.FlagECE | packetmodel.FlagCWR)

	if srv == nil && baseFlags == packetmodel.FlagSYN && connections.SupportedPacket(pkt, false) {
		var err error
		srv, err = lb.Route(cl)
		if err != nil {
			return
		} // The client's virtual timeout handles this.
		// The route observer may have cleared or replaced this tuple's mapping.
		connection = lb.connections.RegistrationForKey(pkt.Key).Connection
	}

	if srv == nil {
		return
	}

	connection.Observe(pkt, false, lb.engine.Now())

	lb.forward(lb.backendOutputs[srv], pkt, cl, connection)
}

func (lb *LoadBalancer) HandleServerPacket(srv *server.Server, pkt *packetmodel.Packet) {
	if lb.closed || pkt == nil || pkt.Key == nil || lb.health.Get(srv) == nil {
		return
	}

	registration := lb.connections.RegistrationForKey(pkt.Key)
	cl, connection := registration.Client, registration.Connection
	lb.cpu.SubmitPacket(balancerServerPacketWork, packetWorkContext{
		packet: pkt, client: cl, connection: connection, server: srv,
	})
}

func (lb *LoadBalancer) processServerPacket(
	srv *server.Server,
	pkt *packetmodel.Packet,
	registration connections.Registration,
) {
	if registration.Server != srv || lb.health.Get(srv) == nil {
		return
	}
	cl, connection := registration.Client, registration.Connection
	connection.Observe(pkt, true, lb.engine.Now())
	lb.forward(registration.Output, pkt, cl, connection)
}

// Chaos acts before admission to the chosen output's network queue.
func (lb *LoadBalancer) forward(
	output *PacketOutput,
	pkt *packetmodel.Packet,
	cl *client.Client,
	connection *connections.State,
) {
	if output == nil {
		return
	}
	if lb.rng.Float64() < lb.chaos.PacketDropRate {
		return
	}
	if lb.chaos.Latency == 0 {
		output.Transmit(pkt, cl)
		return
	}

	id := lb.engine.ScheduleAfter(lb.chaos.Latency, lb, balancerPacketEvent)
	if id != 0 {
		if lb.delayedPackets == nil {
			lb.delayedPackets = make(map[engine.EventID]packetForwardContext)
		}
		lb.delayedPackets[id] = packetForwardContext{
			output: output, packet: pkt, client: cl, connection: connection,
		}
	}
}

// Control probes use the same configured loss and delay as TCP packets.
func (lb *LoadBalancer) forwardProbe(
	srv *server.Server,
	check *backendstate.Check,
	probe measurements.Probe,
	send func(measurements.Probe),
) {
	if lb.rng.Float64() < lb.chaos.PacketDropRate {
		return
	}
	if lb.chaos.Latency == 0 {
		send(probe)
		return
	}
	id := lb.engine.ScheduleAfter(lb.chaos.Latency, lb, balancerProbeEvent)
	if id != 0 {
		if lb.delayedProbes == nil {
			lb.delayedProbes = make(map[engine.EventID]probeForwardContext)
		}
		lb.delayedProbes[id] = probeForwardContext{
			server: srv, check: check, probe: probe, send: send,
		}
	}
}

func (lb *LoadBalancer) Route(cl *client.Client) (*server.Server, error) {
	key := cl.Key()
	if mapped := lb.connections.Backend(key); mapped != nil {
		return mapped, nil
	}
	// Preserve registration order. Each candidate index matches its backend below.
	// For example, filtering the middle host leaves the first and third in that order.
	candidates := make([]algorithms.Candidate, 0, len(lb.servers))
	backends := make([]*server.Server, 0, len(lb.servers))

	for _, srv := range lb.servers {
		check := lb.health.Get(srv)
		if check.AppliedWeight() == 0 {
			continue
		}

		candidates = append(candidates, algorithms.Candidate{
			ID:                srv.ID,
			Weight:            check.Weights.Proposed,
			MaxConnections:    check.MaxConnections,
			MappedConnections: uint32(lb.connections.Count(srv)),
		})
		backends = append(backends, srv)
	}

	context := algorithms.SelectionContext{FlowKey: key}
	selected, err := lb.algo.Pick(context, candidates)
	if err != nil {
		return nil, err
	}
	if selected < 0 || selected >= len(backends) {
		return nil, errors.New("balancer: algorithm selected an unknown backend")
	}

	srv := backends[selected]
	// Reserve the mapping now, so the next choice sees it before any SYN-ACK.
	lb.connections.Pin(cl, srv, lb.engine.Now())
	if lb.routeObserver != nil {
		lb.routeObserver(key, srv.ID)
	}
	return srv, nil
}

// forgetRoute releases only the mapping owned by this LB.
func (lb *LoadBalancer) forgetRoute(key packetmodel.ClientKey) {
	if srv := lb.connections.Forget(key); srv != nil && lb.health.Get(srv) == nil && lb.connections.Count(srv) == 0 {
		lb.connections.DropEmptyBackend(srv)
		delete(lb.backendOutputs, srv)
	}
}

func (lb *LoadBalancer) GetServers() []*server.Server {
	return append([]*server.Server(nil), lb.servers...)
}

func (lb *LoadBalancer) GetConnectionTable() map[*server.Server][]*client.Client {
	return lb.connections.Snapshot()
}

// ClearConnectionTable drops LB mappings while leaving endpoints and registrations intact.
func (lb *LoadBalancer) ClearConnectionTable() {
	lb.connections.ClearRoutes()
}

// PreparedAlgorithm binds a selector before a configuration commit starts.
type PreparedAlgorithm struct {
	algorithm algorithms.Algorithm
	lb        *LoadBalancer
}

func (lb *LoadBalancer) PrepareAlgorithm(algo algorithms.Algorithm) PreparedAlgorithm {
	if algo == nil {
		panic("balancer: nil algorithm")
	}
	return PreparedAlgorithm{lb: lb, algorithm: algo}
}

// Apply affects future mappings without changing routes or calling the selector.
func (update PreparedAlgorithm) Apply() {
	update.lb.algo = update.algorithm
}

func (lb *LoadBalancer) SetAlgorithm(algo algorithms.Algorithm) {
	lb.PrepareAlgorithm(algo).Apply()
}

func (lb *LoadBalancer) GetAlgorithm() algorithms.Algorithm { return lb.algo }

func (lb *LoadBalancer) SetChaosConfig(config *ChaosConfig) {
	if config == nil {
		lb.chaos = ChaosConfig{}
		return
	}
	if config.Latency < 0 || !(config.PacketDropRate >= 0 && config.PacketDropRate <= 1) {
		panic("balancer: invalid chaos configuration")
	}
	lb.chaos = *config
}

// scheduleCleanup checks idle mappings every five virtual seconds.
// Traffic arriving before a sweep can refresh a mapping past its nominal deadline.
func (lb *LoadBalancer) scheduleCleanup() {
	lb.cleanup = lb.engine.ScheduleAfter(CleanupInterval, lb, balancerCleanupEvent)
}

func (lb *LoadBalancer) cleanupConnections() {
	if lb.closed {
		return
	}
	// Stable ordering keeps timer actions independent of Go map iteration.
	for _, cl := range lb.connections.RegisteredClients() {
		key := cl.Key()
		if connection := lb.connections.Connection(key); connection != nil && connection.Expired(lb.engine.Now(), lb.timeouts) {
			lb.forgetRoute(key)
		}
	}
	lb.scheduleCleanup()
}

// VisitBackends reads detached values in backend registration order.
func (lb *LoadBalancer) VisitBackends(visit func(BackendView)) {
	for _, srv := range lb.servers {
		check := lb.health.Get(srv)
		state := srv.GetState()
		state.HealthTCP = check.Healthy
		state.Draining = check.Draining
		visit(BackendView{
			State: state, DeclaredWeight: check.Weights.Declared,
			NodeLifetime:   check.NodeLifetime,
			BaseWeight:     check.Weights.Base.Value(),
			ProposedWeight: check.Weights.Proposed.Value(),
			AppliedWeight:  check.AppliedWeight(),
			Probe:          check.Observation(),
			ResourceReport: check.ResourceReport,
		})
	}
}

// VisitRoutes preserves backend order and each backend's connection order.
func (lb *LoadBalancer) VisitRoutes(visit func(string, packetmodel.ClientKey)) {
	lb.connections.VisitRoutes(lb.servers, visit)
}

func (lb *LoadBalancer) Shutdown() {
	if lb.closed {
		return
	}
	lb.closed = true
	lb.health.BeginShutdown()
	lb.probeObserver = nil
	lb.controlProbeObserver = nil
	lb.resourceReportObserver = nil
	lb.cpu.Stop()
	lb.engine.Cancel(lb.cleanup)
	lb.ClearConnectionTable()
	lb.health.Stop()
	lb.connections.Clear()
	clear(lb.backendOutputs)
	lb.servers = nil
}
