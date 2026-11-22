package simulation

import "load-balancer/scenario"

// ClientGroupObservation keeps a group visible before its first birth and after
// its generator is removed while previously created clients still exist.
type ClientGroupObservation struct {
	ID      string
	Count   int
	Born    int
	Present bool
	Network scenario.DirectionalLinks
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
