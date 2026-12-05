package presentation

import (
	"fmt"
	"strings"
	"time"

	"load-balancer/http/contract"
	"load-balancer/internal/experiment/simulation"
)

const InspectionPageLimit = 50

// BuildInspection reads only the selected resource and one client page. It must
// run on the same owner goroutine as aggregate sampling and event execution.
func BuildInspection(world *simulation.World, target contract.InspectionTarget) (*contract.InspectionData, bool, error) {
	if target.Offset < 0 || target.Limit < 0 || target.Limit > InspectionPageLimit || len(target.Search) > 256 {
		return nil, false, fmt.Errorf("inspection: invalid client page")
	}
	if target.Limit == 0 {
		target.Limit = InspectionPageLimit
	}
	data := &contract.InspectionData{Offset: target.Offset, Limit: target.Limit}
	if world == nil {
		return nil, false, nil
	}
	switch target.Kind {
	case contract.TopologyNodeLoadBalancer:
		info := world.Info()
		if target.ID != simulation.LoadBalancerNodeID && target.ID != info.LoadBalancerID {
			return nil, false, nil
		}
		backends, routed := 0, 0
		world.VisitBackends(func(simulation.BackendObservation) { backends++ })
		world.VisitRoutes(func(simulation.RouteObservation) { routed++ })
		metrics := interfaceMetrics(world, loadBalancerMetrics(info, world.Ingress(), backends, routed, TransferResults(world)))
		data.Node = inspectionNode(contract.TopologyNodeDefinition{
			ID: simulation.LoadBalancerNodeID, Kind: contract.TopologyNodeLoadBalancer,
			Label: "Load balancer", ResourceID: info.LoadBalancerID, WeightPolicy: info.WeightPolicy,
			ForwardingMode:   forwardingMetadata(world.ForwardingMode()),
			InterfaceProfile: interfaceProfile(world),
			Description:      directForwardingDescription(world.ForwardingMode()),
			EgressPolicy:     string(info.Forwarding.Policy),
		}, nil, nodeTraffic(world, simulation.LoadBalancerNodeID), metrics)
		data.Ingress = inspectionIngress(world)
		data.Interfaces = topologyInterfaces(world)
		data.ControlPlane = BuildControlDiagnostics(world.ControlDiagnostics(), world.Now())
	case contract.TopologyNodeBackend:
		backendID := strings.TrimPrefix(target.ID, "backend/")
		world.VisitBackends(func(backend simulation.BackendObservation) {
			if backend.State.ID != backendID {
				return
			}
			active := backend.State.Active
			definition := backendDefinition(backend, nil)
			definition.WeightPolicy = world.Info().WeightPolicy
			data.Node = inspectionNode(definition, &active,
				nodeTraffic(world, definition.ID), backendMetrics(backend.State))
		})
		if data.Node == nil {
			return nil, false, nil
		}
		if diagnostics, found := world.BackendControlDiagnostics(backendID); found {
			data.ControlPlane = BuildControlDiagnostics(diagnostics, world.Now())
		}
		data.Links = inspectionLinks(world, data.Node.ID)
		fillInspectionClients(world, target, data, func(client simulation.ClientObservation) bool {
			return world.ClientBackend(client.State.Key) == backendID
		})
	case contract.TopologyNodeClientGroup:
		groupID := strings.TrimPrefix(target.ID, "client-group/")
		group := inspectionGroup(world, groupID)
		if group == nil {
			return nil, false, nil
		}
		active := group.active > 0
		data.Node = inspectionNode(contract.TopologyNodeDefinition{
			ID: groupNodeID(groupID), Kind: contract.TopologyNodeClientGroup,
			Label: "Group " + groupID, GroupID: groupID,
		}, &active, group.traffic, group.metrics())
		data.Links = inspectionGroupLinks(group)
		fillInspectionClients(world, target, data, func(client simulation.ClientObservation) bool {
			return client.GroupID == groupID
		})
	case contract.TopologyNodeClient:
		client, exists := world.ClientObservation(target.ID)
		if !exists {
			return nil, false, nil
		}
		metrics := clientMetrics(client)
		if transferSource(client) {
			metrics = append(metrics,
				nodeMetric{"currentRTOMilliseconds", "Retransmission timeout", "ms", decimalMetric(float64(client.State.RTO.CurrentRTO) / float64(time.Millisecond)), false},
				nodeMetric{"smoothedRTTMilliseconds", "Smoothed RTT", "ms", decimalMetric(float64(client.State.RTO.SmoothedRTT) / float64(time.Millisecond)), false},
				nodeMetric{"rttSampleCount", "RTT samples", "samples", integerMetric(client.State.RTO.Samples), false},
			)
		}
		definition := clientDefinition(client, nil)
		data.Node = inspectionNode(definition, &client.Active, nodeTraffic(world, client.ID), metrics)
		data.Node.TCPState = client.State.Connection.State.String()
		data.Node.TCPPhase = client.State.Congestion.Phase
		data.Node.CloseOutcome = string(client.State.Connection.Outcome)
		data.Links = inspectionLinks(world, client.ID)
		data.Clients = []contract.InspectionClient{inspectionClient(world, client)}
		data.TotalClients = 1
	case "link":
		if strings.HasPrefix(target.ID, "group-link/") {
			return inspectGroupLink(world, target, data)
		}
		world.VisitLinks(func(link simulation.LinkObservation) {
			if link.ID == target.ID {
				value := inspectionLink(link)
				data.Link = &value
			}
		})
		if data.Link == nil {
			return nil, false, nil
		}
	default:
		return nil, false, fmt.Errorf("inspection: unknown resource kind %q", target.Kind)
	}
	return data, true, nil
}

// A detail node contains its own labels and exact numbers; it needs no graph
// definition lookup and cannot accidentally reveal another resource's metrics.
func inspectionNode(definition contract.TopologyNodeDefinition, active *bool,
	traffic *contract.TopologyTraffic, metrics []nodeMetric,
) *contract.TopologyNode {
	values := make([]contract.TopologyMetric, 0, len(metrics))
	for _, metric := range metrics {
		value, _ := metric.value.Float64()
		exact := metric.value
		values = append(values, contract.TopologyMetric{
			Key: metric.key, Label: metric.label, Unit: metric.unit, Value: value, ExactValue: &exact,
		})
	}
	return &contract.TopologyNode{
		ID: definition.ID, Kind: definition.Kind, Label: definition.Label,
		ResourceID: definition.ResourceID, GroupID: definition.GroupID,
		SourceMode:  definition.SourceMode,
		Description: definition.Description, Address: definition.Address,
		WeightPolicy: definition.WeightPolicy, RoutingWeight: definition.RoutingWeight,
		InterfaceProfile:            definition.InterfaceProfile,
		EgressPolicy:                definition.EgressPolicy,
		ForwardingMode:              definition.ForwardingMode,
		PacketProcessingTimeProfile: definition.PacketProcessingTimeProfile,
		Active:                      active, Metrics: values, Traffic: traffic,
	}
}

func inspectionLink(link simulation.LinkObservation) contract.TopologyLink {
	return contract.TopologyLink{
		ID: link.ID, Label: linkLabel(link), Source: link.Source, Target: link.Target,
		Config: topologyConfig(link.Config), Stats: topologyStats(link.Stats),
	}
}

func inspectionLinks(world *simulation.World, nodeID string) []contract.TopologyLink {
	links := []contract.TopologyLink{}
	world.VisitLinks(func(link simulation.LinkObservation) {
		if link.Source == nodeID || link.Target == nodeID {
			links = append(links, inspectionLink(link))
		}
	})
	return links
}

func inspectionIngress(world *simulation.World) *contract.TopologyIngress {
	if world.InterfaceProfile() == "separate" {
		return nil
	}
	observation := world.Ingress()
	ingress := &contract.TopologyIngress{
		Config: topologyConfig(observation.Config), Stats: topologyStats(observation.Stats),
	}
	for _, queue := range observation.Inputs {
		ingress.Queues = append(ingress.Queues, contract.TopologyInputQueue{
			ID: queue.ID, Side: queue.Side, Label: ingressLabel(queue.Side), Capacity: queue.Capacity,
			Stats: topologyStats(queue.Stats),
		})
	}
	return ingress
}

// Scan stable birth order, count matching clients, and allocate only the visible
// page. New births append after the existing entries rather than reordering them.
func fillInspectionClients(world *simulation.World, target contract.InspectionTarget,
	data *contract.InspectionData, matches func(simulation.ClientObservation) bool,
) {
	search := strings.ToLower(strings.TrimSpace(target.Search))
	data.Clients = []contract.InspectionClient{}
	world.VisitClients(func(client simulation.ClientObservation) {
		if !matches(client) {
			return
		}
		if search != "" && !strings.Contains(strings.ToLower(client.ID+" "+client.State.Key.SrcIP.String()), search) {
			return
		}
		index := data.TotalClients
		data.TotalClients++
		if index < target.Offset || len(data.Clients) == target.Limit {
			return
		}
		data.Clients = append(data.Clients, inspectionClient(world, client))
	})
	data.HasMore = target.Offset+len(data.Clients) < data.TotalClients
}

func inspectionClient(world *simulation.World, client simulation.ClientObservation) contract.InspectionClient {
	return contract.InspectionClient{
		SourceMode: sourceMode(client),
		ID:         client.ID, GroupID: client.GroupID, BackendID: world.ClientBackend(client.State.Key),
		Key: clientKey(client.State.Key), Active: client.Active,
	}
}
