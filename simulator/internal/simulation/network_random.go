package simulation

import "load-balancer/network"

// Timeline edits already hold the checked network configuration for their target.
func (s *World) configureRandomNetworkLink(link *network.Link, id string, config network.Config) {
	link.ConfigureRandomness(s.networkRandomBindings(id, config))
}

func (s *World) configureRandomIngress(config network.Config) {
	s.ingress.ConfigureRandomness(s.networkRandomBindings("link/infrastructure/ingress", config))
}

func (s *World) configureRandomOutput(output *network.Output, id string, config network.Config) {
	output.ConfigureRandomness(s.networkRandomBindings(id, config))
}

func (s *World) networkRandomBindings(id string, config network.Config) network.RandomBindings {
	bindings := network.RandomBindings{
		SampleTravelTime:        s.durationProfileSampler(id, "travel-time", config.PacketTravelTimeProfile),
		SampleBandwidthInterval: s.durationProfileSampler(id, "bandwidth-period", config.BandwidthProcess.IntervalProfile),
		SampleGoodDuration:      s.durationProfileSampler(id, "loss-period-good", config.LossProcess.GoodDurationProfile),
		SampleBadDuration:       s.durationProfileSampler(id, "loss-period-bad", config.LossProcess.BadDurationProfile),
		SampleDuplicationDelay:  s.durationProfileSampler(id, "duplication-delay", config.Duplication.DelayProfile),
	}
	if name := config.BandwidthProcess.ValueProfile; name != "" {
		sampler := s.timeline.plan.RandomSampler(name)
		rng := s.randomGenerators.Stream(id, "bandwidth-value")
		bindings.SampleBandwidth = func() int64 { return sampler.Sample(rng) }
	}
	if config.Duplication.Probability > 0 && config.Duplication.Probability < 1 {
		bindings.DuplicationRNG = s.randomGenerators.Stream(id, "packet-duplication")
	}
	return bindings
}
