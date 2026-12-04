package simulation

import (
	scenariomodels "load-balancer/internal/experiment/scenario/models"
)

// ClientGroupObservation keeps a group visible before its first birth and after
// its generator is removed while previously created clients still exist.
type ClientGroupObservation struct {
	Network scenariomodels.DirectionalLinks
	ID      string
	Count   int
	Born    int
	Present bool
}

// VisitClientGroups exposes group settings without constructing client DTOs.
func (s *World) VisitClientGroups(visit func(ClientGroupObservation)) {
	for _, group := range s.clientGroupOrder {
		if !group.Present && group.Born == 0 {
			continue
		}
		visit(ClientGroupObservation{
			ID: group.Config.ID, Count: group.Config.Count, Born: group.Born,
			Present: group.Present, Network: group.Config.Network,
		})
	}
}
