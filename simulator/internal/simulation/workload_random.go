package simulation

import (
	"load-balancer/scenario"
	"time"
)

// Arrival gaps belong to the generator; stream properties belong to each client.
func (s *World) sampleArrivalGap(group *runtimeClientGroup) time.Duration {
	return time.Duration(s.sampleWorkloadValue(
		"workload/"+group.Config.ID, "client-arrival-gap", group.Config.ClientGapProfile,
	))
}

// A birth freezes its payload, hold and crash time even if the timeline changes later.
func (s *World) sampleClientWorkload(config *scenario.ClientConfig) {
	stream := &config.Stream
	if stream.BytesProfile != "" {
		stream.Bytes = int(s.sampleWorkloadValue(config.ID, "payload-size", stream.BytesProfile))
	}
}

func (s *World) sampleWorkloadValue(id, phenomenon, profile string) int64 {
	sampler := s.timeline.plan.RandomSampler(profile)
	return sampler.Sample(s.randomGenerators.Stream(id, phenomenon))
}
