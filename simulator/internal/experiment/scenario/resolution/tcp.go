package resolution

import (
	"fmt"
	"math"
	"time"

	"load-balancer/algorithms"
	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/experiment/scenario/validators"
	"load-balancer/internal/network/protocols/tcp"
	"load-balancer/nodes/balancer"
)

// normalizeTCP fills omitted settings without treating explicit zero as a default.
func normalizeTCP(config models.TCPConfig) (models.NormalizedTCPConfig, error) {
	mssBytes := tcp.DefaultMSSBytes
	if config.MSSBytes != nil {
		mssBytes = *config.MSSBytes
	}
	if !tcp.ValidMSSBytes(mssBytes) {
		return models.NormalizedTCPConfig{}, fmt.Errorf("tcp.mssBytes: must be in 1..%d", tcp.MaxMSSBytes)
	}

	capacity := tcp.DefaultReceiveBufferBytes
	if config.ReceiveBufferBytes != nil {
		capacity = *config.ReceiveBufferBytes
	}
	windowScaling := config.WindowScaling != nil && *config.WindowScaling
	maximumBuffer := tcp.DefaultReceiveBufferBytes
	if windowScaling {
		maximumBuffer = tcp.MaxReceiveBufferBytes
	}
	if capacity < 1 || capacity > maximumBuffer {
		return models.NormalizedTCPConfig{}, fmt.Errorf("tcp.receiveBufferBytes: must be in 1..%d with windowScaling=%t", maximumBuffer, windowScaling)
	}

	rto, err := normalizeRTO(config.RTO)
	if err != nil {
		return models.NormalizedTCPConfig{}, err
	}
	congestion, err := normalizeCongestion(config.CongestionControl, mssBytes)
	if err != nil {
		return models.NormalizedTCPConfig{}, err
	}
	delayedACK, err := normalizeDelayedACK(config.DelayedACK)
	if err != nil {
		return models.NormalizedTCPConfig{}, err
	}
	ecnEnabled := config.ECNEnabled != nil && *config.ECNEnabled
	if ecnEnabled && congestion.Mode == string(tcp.CongestionBBR) {
		return models.NormalizedTCPConfig{}, fmt.Errorf("tcp.ECNenabled: BBRv1 does not support ECN")
	}
	if ecnEnabled && congestion.Mode == string(tcp.CongestionNone) {
		return models.NormalizedTCPConfig{}, fmt.Errorf("tcp.ECNenabled: requires congestion control")
	}

	// SACK recovery replaces classic recovery only for the supported profiles.
	sackEnabled := config.SACKEnabled != nil && *config.SACKEnabled
	if sackEnabled {
		supportedMode := congestion.Mode == string(tcp.CongestionReno) ||
			congestion.Mode == string(tcp.CongestionNewReno) ||
			congestion.Mode == string(tcp.CongestionCubic) || congestion.Mode == string(tcp.CongestionBBR)
		if !supportedMode || !congestion.FastRetransmit {
			return models.NormalizedTCPConfig{}, fmt.Errorf(
				"tcp.sackEnabled: requires Reno, NewReno, CUBIC or BBR with fastRetransmit enabled",
			)
		}
	}

	recovery := ""
	if config.Recovery != nil {
		recovery = *config.Recovery
		if !tcp.RecoveryMode(recovery).Valid() {
			return models.NormalizedTCPConfig{}, fmt.Errorf("tcp.recovery: must be classic or prr")
		}
		if recovery == string(tcp.RecoveryPRR) && (!sackEnabled || !congestion.FastRetransmit ||
			congestion.Mode == string(tcp.CongestionBBR)) {
			return models.NormalizedTCPConfig{}, fmt.Errorf("tcp.recovery: prr requires Reno, NewReno or CUBIC with SACK and fast retransmit enabled")
		}
	}

	closeConfig, err := normalizeClose(config.Close)
	if err != nil {
		return models.NormalizedTCPConfig{}, err
	}
	idleTimeout, err := normalizeIdleTimeout(
		config.ClientIdleTimeout,
		tcp.DefaultClientIdleTimeout,
		"tcp.clientIdleTimeoutNanoseconds",
	)
	if err != nil {
		return models.NormalizedTCPConfig{}, err
	}

	backendHalfOpen, err := normalizeIdleTimeout(
		config.BackendHalfOpenIdleTimeout,
		tcp.DefaultBackendHalfOpenIdleTimeout,
		"tcp.backendHalfOpenIdleTimeoutNanoseconds",
	)
	if err != nil {
		return models.NormalizedTCPConfig{}, err
	}

	backendEstablished, err := normalizeIdleTimeout(
		config.BackendEstablishedIdleTimeout,
		tcp.DefaultBackendEstablishedIdleTimeout,
		"tcp.backendEstablishedIdleTimeoutNanoseconds",
	)
	if err != nil {
		return models.NormalizedTCPConfig{}, err
	}

	return models.NormalizedTCPConfig{
		MSSBytes:                      mssBytes,
		ReceiveBufferBytes:            capacity,
		WindowScaling:                 windowScaling,
		Recovery:                      recovery,
		SACKEnabled:                   sackEnabled,
		ECNEnabled:                    ecnEnabled,
		DelayedACK:                    delayedACK,
		RTO:                           rto,
		Close:                         closeConfig,
		CongestionControl:             congestion,
		ClientIdleTimeout:             idleTimeout,
		BackendHalfOpenIdleTimeout:    backendHalfOpen,
		BackendEstablishedIdleTimeout: backendEstablished,
	}, nil
}

// normalizeClose validates twice-MSL arithmetic before shutdown schedules timers.
func normalizeClose(config models.CloseConfig) (models.NormalizedCloseConfig, error) {
	defaults := tcp.DefaultCloseConfig()
	resolved := models.NormalizedCloseConfig{
		MSL: defaults.MSL, FinWaitTimeout: defaults.FinWaitTimeout, MaxFINRetries: defaults.MaxFINRetries,
	}
	if config.MSL != nil {
		resolved.MSL = *config.MSL
	}
	if config.FinWaitTimeout != nil {
		resolved.FinWaitTimeout = *config.FinWaitTimeout
	}
	if config.MaxFINRetries != nil {
		resolved.MaxFINRetries = *config.MaxFINRetries
	}
	if resolved.MSL <= 0 || resolved.MSL > time.Duration(math.MaxInt64/2) {
		return models.NormalizedCloseConfig{}, fmt.Errorf("tcp.close.mslNanoseconds: must be positive and at most half the time.Duration range")
	}
	if resolved.FinWaitTimeout <= 0 {
		return models.NormalizedCloseConfig{}, fmt.Errorf("tcp.close.finWaitTimeoutNanoseconds: must be positive")
	}
	if resolved.MaxFINRetries < 0 || resolved.MaxFINRetries > 30 {
		return models.NormalizedCloseConfig{}, fmt.Errorf("tcp.close.maxFINRetries: must be in 0..30")
	}
	return resolved, nil
}

// normalizeRTO keeps timer limits positive and ordered: minimum <= initial <= maximum.
func normalizeRTO(config models.RTOConfig) (models.NormalizedRTOConfig, error) {
	defaults := tcp.DefaultRTOConfig()
	resolved := models.NormalizedRTOConfig{
		Mode:               string(defaults.Mode),
		ExponentialBackoff: defaults.ExponentialBackoff,
		InitialTimeout:     defaults.InitialTimeout,
		MinimumTimeout:     defaults.MinimumTimeout,
		MaximumTimeout:     defaults.MaximumTimeout,
	}
	if config.Mode != nil {
		resolved.Mode = *config.Mode
	}
	if config.ExponentialBackoff != nil {
		resolved.ExponentialBackoff = *config.ExponentialBackoff
	}
	if config.InitialTimeout != nil {
		resolved.InitialTimeout = *config.InitialTimeout
	}
	if config.MinimumTimeout != nil {
		resolved.MinimumTimeout = *config.MinimumTimeout
	}
	if config.MaximumTimeout != nil {
		resolved.MaximumTimeout = *config.MaximumTimeout
	}

	if resolved.Mode != string(tcp.RTOFixed) && resolved.Mode != string(tcp.RTOAdaptive) {
		return models.NormalizedRTOConfig{}, fmt.Errorf("tcp.rto.mode: must be fixed or adaptive")
	}
	nonpositiveTimeout := resolved.InitialTimeout <= 0 ||
		resolved.MinimumTimeout <= 0 || resolved.MaximumTimeout <= 0
	if nonpositiveTimeout {
		return models.NormalizedRTOConfig{}, fmt.Errorf("tcp.rto: initial, minimum and maximum timeouts must be positive")
	}
	limitsOutOfOrder := resolved.MinimumTimeout > resolved.InitialTimeout ||
		resolved.InitialTimeout > resolved.MaximumTimeout
	if limitsOutOfOrder {
		return models.NormalizedRTOConfig{}, fmt.Errorf("tcp.rto: require minimum <= initial <= maximum timeout")
	}
	return resolved, nil
}

// normalizeIdleTimeout permits zero to disable cleanup while rejecting negative delays.
func normalizeIdleTimeout(
	value *time.Duration,
	fallback time.Duration,
	path string,
) (time.Duration, error) {
	if value == nil {
		return fallback, nil
	}
	if *value < 0 {
		return 0, fmt.Errorf("%s: must be nonnegative; zero disables idle cleanup", path)
	}
	return *value, nil
}

// normalizeLoadBalancer resolves an independent idle limit for each mapping phase.
func normalizeLoadBalancer(
	config models.LoadBalancerStateConfig,
	id string,
	duration time.Duration,
	path string,
) (models.NormalizedLoadBalancerConfig, error) {
	if err := validators.ValidateLoadBalancer(config, path); err != nil {
		return models.NormalizedLoadBalancerConfig{}, err
	}
	host, err := normalizeHost(config.Host, duration, path+".host")
	if err != nil {
		return models.NormalizedLoadBalancerConfig{}, err
	}
	timeoutPath := path + ".mappingTimeouts"
	halfOpen, err := normalizeIdleTimeout(
		config.MappingTimeouts.HalfOpenIdleTimeout,
		balancer.DefaultLBHalfOpenIdleTimeout,
		timeoutPath+".halfOpenIdleTimeoutNanoseconds",
	)
	if err != nil {
		return models.NormalizedLoadBalancerConfig{}, err
	}
	established, err := normalizeIdleTimeout(
		config.MappingTimeouts.EstablishedIdleTimeout,
		balancer.DefaultLBEstablishedIdleTimeout,
		timeoutPath+".establishedIdleTimeoutNanoseconds",
	)
	if err != nil {
		return models.NormalizedLoadBalancerConfig{}, err
	}
	closing, err := normalizeIdleTimeout(
		config.MappingTimeouts.ClosingIdleTimeout,
		balancer.DefaultLBClosingIdleTimeout,
		timeoutPath+".closingIdleTimeoutNanoseconds",
	)
	if err != nil {
		return models.NormalizedLoadBalancerConfig{}, err
	}
	reset, err := normalizeIdleTimeout(
		config.MappingTimeouts.ResetIdleTimeout,
		balancer.DefaultLBResetIdleTimeout,
		timeoutPath+".resetIdleTimeoutNanoseconds",
	)
	if err != nil {
		return models.NormalizedLoadBalancerConfig{}, err
	}
	return models.NormalizedLoadBalancerConfig{
		ID:                      id,
		Algorithm:               config.Algorithm,
		HashVirtualNodes:        normalizedHashVirtualNodes(config),
		MaglevTableSize:         normalizedMaglevTableSize(config),
		Host:                    host,
		Ingress:                 config.Ingress,
		ForwardingBitsPerSecond: config.ForwardingBitsPerSecond,
		HalfOpenIdleTimeout:     halfOpen,
		EstablishedIdleTimeout:  established,
		ClosingIdleTimeout:      closing,
		ResetIdleTimeout:        reset,
	}, nil
}

// normalizedHashVirtualNodes keeps unused settings omitted; active rings default to 128.
func normalizedHashVirtualNodes(config models.LoadBalancerStateConfig) int {
	if config.HashVirtualNodes != nil {
		return *config.HashVirtualNodes
	}
	if config.Algorithm == "consistentHashing" {
		return algorithms.DefaultHashVirtualNodes
	}
	return 0
}

// normalizedMaglevTableSize keeps inactive omissions absent; an active table defaults to 65537.
func normalizedMaglevTableSize(config models.LoadBalancerStateConfig) int {
	if config.MaglevTableSize != nil {
		return *config.MaglevTableSize
	}
	if config.Algorithm == "maglev" {
		return algorithms.DefaultMaglevTableSize
	}
	return 0
}
