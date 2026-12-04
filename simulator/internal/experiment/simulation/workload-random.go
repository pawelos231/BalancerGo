package simulation

import (
	"time"

	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/nodes/client"
)

// Arrival gaps belong to the generator; stream properties belong to each client.
func (s *World) sampleArrivalGap(group *runtimeClientGroup) time.Duration {
	return time.Duration(s.sampleWorkloadValue(
		"workload/"+group.Config.ID, "client-arrival-gap", group.Config.ClientGapProfile,
	))
}

// A birth freezes its payload, hold and crash time even if the timeline changes later.
func (s *World) sampleClientWorkload(config *scenariomodels.ClientConfig) {
	stream := &config.Stream
	if stream.BytesProfile != "" {
		stream.Bytes = int(s.sampleWorkloadValue(config.ID, "payload-size", stream.BytesProfile))
	}
	if stream.HoldOpenProfile != "" {
		stream.HoldOpen = time.Duration(s.sampleWorkloadValue(config.ID, "hold-open", stream.HoldOpenProfile))
	}
	if stream.DisconnectAfterProfile != "" {
		stream.DisconnectAfter = time.Duration(s.sampleWorkloadValue(config.ID, "client-disconnect", stream.DisconnectAfterProfile))
	}
}

func (s *World) sampleWorkloadValue(id, phenomenon, profile string) int64 {
	sampler := s.timeline.plan.RandomSampler(profile)
	return sampler.Sample(s.randomGenerators.Stream(id, phenomenon))
}

// Preparing these callbacks does not draw; only new source work consumes a sample.
func (s *World) clientStreamTiming(id string, config scenariomodels.StreamConfig) client.StreamTiming {
	timing := client.StreamTiming{
		ActiveTime: config.Activity.ActiveTime,
		IdleTime:   config.Activity.IdleTime,
	}
	timing.SampleGap = s.durationProfileSampler(id, "segment-gap", config.PacketGapProfile)
	timing.SampleActiveTime = s.durationProfileSampler(id, "source-active", config.Activity.ActiveTimeProfile)
	timing.SampleIdleTime = s.durationProfileSampler(id, "source-idle", config.Activity.IdleTimeProfile)
	return timing
}
