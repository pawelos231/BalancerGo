package simulation

import (
	"time"

	"load-balancer/internal/host"
	"load-balancer/internal/randomness"
)

func (s *World) cpuHostConfig(resourceID string, config host.Config) host.Config {
	if config.PacketProcessingTimeProfile == "" {
		return config
	}
	sampler := s.timeline.plan.CPUProcessingSampler(config.PacketProcessingTimeProfile)
	rng := s.randomGenerators.Stream(resourceID, randomness.CPUProcessing)
	config.SamplePacketProcessingTime = func() time.Duration {
		return time.Duration(sampler.Sample(rng))
	}
	return config
}

func (s *World) loadBalancerCPUID() string {
	return LoadBalancerNodeID + "/" + s.fixed.LoadBalancer.ID
}
