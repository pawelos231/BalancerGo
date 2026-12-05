package presentation

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"load-balancer/http/contract"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/experiment/simulation"
)

// AggregateProjector retains only the small graph definition. Client births
// change group counters, rather than adding nodes or rebuilding definitions.
type AggregateProjector struct {
	runID    string
	revision uint64
	document *contract.TopologyDocument
}

func NewAggregateProjector(runID string) *AggregateProjector {
	return &AggregateProjector{runID: runID}
}

type groupAggregate struct {
	group        simulation.ClientGroupObservation
	uplink       aggregateLink
	downlink     aggregateLink
	count        int
	active       int
	completed    int
	acknowledged uint64
	traffic      *contract.TopologyTraffic
	trafficCount int
}

// BuildAggregateSnapshot constructs only graph-sized DTOs. Its client/link
// scans sum scalar values without creating a hidden per-client response tree.
func BuildAggregateSnapshot(
	world *simulation.World,
	projector *AggregateProjector,
	state RunState,
) (contract.SimulationSnapshot, *contract.TopologyDocument, error) {
	frame := contract.SimulationSnapshot{
		Type: "simulationSnapshot", SnapshotVersion: contract.CurrentSnapshotVersion,
		Mode: contract.LBModeNAT, Algorithm: AlgorithmLabel(state.Algorithm),
		Servers: []contract.TelemetryServer{},
		Simulation: contract.SimulationMetadata{
			Status: state.Status, RunID: state.RunID, Algorithm: state.Algorithm, Error: state.Error,
		},
		Topology: contract.TelemetryTopology{
			Revision: "0", Nodes: []contract.TelemetryNode{}, Links: []contract.TelemetryLink{},
		},
	}
	if world == nil {
		return frame, nil, nil
	}
	info := world.Info()
	frame.Mode = contract.LBMode(info.Mode)
	frame.Algorithm = AlgorithmLabel(info.Algorithm)
	frame.Simulation.Algorithm = info.Algorithm
	frame.Simulation.VirtualTimeSeconds = info.Now.Seconds()
	frame.Simulation.ControlPlane = controlValue(controlSummary(world.ControlSummary()))
	frame.Simulation.Performance = MeasurePerformance(state.Elapsed, info.EventsExecuted, info.Forwarding.ForwardedPackets)
	frame.Simulation.Payload = &contract.PayloadProgress{
		ReceivedBytes: info.Payload.ReceivedBytes, AcknowledgedBytes: info.Payload.AcknowledgedBytes,
	}
	transfers := newTransferSummary(info)
	groups, order := collectGroups(world, &transfers)
	frame.Simulation.Transfers = &transfers

	document := &contract.TopologyDocument{
		InterfaceProfile: interfaceProfile(world),
		Interfaces:       interfaceDefinitions(world),
		ForwardingMode:   forwardingMetadata(world.ForwardingMode()),
		RunID:            projector.runID, Nodes: []contract.TopologyNodeDefinition{},
		Links: []contract.TopologyLinkDefinition{}, Servers: []contract.ServerDefinition{},
	}
	appendAggregateNode(&frame, document, contract.TopologyNodeDefinition{
		ID: simulation.LoadBalancerNodeID, Kind: contract.TopologyNodeLoadBalancer,
		Label: "Load balancer", ResourceID: info.LoadBalancerID, WeightPolicy: info.WeightPolicy,
		EgressPolicy:   string(info.Forwarding.Policy),
		ForwardingMode: forwardingMetadata(world.ForwardingMode()), Description: directForwardingDescription(world.ForwardingMode()),
		InterfaceProfile: interfaceProfile(world),
	}, nil, nodeTraffic(world, simulation.LoadBalancerNodeID), interfaceMetrics(world, append([]nodeMetric{
		{"createdClients", "Created sources", "sources", integerMetric(info.CreatedClients), false},
		{"scheduledClients", "Scheduled sources", "sources", integerMetric(info.ScheduledClients), false},
		{"activeClients", "Active source endpoints", "sources", integerMetric(info.ActiveSources), false},
		{"forwardingBitsPerSecond", "Shared forwarding limit", "bit/s", integerMetric(info.Forwarding.ForwardingBitsPerSecond), false},
		{"ingressBitsPerSecond", "Shared physical input bandwidth", "bit/s", integerMetric(world.Ingress().Config.BandwidthBitsPerSecond), false},
		{"forwardingQueuedPackets", "Packets waiting across LB outputs", "packets", integerMetric(info.Forwarding.QueuedPackets), false},
		{"forwardingQueueDroppedPackets", "LB output queue drops", "packets", integerMetric(info.Forwarding.QueueDroppedPackets), false},
	}, aggregateHostMetrics(info.LoadBalancerHost)...)))
	if world.InterfaceProfile() == "separate" {
		frame.Topology.Interfaces = interfaceTelemetry(world)
	} else {
		appendAggregateIngress(&frame, document, world.Ingress())
	}

	backendNodes := make(map[string]bool)
	world.VisitBackends(func(backend simulation.BackendObservation) {
		server := backend.State
		definition := backendDefinition(backend, nil)
		definition.WeightPolicy = info.WeightPolicy
		definition.PacketProcessingTimeProfile = ""
		definition.Description = "Select this backend to load its settings and counters."
		definition.RoutingWeight.Capacity = nil
		active := server.Active
		metrics := append([]nodeMetric{
			{"maxHalfOpen", "Pending-handshake limit (0 = unlimited)", "connections", integerMetric(server.MaxHalfOpen), true},
			{"peakHalfOpenConnections", "Peak half-open connections", "connections", integerMetric(server.PeakHalfOpenConnections), false},
			{"activeConnections", "Active connections", "connections", integerMetric(server.ActiveConnections), false},
			{"halfOpenConnections", "Half-open connections", "connections", integerMetric(server.HalfOpenConnections), false},
		}, aggregateHostMetrics(server.Host)...)
		metrics = appendAdmissionMetrics(metrics, server.Admission)
		appendAggregateNode(&frame, document, definition, &active,
			nodeTraffic(world, definition.ID), metrics)
		appendAggregateServer(&frame, document, server)
		backendNodes[definition.ID] = true
	})
	world.VisitLinks(func(link simulation.LinkObservation) {
		if groupID, toLB, ok := clientLinkGroup(link); ok {
			if group := groups[groupID]; group != nil {
				if toLB {
					group.uplink.add(link)
				} else {
					group.downlink.add(link)
				}
			}
			return
		}
		if backendNodes[link.Source] || backendNodes[link.Target] {
			appendAggregateLink(&frame, document, contract.TopologyLinkDefinition{
				ID: link.ID, Label: linkLabel(link), Source: link.Source, Target: link.Target,
				Config: topologyConfig(link.Config),
			}, topologyStats(link.Stats))
		}
	})
	for _, group := range order {
		id := groupNodeID(group.group.ID)
		active := group.active > 0
		appendAggregateNode(&frame, document, contract.TopologyNodeDefinition{
			ID: id, Kind: contract.TopologyNodeClientGroup, Label: "Group " + group.group.ID,
			GroupID:     group.group.ID,
			Description: "Independent client links summarized as one group. Select to inspect individual clients.",
		}, &active, group.traffic, group.metrics())
		appendGroupLink(&frame, document, group, true)
		appendGroupLink(&frame, document, group, false)
	}

	// Only graph membership and its settings participate in the revision. Dynamic
	// counters live in frame.Topology and cannot invalidate the definition.
	if projector.document != nil {
		document.Revision = projector.document.Revision
	}
	var changed *contract.TopologyDocument
	if !reflect.DeepEqual(projector.document, document) {
		if projector.revision == ^uint64(0) {
			return frame, nil, fmt.Errorf("telemetry: topology revision limit reached")
		}
		projector.revision++
		document.Revision = strconv.FormatUint(projector.revision, 10)
		projector.document = document
		changed = document
	}
	frame.Topology.Revision = projector.document.Revision
	return frame, changed, nil
}

func groupNodeID(id string) string { return "client-group/" + id }

func collectGroups(world *simulation.World, transfers *contract.TransferSummary) (map[string]*groupAggregate, []*groupAggregate) {
	groups := make(map[string]*groupAggregate)
	order := []*groupAggregate{}
	world.VisitClientGroups(func(group simulation.ClientGroupObservation) {
		aggregate := &groupAggregate{group: group}
		groups[group.ID] = aggregate
		order = append(order, aggregate)
	})
	world.VisitClients(func(client simulation.ClientObservation) {
		if transfers != nil && transferSource(client) {
			addTransfer(transfers, client.State.Transfer)
		}
		group := groups[client.GroupID]
		if group == nil {
			return
		}
		group.count++
		if client.Active {
			group.active++
		}
		if client.Completed {
			group.completed++
		}
		group.acknowledged += client.State.AcknowledgedPayloadBytes
		traffic, exists := world.NodeTraffic(client.ID)
		if !exists {
			return
		}
		if group.traffic == nil {
			group.traffic = &contract.TopologyTraffic{SampleWindowSeconds: traffic.SampleWindow.Seconds()}
		}
		group.trafficCount++
		group.traffic.TransmitBytesPerSecond += traffic.TransmitBytesPerSecond
		group.traffic.ReceiveBytesPerSecond += traffic.ReceiveBytesPerSecond
	})
	// A partially sampled group must not look like a measured low traffic rate.
	for _, group := range order {
		if group.trafficCount != group.count {
			group.traffic = nil
		}
	}
	return groups, order
}

func (group *groupAggregate) metrics() []nodeMetric {
	return []nodeMetric{
		{"clientCount", "Created sources", "sources", integerMetric(group.count), false},
		{"scheduledClients", "Scheduled sources", "sources", integerMetric(group.group.Count), false},
		{"activeClients", "Active source endpoints", "sources", integerMetric(group.active), false},
		{"completedStreams", "Completed streams", "streams", integerMetric(group.completed), false},
		{"acknowledgedPayloadBytes", "Payload confirmed by ACK", "bytes", integerMetric(group.acknowledged), false},
		{"toLBMinimumBitsPerSecond", "Minimum client uplink", "bit/s", integerMetric(group.uplink.minimumBandwidth), false},
		{"toLBMaximumBitsPerSecond", "Maximum client uplink", "bit/s", integerMetric(group.uplink.maximumBandwidth), false},
		{"fromLBMinimumBitsPerSecond", "Minimum client return link", "bit/s", integerMetric(group.downlink.minimumBandwidth), false},
		{"fromLBMaximumBitsPerSecond", "Maximum client return link", "bit/s", integerMetric(group.downlink.maximumBandwidth), false},
	}
}

func appendAggregateNode(frame *contract.SimulationSnapshot, document *contract.TopologyDocument,
	definition contract.TopologyNodeDefinition, active *bool, traffic *contract.TopologyTraffic, metrics []nodeMetric,
) {
	definition.Metrics = metricDefinitions(metrics)
	document.Nodes = append(document.Nodes, definition)
	frame.Topology.Nodes = append(frame.Topology.Nodes, contract.TelemetryNode{
		ID: definition.ID, Active: active, Traffic: traffic,
		Metrics: metricValues(metrics), ExactMetrics: exactMetricValues(metrics),
	})
}

func appendAggregateLink(frame *contract.SimulationSnapshot, document *contract.TopologyDocument,
	definition contract.TopologyLinkDefinition, stats contract.TopologyLinkStats,
) {
	document.Links = append(document.Links, definition)
	frame.Topology.Links = append(frame.Topology.Links, contract.TelemetryLink{ID: definition.ID, Stats: stats})
}

func appendGroupLink(frame *contract.SimulationSnapshot, document *contract.TopologyDocument,
	group *groupAggregate, toLB bool,
) {
	link := groupLink(group, toLB)
	appendAggregateLink(frame, document, contract.TopologyLinkDefinition{
		ID: link.ID, Label: link.Label, Source: link.Source, Target: link.Target, Config: link.Config,
	}, link.Stats)
}

// The graph and the detail panel use the same two independent-link bundles.
func groupLink(group *groupAggregate, toLB bool) contract.TopologyLink {
	source, target := groupNodeID(group.group.ID), simulation.LoadBalancerNodeID
	direction, label := "to-lb", "Independent client uplinks"
	config, aggregate := group.group.Network.ToLoadBalancer, group.uplink
	if !toLB {
		source, target = target, source
		direction, label = "from-lb", "Independent client return links"
		config, aggregate = group.group.Network.FromLoadBalancer, group.downlink
	}
	return contract.TopologyLink{
		ID:    "group-link/" + group.group.ID + "/" + direction,
		Label: label, Source: source, Target: target, Config: topologyConfig(networkConfigForGroup(config)),
		Stats: topologyStats(aggregate.stats),
	}
}

// Client IDs end with their index. Group IDs may themselves contain slashes.
func clientLinkGroup(link simulation.LinkObservation) (string, bool, bool) {
	endpoint, toLB := link.Source, true
	if endpoint == simulation.LoadBalancerNodeID {
		endpoint, toLB = link.Target, false
	}
	if !strings.HasPrefix(endpoint, "client/") {
		return "", false, false
	}
	lastSlash := strings.LastIndex(endpoint, "/")
	if lastSlash <= len("client/") {
		return "", false, false
	}
	return endpoint[len("client/"):lastSlash], toLB, true
}

func networkConfigForGroup(config scenariomodels.LinkConfig) scenariomodels.LinkConfig {
	return scenariomodels.LinkConfig{
		BandwidthBitsPerSecond: config.BandwidthBitsPerSecond,
		PacketTravelTime:       config.PacketTravelTime, QueueCapacity: config.QueueCapacity, LossRate: config.LossRate,
	}
}
