package simulation

import (
	scenariomodels "load-balancer/internal/experiment/scenario/models"
)

// selectInitialNetwork draws once per endpoint, before its physical links exist.
func (s *World) selectInitialNetwork(id string, settings scenariomodels.DirectionalLinks) (scenariomodels.DirectionalLinks, string) {
	if settings.InitialProfileCount() == 0 {
		return settings, ""
	}
	sampler := s.timeline.plan.RandomSampler(settings.InitialProfileDistribution())
	rng := s.randomGenerators.Stream(id, "initial-network-profile")
	return settings.SelectInitialProfile(int(sampler.Sample(rng)))
}

// retainedNetwork keeps the selected class when future births receive a new class list.
// Ordinary directional changes still apply when that class remains in the selection.
func retainedNetwork(settings, previous scenariomodels.DirectionalLinks, selected string) scenariomodels.DirectionalLinks {
	if selected == "" {
		// A selector introduced later is for future endpoints, not a new draw for this one.
		return scenariomodels.DirectionalLinks{
			ToLoadBalancer: settings.ToLoadBalancer, FromLoadBalancer: settings.FromLoadBalancer,
		}
	}
	if resolved, found := settings.ResolveInitialProfile(selected); found {
		return resolved
	}
	return previous
}
