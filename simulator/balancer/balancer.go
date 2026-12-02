// Package balancer models L4 forwarding. Its methods belong to the engine's
// owner goroutine; HTTP handlers must enqueue commands instead of calling them.
package balancer

import (
	"errors"
	"fmt"
	"load-balancer/algorithms"
	"load-balancer/client"
	"load-balancer/engine"
	"load-balancer/host"
	"load-balancer/model"
	"load-balancer/server"
	"load-balancer/telemetry"
	"math/rand"
	"time"
)

const CleanupInterval = 5 * time.Second

type LoadBalancer struct {
	packetWork  host.WorkStore[packetWorkContext]
	probeWork   host.WorkStore[probeWorkContext]
	reportWork  host.WorkStore[reportWorkContext]
	controlWork host.WorkStore[controlWorkContext]

	timeouts               TimeoutConfig
	healthConfig           model.HealthCheckConfig
	servers                []*server.Server
	clientOrder            []*client.Client
	Mode                   model.LBMode
	algo                   algorithms.Algorithm
	chaos                  model.ChaosConfig
	engine                 *engine.Engine
	processor              *host.Host
	rng                    *rand.Rand
	connTable              map[*server.Server][]*client.Client
	clients                map[model.ClientKey]*client.Client
	clientsByKeyRef        map[*model.ClientKey]clientRegistration
	byKey                  map[model.ClientKey]*server.Server
	connections            map[model.ClientKey]*connectionState
	clientOutputs          map[model.ClientKey]*PacketOutput
	backendOutputs         map[*server.Server]*PacketOutput
	health                 map[*server.Server]*healthCheck
	cleanup                engine.EventID
	delayedPackets         map[engine.EventID]packetForwardContext
	delayedProbes          map[engine.EventID]probeForwardContext
	probeObserver          func(string, telemetry.ProbeObservation)
	resourceReportObserver func(string, telemetry.Observation)
	routeObserver          func(model.ClientKey, string)
	nextBackendLifetime    uint64
	closed                 bool
	healthStarted          bool
}

func NewLoadBalancer(e *engine.Engine, mode model.LBMode, algo algorithms.Algorithm, rng *rand.Rand) *LoadBalancer {
	if e == nil || algo == nil || rng == nil {
		panic("balancer: engine, algorithm and RNG are required")
	}
	lb := &LoadBalancer{
		engine: e, Mode: mode, algo: algo, rng: rng,
		processor:       host.New(e, host.DefaultConfig()),
		clients:         make(map[model.ClientKey]*client.Client),
		clientsByKeyRef: make(map[*model.ClientKey]clientRegistration),
		connTable:       make(map[*server.Server][]*client.Client),
		byKey:           make(map[model.ClientKey]*server.Server),
		connections:     make(map[model.ClientKey]*connectionState),
		clientOutputs:   make(map[model.ClientKey]*PacketOutput),
		backendOutputs:  make(map[*server.Server]*PacketOutput),
		health:          make(map[*server.Server]*healthCheck),
		healthConfig:    model.DefaultHealthCheckConfig(),
		timeouts: TimeoutConfig{
			HalfOpen:    model.DefaultLBHalfOpenIdleTimeout,
			Established: model.DefaultLBEstablishedIdleTimeout,
			Closing:     model.DefaultLBClosingIdleTimeout,
			Reset:       model.DefaultLBResetIdleTimeout,
		},
	}
	lb.scheduleCleanup()
	return lb
}

func (lb *LoadBalancer) AddClient(cl *client.Client, output *PacketOutput) error {
	if lb.closed || cl == nil || cl.IsTerminated() || !output.validFor(OutputToClient) {
		return errors.New("balancer: cannot add client")
	}

	key := cl.Key()
	if lb.byKey[key] != nil {
		return fmt.Errorf("balancer: duplicate client key: %v", key)
	}

	previous := lb.clients[key]
	if previous != nil {
		// A replaced client must stop passing pending delivery checks immediately.
		delete(lb.clientsByKeyRef, previous.KeyRef())
	}
	lb.clients[key] = cl
	lb.clientsByKeyRef[cl.KeyRef()] = clientRegistration{
		client: cl, server: lb.byKey[key], connection: lb.connections[key],
	}
	lb.setClientOutput(key, output)
	if previous != nil {
		for i, existing := range lb.clientOrder {
			if existing == previous {
				lb.clientOrder[i] = cl
				return nil
			}
		}
	}
	lb.clientOrder = append(lb.clientOrder, cl)
	return nil
}

// HasClient checks the exact instance with a pointer hash instead of hashing its tuple.
// A replaced client fails this check even when its tuple matches the new client's key.
func (lb *LoadBalancer) HasClient(cl *client.Client) bool {
	return !lb.closed && cl != nil && lb.clientsByKeyRef[cl.KeyRef()].client == cl
}

func (lb *LoadBalancer) GetClient(key model.ClientKey) *client.Client { return lb.clients[key] }

// BackendForClient reads one route without copying the whole connection table.
func (lb *LoadBalancer) BackendForClient(key model.ClientKey) string {
	if backend := lb.byKey[key]; backend != nil {
		return backend.ID
	}
	return ""
}

// SetRouteObserver reports a newly pinned route without changing packet handling.
func (lb *LoadBalancer) SetRouteObserver(observe func(model.ClientKey, string)) {
	lb.routeObserver = observe
}

func (lb *LoadBalancer) AddServer(srv *server.Server, output *PacketOutput) error {
	if lb.closed || srv == nil || !output.validFor(OutputToBackend) {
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
	check := &healthCheck{
		lb:             lb,
		server:         srv,
		nodeLifetime:   lb.nextBackendLifetime,
		healthy:        true,
		draining:       srv.Draining,
		maxConnections: srv.MaxConnections,
	}
	lb.health[srv] = check
	lb.healthStarted = true
	lb.scheduleHealthCheck(srv, check)
	return nil
}

// SetBackendDraining controls new mappings without interrupting pinned traffic.
// Health remains the result of the most recent probe, independent of this policy.
func (lb *LoadBalancer) SetBackendDraining(srv *server.Server, draining bool) {
	check := lb.health[srv]
	if check == nil || check.draining == draining {
		return
	}
	check.draining = draining
	if draining {
		srv.StartDrain()
	} else {
		srv.StopDrain()
	}
}

// RetireServer removes a backend from new selection and stops its local work.
// Existing routes and their outputs stay pinned until ordinary mapping cleanup.
func (lb *LoadBalancer) RetireServer(srv *server.Server) {
	check := lb.health[srv]
	if check == nil {
		return
	}
	lb.engine.Cancel(check.tick)
	lb.engine.Cancel(check.timeout)
	check.pendingProbeID = 0
	check.probeSender = nil
	delete(lb.health, srv)
	for index, backend := range lb.servers {
		if backend == srv {
			copy(lb.servers[index:], lb.servers[index+1:])
			lb.servers[len(lb.servers)-1] = nil
			lb.servers = lb.servers[:len(lb.servers)-1]
			break
		}
	}
	srv.Shutdown()
	if len(lb.connTable[srv]) == 0 {
		delete(lb.connTable, srv)
		delete(lb.backendOutputs, srv)
	}
}

func (lb *LoadBalancer) HandleClientPacket(pkt *model.Packet) {
	if lb.closed || pkt == nil || pkt.Key == nil {
		return
	}

	registration := lb.registrationForKey(pkt.Key)
	cl, connection := registration.client, registration.connection

	token := lb.packetWork.Put(packetWorkContext{packet: pkt, client: cl, connection: connection})
	if !lb.processor.Submit(lb, balancerClientPacketWork, token) {
		lb.packetWork.Take(token)
	}
}

// processClientPacket changes routing state only after the host has finished its work.
func (lb *LoadBalancer) processClientPacket(
	pkt *model.Packet,
	registration clientRegistration,
) {
	cl, connection := registration.client, registration.connection
	srv := registration.server
	baseFlags := pkt.Flag &^ (model.FlagECE | model.FlagCWR)

	if srv == nil && baseFlags == model.FlagSYN && supportedMappingPacket(pkt, false) {
		var err error
		srv, err = lb.Route(cl)
		if err != nil {
			return
		} // The client's virtual timeout handles this.
		// The route observer may have cleared or replaced this tuple's mapping.
		connection = lb.registrationForKey(pkt.Key).connection
	}

	if srv == nil {
		return
	}

	connection.observe(pkt, false, lb.engine.Now())

	lb.forward(lb.backendOutputs[srv], pkt, cl, connection)
}

func (lb *LoadBalancer) HandleServerPacket(srv *server.Server, pkt *model.Packet) {
	if lb.closed || pkt == nil || pkt.Key == nil || lb.health[srv] == nil {
		return
	}

	registration := lb.registrationForKey(pkt.Key)
	cl, connection := registration.client, registration.connection
	token := lb.packetWork.Put(packetWorkContext{packet: pkt, client: cl, connection: connection, server: srv})
	if !lb.processor.Submit(lb, balancerServerPacketWork, token) {
		lb.packetWork.Take(token)
	}
}

func (lb *LoadBalancer) processServerPacket(
	srv *server.Server,
	pkt *model.Packet,
	registration clientRegistration,
) {
	if registration.server != srv || lb.health[srv] == nil {
		return
	}
	cl, connection := registration.client, registration.connection
	connection.observe(pkt, true, lb.engine.Now())
	lb.forward(registration.output, pkt, cl, connection)
}

// Chaos acts before admission to the chosen output's network queue.
func (lb *LoadBalancer) forward(
	output *PacketOutput,
	pkt *model.Packet,
	cl *client.Client,
	connection *connectionState,
) {
	if output == nil {
		return
	}
	if lb.rng.Float64() < lb.chaos.PacketDropRate {
		return
	}
	if lb.chaos.Latency == 0 {
		output.transmit(pkt, cl)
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
	check *healthCheck,
	probe model.Probe,
	send func(model.Probe),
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
	if mapped := lb.byKey[key]; mapped != nil {
		return mapped, nil
	}
	// Preserve registration order. Each candidate index matches its backend below.
	// For example, filtering the middle host leaves the first and third in that order.
	candidates := make([]algorithms.Candidate, 0, len(lb.servers))
	backends := make([]*server.Server, 0, len(lb.servers))

	for _, srv := range lb.servers {
		check := lb.health[srv]
		if check.appliedWeight() == 0 {
			continue
		}

		candidates = append(candidates, algorithms.Candidate{
			ID:                srv.ID,
			Weight:            check.weights.proposed,
			MaxConnections:    check.maxConnections,
			MappedConnections: uint32(len(lb.connTable[srv])),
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
	lb.connTable[srv] = append(lb.connTable[srv], cl)
	lb.byKey[key] = srv
	lb.connections[key] = &connectionState{
		lastActivity: lb.engine.Now(),
		phase:        stateHalfOpen,
	}
	lb.updateRegisteredRoute(key, srv, lb.connections[key])
	if lb.routeObserver != nil {
		lb.routeObserver(key, srv.ID)
	}
	return srv, nil
}

// forgetRoute releases only the mapping owned by this LB.
func (lb *LoadBalancer) forgetRoute(key model.ClientKey) {
	cl := lb.clients[key]
	if srv := lb.byKey[key]; srv != nil {
		list := lb.connTable[srv]
		for i, entry := range list {
			if entry == cl {
				copy(list[i:], list[i+1:])
				list[len(list)-1] = nil
				lb.connTable[srv] = list[:len(list)-1]
				break
			}
		}
		if lb.health[srv] == nil && len(lb.connTable[srv]) == 0 {
			delete(lb.connTable, srv)
			delete(lb.backendOutputs, srv)
		}
	}
	delete(lb.byKey, key)
	delete(lb.connections, key)
	lb.updateRegisteredRoute(key, nil, nil)
}

func (lb *LoadBalancer) GetServers() []*server.Server {
	return append([]*server.Server(nil), lb.servers...)
}

func (lb *LoadBalancer) GetConnectionTable() map[*server.Server][]*client.Client {
	result := make(map[*server.Server][]*client.Client, len(lb.connTable))
	for srv, clients := range lb.connTable {
		result[srv] = append([]*client.Client(nil), clients...)
	}
	return result
}

// ClearConnectionTable drops LB mappings while leaving endpoints and registrations intact.
func (lb *LoadBalancer) ClearConnectionTable() {
	clear(lb.connTable)
	clear(lb.byKey)
	clear(lb.connections)
	for ref, registration := range lb.clientsByKeyRef {
		registration.server = nil
		registration.connection = nil
		lb.clientsByKeyRef[ref] = registration
	}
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

func (lb *LoadBalancer) SetChaosConfig(config *model.ChaosConfig) {
	if config == nil {
		lb.chaos = model.ChaosConfig{}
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
	for _, cl := range lb.clientOrder {
		key := cl.Key()
		if connection := lb.connections[key]; connection != nil && lb.expired(connection) {
			lb.forgetRoute(key)
		}
	}
	lb.scheduleCleanup()
}

// VisitBackends reads detached values in backend registration order.
func (lb *LoadBalancer) VisitBackends(visit func(BackendView)) {
	for _, srv := range lb.servers {
		check := lb.health[srv]
		state := srv.GetState()
		state.HealthTCP = check.healthy
		state.Draining = check.draining
		visit(BackendView{
			State: state, DeclaredWeight: check.weights.declared,
			NodeLifetime:   check.nodeLifetime,
			BaseWeight:     check.weights.base.Value(),
			ProposedWeight: check.weights.proposed.Value(),
			AppliedWeight:  check.appliedWeight(),
			Probe:          check.observation(),
			ResourceReport: check.resourceReport,
		})
	}
}

// VisitRoutes preserves backend order and each backend's connection order.
func (lb *LoadBalancer) VisitRoutes(visit func(string, model.ClientKey)) {
	for _, srv := range lb.servers {
		for _, cl := range lb.connTable[srv] {
			visit(srv.ID, cl.Key())
		}
	}
}

func (lb *LoadBalancer) Shutdown() {
	if lb.closed {
		return
	}
	lb.closed = true
	lb.probeObserver = nil
	lb.resourceReportObserver = nil
	lb.processor.Stop()
	lb.engine.Cancel(lb.cleanup)
	lb.ClearConnectionTable()
	for _, check := range lb.health {
		lb.engine.Cancel(check.tick)
		lb.engine.Cancel(check.timeout)
		check.pendingProbeID = 0
	}
	clear(lb.clients)
	clear(lb.clientsByKeyRef)
	clear(lb.clientOutputs)
	clear(lb.backendOutputs)
	clear(lb.health)
	lb.clientOrder = nil
	lb.servers = nil
}
