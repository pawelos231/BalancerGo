package simulation

import (
	"load-balancer/internal/experiment/scenario/compilation"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	network "load-balancer/internal/network/links"
)

// configuredLink replaces profile names with IDs before a link starts handling packets.
// All timeline states share the same IDs, so an unchanged profile keeps its process.
func configuredLink(config scenariomodels.LinkConfig, plan *compilation.Compiled) network.Config {
	return network.Config{
		PacketTravelTimeProfile: network.ProfileID(plan.NetworkProfileID(config.PacketTravelTimeProfile)),
		BandwidthProcess: network.BandwidthProcessConfig{
			ValueProfile:    network.ProfileID(plan.NetworkProfileID(config.BandwidthProcess.ValueProfile)),
			IntervalProfile: network.ProfileID(plan.NetworkProfileID(config.BandwidthProcess.IntervalProfile)),
			Interval:        config.BandwidthProcess.Interval,
		},
		LossProcess: network.LossProcessConfig{
			GoodDurationProfile: network.ProfileID(plan.NetworkProfileID(config.LossProcess.GoodDurationProfile)),
			BadDurationProfile:  network.ProfileID(plan.NetworkProfileID(config.LossProcess.BadDurationProfile)),
			GoodLossRate:        config.LossProcess.GoodLossRate,
			BadLossRate:         config.LossProcess.BadLossRate,
			GoodDuration:        config.LossProcess.GoodDuration,
			BadDuration:         config.LossProcess.BadDuration,
		},
		Duplication: network.DuplicationConfig{
			DelayProfile: network.ProfileID(plan.NetworkProfileID(config.Duplication.DelayProfile)),
			Probability:  config.Duplication.Probability,
			Delay:        config.Duplication.Delay,
		},
		BandwidthBitsPerSecond:      config.BandwidthBitsPerSecond,
		PacketTravelTime:            config.PacketTravelTime,
		QueueCapacity:               config.QueueCapacity,
		LossRate:                    config.LossRate,
		QueuePolicy:                 configuredQueuePolicy(config.QueuePolicy),
		CongestionSojournThreshold:  config.CongestionSojournThreshold,
		CongestionThresholdPercent:  config.CongestionThresholdPercent,
		CongestionSignalProbability: config.CongestionSignalProbability,
	}
}

// observedLinkConfig restores names for reports; links retain only compact IDs.
// Reading these settings never samples a distribution or changes its random stream.
func (s *World) observedLinkConfig(config network.Config) scenariomodels.LinkConfig {
	plan := s.timeline.plan
	return scenariomodels.LinkConfig{
		PacketTravelTimeProfile: plan.NetworkProfileName(uint8(config.PacketTravelTimeProfile)),
		BandwidthProcess: scenariomodels.BandwidthProcessConfig{
			ValueProfile:    plan.NetworkProfileName(uint8(config.BandwidthProcess.ValueProfile)),
			IntervalProfile: plan.NetworkProfileName(uint8(config.BandwidthProcess.IntervalProfile)),
			Interval:        config.BandwidthProcess.Interval,
		},
		LossProcess: scenariomodels.LossProcessConfig{
			GoodDurationProfile: plan.NetworkProfileName(uint8(config.LossProcess.GoodDurationProfile)),
			BadDurationProfile:  plan.NetworkProfileName(uint8(config.LossProcess.BadDurationProfile)),
			GoodLossRate:        config.LossProcess.GoodLossRate,
			BadLossRate:         config.LossProcess.BadLossRate,
			GoodDuration:        config.LossProcess.GoodDuration,
			BadDuration:         config.LossProcess.BadDuration,
		},
		Duplication: scenariomodels.DuplicationConfig{
			DelayProfile: plan.NetworkProfileName(uint8(config.Duplication.DelayProfile)),
			Probability:  config.Duplication.Probability,
			Delay:        config.Duplication.Delay,
		},
		BandwidthBitsPerSecond:      config.BandwidthBitsPerSecond,
		PacketTravelTime:            config.PacketTravelTime,
		QueueCapacity:               config.QueueCapacity,
		LossRate:                    config.LossRate,
		QueuePolicy:                 config.QueuePolicy.String(),
		CongestionSojournThreshold:  config.CongestionSojournThreshold,
		CongestionThresholdPercent:  config.CongestionThresholdPercent,
		CongestionSignalProbability: config.CongestionSignalProbability,
	}
}

func configuredQueuePolicy(name string) network.QueuePolicy {
	switch name {
	case "":
		return network.QueueDefault
	case "tailDrop":
		return network.QueueTailDrop
	case "threshold":
		return network.QueueThreshold
	case "sojournThreshold":
		return network.QueueSojournThreshold
	default:
		panic("simulation: queue policy was not validated before Start")
	}
}
