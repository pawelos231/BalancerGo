package simulation

import (
	"time"
)

// Arrival gaps belong to the generator; stream properties belong to each client.
func (s *World) sampleArrivalGap(group *runtimeClientGroup) time.Duration {
	return time.Duration(s.sampleWorkloadValue(
		"workload/"+group.Config.ID, "client-arrival-gap", group.Config.ClientGapProfile,
	))
}

func (s *World) sampleWorkloadValue(id, phenomenon, profile string) int64 {
	sampler := s.timeline.plan.RandomSampler(profile)
	return sampler.Sample(s.randomGenerators.Stream(id, phenomenon))
}
