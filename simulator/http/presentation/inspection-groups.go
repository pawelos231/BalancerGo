package presentation

import (
	"strings"

	"load-balancer/http/contract"
	"load-balancer/internal/experiment/simulation"
)

// A group inspection sums its physical links but returns only two bundle DTOs.
func inspectionGroup(world *simulation.World, id string) *groupAggregate {
	groups, _ := collectGroups(world, nil)
	group := groups[id]
	if group == nil {
		return nil
	}
	world.VisitLinks(func(link simulation.LinkObservation) {
		groupID, toLB, isClient := clientLinkGroup(link)
		if !isClient || groupID != id {
			return
		}
		if toLB {
			group.uplink.add(link)
		} else {
			group.downlink.add(link)
		}
	})
	return group
}

func inspectionGroupLinks(group *groupAggregate) []contract.TopologyLink {
	return []contract.TopologyLink{groupLink(group, true), groupLink(group, false)}
}

// Group arrows select the aggregate, never the first physical member's link.
func inspectGroupLink(world *simulation.World, target contract.InspectionTarget,
	data *contract.InspectionData,
) (*contract.InspectionData, bool, error) {
	separator := strings.LastIndex(target.ID, "/")
	if separator < len("group-link/") {
		return nil, false, nil
	}
	direction := target.ID[separator+1:]
	if direction != "to-lb" && direction != "from-lb" {
		return nil, false, nil
	}
	groupID := target.ID[len("group-link/"):separator]
	group := inspectionGroup(world, groupID)
	if group == nil {
		return nil, false, nil
	}
	active := group.active > 0
	aggregate := group.uplink
	if direction == "from-lb" {
		aggregate = group.downlink
	}
	data.Node = inspectionNode(contract.TopologyNodeDefinition{
		ID: groupNodeID(groupID), Kind: contract.TopologyNodeClientGroup,
		Label: "Group " + groupID, GroupID: groupID,
		Description: "These counters sum independent physical links. Bandwidth ranges describe member links, not one shared transmitter.",
	}, &active, group.traffic, append(group.metrics(), aggregate.metrics()...))
	return data, true, nil
}
