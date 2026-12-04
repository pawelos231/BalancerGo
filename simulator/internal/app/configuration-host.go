package app

import (
	"flag"

	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/experiment/scenario/resolution"
)

// hostInput keeps explicit zero cost and queue capacity in the scenario document.
func hostInput(config scenariomodels.NormalizedHostConfig) *scenariomodels.HostConfig {
	input := &scenariomodels.HostConfig{
		Cores:                &config.Cores,
		PacketProcessingTime: &config.PacketProcessingTime,
		QueueCapacity:        &config.QueueCapacity,
	}
	if config.PacketProcessingTimeProfile != "" {
		input.PacketProcessingTime = nil
		input.PacketProcessingTimeProfile = &config.PacketProcessingTimeProfile
	}
	return input
}

// effectiveHostConfig supplies defaults for older callers that omit host settings.
func effectiveHostConfig(input *scenariomodels.HostConfig) scenariomodels.NormalizedHostConfig {
	resolved := resolution.DefaultHostConfig()
	if input == nil {
		return resolved
	}
	if input.Cores != nil {
		resolved.Cores = *input.Cores
	}
	if input.PacketProcessingTime != nil {
		resolved.PacketProcessingTime = *input.PacketProcessingTime
	}
	if input.PacketProcessingTimeProfile != nil {
		resolved.PacketProcessingTimeProfile = *input.PacketProcessingTimeProfile
	}
	if input.QueueCapacity != nil {
		resolved.QueueCapacity = *input.QueueCapacity
	}
	return resolved
}

// registerHostFlags exposes separate CPU limits for the LB and all generated backends.
func (c *configuration) registerHostFlags() {
	c.lbHost = hostInput(resolution.DefaultHostConfig())
	c.backendHost = hostInput(resolution.DefaultHostConfig())
	for _, entry := range []struct {
		prefix string
		config *scenariomodels.HostConfig
	}{
		{prefix: "lb", config: c.lbHost},
		{prefix: "backend", config: c.backendHost},
	} {
		flag.IntVar(entry.config.Cores, entry.prefix+"-cpu-cores", *entry.config.Cores,
			"virtual cores available for packet processing (1..1024)")
		flag.DurationVar(entry.config.PacketProcessingTime,
			entry.prefix+"-packet-processing-time", *entry.config.PacketProcessingTime,
			"virtual CPU time per packet; zero disables the CPU limit")
		flag.IntVar(entry.config.QueueCapacity, entry.prefix+"-cpu-queue", *entry.config.QueueCapacity,
			"waiting packets in the CPU queue, excluding packets on active cores")
	}
}
