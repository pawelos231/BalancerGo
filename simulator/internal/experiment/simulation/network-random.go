package simulation

import (
	"time"

	network "load-balancer/internal/network/links"
)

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
		SampleTravelTime:        s.networkDurationSampler(id, "travel-time", config.PacketTravelTimeProfile),
		SampleBandwidthInterval: s.networkDurationSampler(id, "bandwidth-period", config.BandwidthProcess.IntervalProfile),
		SampleGoodDuration:      s.networkDurationSampler(id, "loss-period-good", config.LossProcess.GoodDurationProfile),
		SampleBadDuration:       s.networkDurationSampler(id, "loss-period-bad", config.LossProcess.BadDurationProfile),
		SampleDuplicationDelay:  s.networkDurationSampler(id, "duplication-delay", config.Duplication.DelayProfile),
	}
	if profile := config.BandwidthProcess.ValueProfile; profile != 0 {
		name := s.timeline.plan.NetworkProfileName(uint8(profile))
		sampler := s.timeline.plan.RandomSampler(name)
		rng := s.randomGenerators.Stream(id, "bandwidth-value")
		bindings.SampleBandwidth = func() int64 { return sampler.Sample(rng) }
	}
	if config.Duplication.Probability > 0 && config.Duplication.Probability < 1 {
		bindings.DuplicationRNG = s.randomGenerators.Stream(id, "packet-duplication")
	}
	return bindings
}

// networkDurationSampler resolves a profile once when preparing a link.
func (s *World) networkDurationSampler(id, phenomenon string, profile network.ProfileID) func() time.Duration {
	name := s.timeline.plan.NetworkProfileName(uint8(profile))
	return s.durationProfileSampler(id, phenomenon, name)
}
