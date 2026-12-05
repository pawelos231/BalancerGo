package app

import (
	"fmt"

	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/network/protocols/tcp"
)

// scenarioDefinition maps CLI settings directly to a one-state scenario document.
// Shared ingress, endpoint links and forwarding keep their independent settings.
func (c configuration) scenarioDefinition() scenariomodels.Scenario {
	mssBytes := c.effectiveMSSBytes()
	receiveBufferBytes := c.receiveBufferBytes
	if receiveBufferBytes == 0 {
		receiveBufferBytes = tcp.DefaultReceiveBufferBytes
	}
	rto := c.effectiveRTOConfig()
	closeConfig := c.effectiveCloseConfig()
	delayedACK := c.effectiveDelayedACKConfig()
	mode := string(rto.Mode)
	congestion := c.effectiveCongestionConfig()
	congestionMode := string(congestion.Mode)
	clientIdle, halfOpenIdle, establishedIdle := c.effectiveIdleTimeouts()
	closingIdle, resetIdle := c.effectiveLBFinalIdleTimeouts()
	backendHalfOpen, backendEstablished := c.effectiveBackendIdleTimeouts()

	backends := make([]scenariomodels.BackendStateConfig, c.servers)
	for i := range backends {
		backends[i] = scenariomodels.BackendStateConfig{
			ID:      fmt.Sprintf("srv-%02d", i),
			Name:    fmt.Sprintf("backend-%02d", i),
			Address: fmt.Sprintf("10.0.%d.%d", i/254, i%254+1),
			Port:    80,
			Host:    *hostInput(effectiveHostConfig(c.backendHost)),
		}
	}

	fixed := scenariomodels.FixedConfig{
		TCP: scenariomodels.TCPConfig{
			MSSBytes:           &mssBytes,
			ReceiveBufferBytes: &receiveBufferBytes,
			SACKEnabled:        &c.sackEnabled,
			ECNEnabled:         &c.ecnEnabled,
			DelayedACK: scenariomodels.DelayedACKConfig{
				Enabled:        &delayedACK.Enabled,
				SegmentsPerACK: &delayedACK.SegmentsPerACK,
				MaxDelay:       &delayedACK.MaxDelay,
			},
			Close: scenariomodels.CloseConfig{
				MSL: &closeConfig.MSL, FinWaitTimeout: &closeConfig.FinWaitTimeout,
				MaxFINRetries: &closeConfig.MaxFINRetries,
			},
			RTO: scenariomodels.RTOConfig{
				Mode:               &mode,
				ExponentialBackoff: &rto.ExponentialBackoff,
				InitialTimeout:     &rto.InitialTimeout,
				MinimumTimeout:     &rto.MinimumTimeout,
				MaximumTimeout:     &rto.MaximumTimeout,
			},
			ClientIdleTimeout:             &clientIdle,
			BackendHalfOpenIdleTimeout:    &backendHalfOpen,
			BackendEstablishedIdleTimeout: &backendEstablished,
			CongestionControl: scenariomodels.CongestionConfig{
				Mode:                           &congestionMode,
				FastRetransmit:                 &congestion.FastRetransmit,
				CubicFastConvergence:           &congestion.CubicFastConvergence,
				InitialWindowSegments:          &congestion.InitialWindowSegments,
				MaximumWindowSegments:          &congestion.MaximumWindowSegments,
				InitialSlowStartThresholdBytes: &congestion.InitialSlowStartThresholdBytes,
			},
		},
		Execution: scenariomodels.ExecutionConfig{
			Duration:         c.duration,
			SnapshotInterval: c.snapshotInterval,
			Seed:             c.seed,
			Speed:            c.speed,
			MaxEvents:        c.maxEvents,
		},
		Network: scenariomodels.NetworkConfig{
			Defaults: scenariomodels.LinkConfig{
				BandwidthBitsPerSecond:      c.bandwidth,
				PacketTravelTime:            c.packetTravelTime,
				QueueCapacity:               c.queue,
				LossRate:                    c.loss,
				QueuePolicy:                 c.queuePolicy,
				CongestionSojournThreshold:  c.congestionSojournThreshold,
				CongestionThresholdPercent:  c.congestionThresholdPercent,
				CongestionSignalProbability: c.congestionSignalProbability,
			},
		},
		LoadBalancer: scenariomodels.FixedLoadBalancerConfig{ID: "lb"},
		Workload: scenariomodels.WorkloadDefaultsConfig{
			Defaults: scenariomodels.StreamConfig{
				Packets:   c.packets,
				Bytes:     c.streamBytes,
				PacketGap: c.packetGap,
			},
		},
	}
	initial := scenariomodels.StateConfig{
		Resources: scenariomodels.StateResourcesConfig{
			LoadBalancer: scenariomodels.LoadBalancerStateConfig{
				Algorithm:               c.algorithm,
				Host:                    *hostInput(effectiveHostConfig(c.lbHost)),
				Ingress:                 c.ingress,
				ForwardingBitsPerSecond: c.forwardingBitsPerSecond,
				MappingTimeouts: scenariomodels.LoadBalancerTimeoutConfig{
					HalfOpenIdleTimeout:    &halfOpenIdle,
					EstablishedIdleTimeout: &establishedIdle,
					ClosingIdleTimeout:     &closingIdle,
					ResetIdleTimeout:       &resetIdle,
				},
			},
			Backends: backends,
		},
		Workload: scenariomodels.StateWorkloadConfig{
			ClientGroups: []scenariomodels.ClientGroup{{
				ID:        "clients",
				Count:     c.clients,
				ClientGap: c.clientGap,
			}},
		},
	}
	return scenariomodels.Scenario{
		ScenarioVersion: scenariomodels.CurrentScenarioVersion,
		Fixed:           fixed,
		States:          map[string]scenariomodels.StateConfig{"0": initial},
	}
}
