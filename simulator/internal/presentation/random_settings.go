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
		value := contract.BandwidthProcessConfig(config.BandwidthProcess)
		bandwidth = &value
	}
	if config.LossProcess != (network.LossProcessConfig{}) {
		value := contract.LossProcessConfig(config.LossProcess)
		loss = &value
	}
	if config.Duplication != (network.DuplicationConfig{}) {
		value := contract.DuplicationConfig(config.Duplication)
		duplication = &value
	}
	return bandwidth, loss, duplication
}
