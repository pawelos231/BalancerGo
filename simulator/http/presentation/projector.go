package presentation

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	"load-balancer/http/contract"
	"load-balancer/internal/experiment/simulation"
	packetmodel "load-balancer/internal/network/packet"
)

// Sample separates reusable definitions from one complete set of live values.
type Sample struct {
	Transfers contract.TransferSummary
	Topology  contract.TelemetryTopology
	Servers   []contract.TelemetryServer
	Document  *contract.TopologyDocument
}

// Projector belongs to the world owner. Its previously returned definitions are
// immutable, and every live value is detached before publication can retain it.
type Projector struct {
	runID                 string
	revision              uint64
	configurationRevision uint64 // Last committed world configuration included in the document.
	document              *contract.TopologyDocument
	nodeIndex             map[string]int
}

func NewProjector(runID string) *Projector { return &Projector{runID: runID} }

// RunState supplies lifecycle and measured wall time from the application.
// Algorithm is the canonical configured name used when no world exists.
type RunState struct {
	Status, RunID, Algorithm, Error string
	Elapsed                         time.Duration
}

// BuildSnapshot owns the current browser representation while the application
// keeps lifecycle decisions, real time and publication ordering.
func BuildSnapshot(world *simulation.World, projector *Projector, state RunState) (contract.SimulationSnapshot, *contract.TopologyDocument, error) {
	snapshot := contract.SimulationSnapshot{
		Type: "simulationSnapshot", SnapshotVersion: contract.CurrentSnapshotVersion,
		Mode: contract.LBModeNAT, Algorithm: AlgorithmLabel(state.Algorithm),
		Servers: make([]contract.TelemetryServer, 0),
		Simulation: contract.SimulationMetadata{
			Status: state.Status, RunID: state.RunID, Algorithm: state.Algorithm, Error: state.Error,
		},
		Topology: contract.TelemetryTopology{
			Revision: "0", Nodes: make([]contract.TelemetryNode, 0), Links: make([]contract.TelemetryLink, 0),
		},
	}
	if world == nil {
		return snapshot, nil, nil
	}
	sample, err := projector.Sample(world)
	if err != nil {
		return contract.SimulationSnapshot{}, nil, err
	}
	info := world.Info()
	snapshot.Mode, snapshot.Algorithm = contract.LBMode(info.Mode), AlgorithmLabel(info.Algorithm)
	snapshot.Servers, snapshot.Topology = sample.Servers, sample.Topology
	snapshot.Simulation.Algorithm = info.Algorithm
	snapshot.Simulation.VirtualTimeSeconds = info.Now.Seconds()
	snapshot.Simulation.ControlPlane = controlValue(controlSummary(world.ControlSummary()))
	snapshot.Simulation.Performance = MeasurePerformance(state.Elapsed, info.EventsExecuted, info.Forwarding.ForwardedPackets)
	snapshot.Simulation.Payload = &contract.PayloadProgress{
		ReceivedBytes: info.Payload.ReceivedBytes, AcknowledgedBytes: info.Payload.AcknowledgedBytes,
	}
	snapshot.Simulation.Transfers = &sample.Transfers
	return snapshot, sample.Document, nil
}

type routeSlot struct{ server, client int }

// Sample visits each client once to fill its node, routed-client slots and the
// transfer aggregate. Link definitions and counters likewise share one visit.
// Reading observations does not execute events or advance traffic windows.
func (projector *Projector) Sample(world *simulation.World) (Sample, error) {
	info := world.Info()
	ingress := world.Ingress()
	var document *contract.TopologyDocument
	topology := contract.TelemetryTopology{
		Nodes: make([]contract.TelemetryNode, 1),
		Links: make([]contract.TelemetryLink, 0),
		Ingress: &contract.TelemetryIngress{
			Stats:  topologyStats(ingress.Stats),
			Queues: make([]contract.TelemetryInputQueue, 0, len(ingress.Inputs)),
		},
	}
	topology.Nodes[0].ID = simulation.LoadBalancerNodeID
	for _, input := range ingress.Inputs {
		topology.Ingress.Queues = append(topology.Ingress.Queues, contract.TelemetryInputQueue{
			ID: input.ID, Stats: topologyStats(input.Stats),
		})
	}
	if world.InterfaceProfile() == "separate" {
		topology.Ingress = nil
		topology.Interfaces = interfaceTelemetry(world)
	}

	configurationChanged := projector.configurationRevision != info.ConfigurationRevision
	matches := projector.document != nil && !configurationChanged
	nodeIndex := projector.nodeIndex
	serverIndex := make(map[string]int)
	servers := make([]contract.TelemetryServer, 0)
	backends := make([]simulation.BackendObservation, 0)
	world.VisitBackends(func(backend simulation.BackendObservation) {
		server := backend.State
		index := len(servers)
		if matches && (index >= len(projector.document.Servers) || projector.document.Servers[index].ID != server.ID) {
			matches = false
		}
		serverIndex[server.ID] = index
		backends = append(backends, backend)
		servers = append(servers, contract.TelemetryServer{
			MaxHalfOpen:             server.MaxHalfOpen,
			PeakHalfOpenConnections: server.PeakHalfOpenConnections,
			Admission:               admissionStats(server.Admission),
			ID:                      server.ID, Active: server.Active,
			ActiveConnections: server.ActiveConnections, HalfOpenConnections: server.HalfOpenConnections,
			LatencyP95Milli: server.LatencyP95Milli, NumberOfHandledPackets: server.NumberOfHandledPackets,
			ReceivedPayloadBytes: server.ReceivedPayloadBytes,
			CpuUsage:             float32(server.CpuUsage),
			Clients:              make([]contract.TelemetryClient, 0),
		})
		metrics := backendMetrics(server)
		id := simulation.BackendNodeID(server.ID)
		active := server.Active
		topology.Nodes = append(topology.Nodes, contract.TelemetryNode{
			ID: id, Active: &active, Metrics: metricValues(metrics), ExactMetrics: exactMetricValues(metrics),
			Traffic: nodeTraffic(world, id),
			RoutingWeight: &contract.RoutingWeightValues{
				Base: backend.BaseWeight, Proposed: backend.ProposedWeight, Applied: backend.AppliedWeight,
			},
		})
	})
	if matches && (len(servers) != len(projector.document.Servers) || len(projector.document.Nodes) != 1+len(servers)+info.CreatedClients) {
		matches = false
	}
	topology.Nodes = slices.Grow(topology.Nodes, info.CreatedClients)

	// Rebuild after membership or committed configuration changes. A normal sample
	// keeps reusing immutable definitions instead of rebuilding the whole graph.
	ensureDocument := func() {
		if document != nil {
			return
		}
		document = &contract.TopologyDocument{
			InterfaceProfile: interfaceProfile(world),
			Interfaces:       interfaceDefinitions(world),
			RunID:            projector.runID,
			ForwardingMode:   forwardingMetadata(world.ForwardingMode()),
			Nodes:            make([]contract.TopologyNodeDefinition, 1, 1+len(backends)+info.CreatedClients),
			Servers:          make([]contract.ServerDefinition, 0, len(backends)),
		}
		nodeIndex = make(map[string]int, 1+len(backends)+info.CreatedClients)
		for index, node := range topology.Nodes {
			nodeIndex[node.ID] = index
		}
		for _, backend := range backends {
			server := backend.State
			document.Nodes = append(document.Nodes, backendDefinition(backend, backendMetrics(server)))
			document.Servers = append(document.Servers, contract.ServerDefinition{
				ID: server.ID, Name: server.Name, Address: server.Address, Port: server.Port,
			})
		}
		for _, node := range topology.Nodes[1+len(backends):] {
			document.Nodes = append(document.Nodes, projector.document.Nodes[projector.nodeIndex[node.ID]])
		}
	}
	if !matches {
		ensureDocument()
	}

	// Allocate slots in connection-table order before visiting clients in creation
	// order. Filling these positions preserves both independent orderings.
	slots := make(map[packetmodel.ClientKey]routeSlot)
	routed := 0
	world.VisitRoutes(func(route simulation.RouteObservation) {
		server := serverIndex[route.BackendID]
		slots[route.Key] = routeSlot{server, len(servers[server].Clients)}
		servers[server].Clients = append(servers[server].Clients, contract.TelemetryClient{})
		routed++
	})
	unresolved := routed
	transfers := newTransferSummary(info)
	world.VisitClients(func(client simulation.ClientObservation) {
		state := client.State
		if transferSource(client) {
			addTransfer(&transfers, state.Transfer)
		}
		metrics := clientMetrics(client)
		key := clientKey(state.Key)
		var definition contract.TopologyNodeDefinition
		previous, retained := projector.nodeIndex[client.ID]
		if !configurationChanged && retained &&
			projector.document.Nodes[previous].ClientKey != nil &&
			*projector.document.Nodes[previous].ClientKey == key {
			// Retained identities reuse their definition until a configuration commit.
			definition = projector.document.Nodes[previous]
		} else {
			matches = false
			ensureDocument()
			definition = clientDefinition(client, metrics)
		}
		if document != nil {
			document.Nodes = append(document.Nodes, definition)
			nodeIndex[client.ID] = len(topology.Nodes)
		}
		active := client.Active
		topology.Nodes = append(topology.Nodes, contract.TelemetryNode{
			ID: client.ID, Active: &active, Metrics: metricValues(metrics), ExactMetrics: exactMetricValues(metrics),
			Traffic:  nodeTraffic(world, client.ID),
			TCPPhase: state.Congestion.Phase,
			TCPState: state.Connection.State.String(), CloseOutcome: string(state.Connection.Outcome),
		})
		if slot, routed := slots[state.Key]; routed {
			servers[slot.server].Clients[slot.client] = contract.TelemetryClient{
				SourceMode: sourceMode(client),
				ID:         client.ID, RetrySyn: state.RetrySyn, RetryData: state.RetryData,
				AcknowledgedPayloadBytes: state.AcknowledgedPayloadBytes, Transfer: transferState(state.Transfer),
				Connection: closeState(state.Connection),
				Recovery:   recoveryState(state.Recovery),
			}
			unresolved--
		}
	})
	metrics := interfaceMetrics(world, loadBalancerMetrics(info, ingress, len(servers), routed, transfers))
	topology.Nodes[0] = contract.TelemetryNode{
		ID: simulation.LoadBalancerNodeID, Metrics: metricValues(metrics), ExactMetrics: exactMetricValues(metrics),
		Traffic: nodeTraffic(world, simulation.LoadBalancerNodeID),
	}

	ensureLinks := func(prefix int) {
		ensureDocument()
		if document.Links == nil {
			capacity := prefix
			if projector.document != nil {
				capacity = max(capacity, len(projector.document.Links))
			}
			document.Links = make([]contract.TopologyLinkDefinition, 0, capacity)
			if prefix > 0 {
				document.Links = append(document.Links, projector.document.Links[:prefix]...)
			}
		}
	}
	world.VisitLinks(func(link simulation.LinkObservation) {
		_, sourceExists := nodeIndex[link.Source]
		_, targetExists := nodeIndex[link.Target]
		if !sourceExists || !targetExists {
			return // Removed backends retain physical history, outside this graph.
		}
		index := len(topology.Links)
		if matches {
			if index >= len(projector.document.Links) {
				matches = false
			} else {
				previous := projector.document.Links[index]
				if previous.ID != link.ID || previous.Source != link.Source || previous.Target != link.Target {
					matches = false
				}
			}
		}
		if !matches {
			ensureLinks(index)
			document.Links = append(document.Links, contract.TopologyLinkDefinition{
				ID: link.ID, Label: linkLabel(link), Source: link.Source, Target: link.Target, Config: topologyConfig(link.Config),
			})
		}
		topology.Links = append(topology.Links, contract.TelemetryLink{ID: link.ID, Stats: topologyStats(link.Stats)})
	})
	if matches && len(topology.Links) != len(projector.document.Links) {
		matches = false
	}

	// A failed sample must not install definitions that were never published.
	if unresolved != 0 {
		return Sample{}, fmt.Errorf("telemetry: routed client has no topology definition")
	}

	var changed *contract.TopologyDocument
	if !matches {
		if projector.revision == ^uint64(0) {
			return Sample{}, fmt.Errorf("telemetry: topology revision limit reached")
		}
		ensureLinks(len(topology.Links))
		document.Nodes[0] = contract.TopologyNodeDefinition{
			InterfaceProfile:            interfaceProfile(world),
			ForwardingMode:              forwardingMetadata(world.ForwardingMode()),
			WeightPolicy:                info.WeightPolicy,
			EgressPolicy:                string(info.Forwarding.Policy),
			PacketProcessingTimeProfile: info.LoadBalancerHost.PacketProcessingTimeProfile,
			ID:                          simulation.LoadBalancerNodeID, Kind: contract.TopologyNodeLoadBalancer,
			Label: "Load balancer", ResourceID: info.LoadBalancerID,
			Description: forwardingDescription(world.ForwardingMode()),
			Metrics:     metricDefinitions(metrics),
		}
		document.Ingress = &contract.TopologyIngressDefinition{
			Config: topologyConfig(ingress.Config),
			Queues: make([]contract.TopologyInputQueueDefinition, 0, len(ingress.Inputs)),
		}
		for _, input := range ingress.Inputs {
			document.Ingress.Queues = append(document.Ingress.Queues, contract.TopologyInputQueueDefinition{
				ID: input.ID, Side: input.Side, Label: ingressLabel(input.Side), Capacity: input.Capacity,
			})
		}
		if world.InterfaceProfile() == "separate" {
			document.Ingress = nil
		}
		projector.revision++
		document.Revision = strconv.FormatUint(projector.revision, 10)
		projector.document, projector.nodeIndex = document, nodeIndex
		projector.configurationRevision = info.ConfigurationRevision
		changed = document
	}
	topology.Revision = projector.document.Revision
	return Sample{Topology: topology, Servers: servers, Document: changed, Transfers: transfers}, nil
}
