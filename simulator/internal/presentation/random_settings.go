package presentation

import (
	"load-balancer/internal/contract"
	"load-balancer/scenario"
)

// randomLinkSettings omits disabled mechanisms, preserving existing scalar documents.
func randomLinkSettings(config scenario.LinkConfig) (*contract.BandwidthProcessConfig, *contract.LossProcessConfig, *contract.DuplicationConfig) {
	var bandwidth *contract.BandwidthProcessConfig
	var loss *contract.LossProcessConfig
	var duplication *contract.DuplicationConfig
	if config.BandwidthProcess != (scenario.BandwidthProcessConfig{}) {
		value := contract.BandwidthProcessConfig{
			ValueProfile:    config.BandwidthProcess.ValueProfile,
			Interval:        config.BandwidthProcess.Interval,
			IntervalProfile: config.BandwidthProcess.IntervalProfile,
		}
		bandwidth = &value
	}
	if config.LossProcess != (scenario.LossProcessConfig{}) {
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
	if config.Duplication != (scenario.DuplicationConfig{}) {
		value := contract.DuplicationConfig{
			Probability:  config.Duplication.Probability,
			Delay:        config.Duplication.Delay,
			DelayProfile: config.Duplication.DelayProfile,
		}
		duplication = &value
	}
	return bandwidth, loss, duplication
}
