package presentation

import (
	"load-balancer/internal/contract"
	"load-balancer/network"
)

// randomLinkSettings omits disabled mechanisms, preserving existing scalar documents.
func randomLinkSettings(config network.Config) (*contract.BandwidthProcessConfig, *contract.LossProcessConfig, *contract.DuplicationConfig) {
	var bandwidth *contract.BandwidthProcessConfig
	var loss *contract.LossProcessConfig
	var duplication *contract.DuplicationConfig
	if config.BandwidthProcess != (network.BandwidthProcessConfig{}) {
		value := contract.BandwidthProcessConfig{
			ValueProfile:    config.BandwidthProcess.ValueProfile,
			Interval:        config.BandwidthProcess.Interval,
			IntervalProfile: config.BandwidthProcess.IntervalProfile,
		}
		bandwidth = &value
	}
	if config.LossProcess != (network.LossProcessConfig{}) {
		value := contract.LossProcessConfig{
			GoodLossRate:        config.LossProcess.GoodLossRate,
			BadLossRate:         config.LossProcess.BadLossRate,
			GoodDuration:        config.LossProcess.GoodDuration,
			GoodDurationProfile: config.LossProcess.GoodDurationProfile,
			BadDuration:         config.LossProcess.BadDuration,
			BadDurationProfile:  config.LossProcess.BadDurationProfile,
		}
		loss = &value
	}
	if config.Duplication != (network.DuplicationConfig{}) {
		value := contract.DuplicationConfig{
			Probability:  config.Duplication.Probability,
			Delay:        config.Duplication.Delay,
			DelayProfile: config.Duplication.DelayProfile,
		}
		duplication = &value
	}
	return bandwidth, loss, duplication
}
