package app

import (
	"errors"
	"flag"
	"time"

	"load-balancer/internal/network/protocols/tcp"
	"load-balancer/nodes/balancer"
)

// registerTCPFlags keeps congestion, retry timing and idle cleanup configurable.
func (c *configuration) registerTCPFlags() {
	flag.IntVar(&c.mssBytes, "tcp-mss", tcp.DefaultMSSBytes,
		"manual maximum TCP payload bytes per data segment (1..65495)")
	flag.BoolVar(&c.sackEnabled, "sack-enabled", false,
		"negotiate selective ACKs; requires Reno, NewReno, CUBIC or BBR and fast retransmit")
	flag.BoolVar(&c.ecnEnabled, "ecn-enabled", false,
		"negotiate ECN congestion signaling; requires Reno, NewReno, Tahoe or CUBIC")
	delayedACK := tcp.DefaultDelayedACKConfig()
	c.delayedACKConfig = &delayedACK
	flag.BoolVar(&c.delayedACKConfig.Enabled, "tcp-delayed-ack", delayedACK.Enabled,
		"group ordinary data ACKs until the segment threshold or virtual timer")
	flag.IntVar(&c.delayedACKConfig.SegmentsPerACK, "tcp-delayed-ack-segments", delayedACK.SegmentsPerACK,
		"new in-order segments per ACK (1..2)")
	flag.DurationVar(&c.delayedACKConfig.MaxDelay, "tcp-delayed-ack-max-delay", delayedACK.MaxDelay,
		"maximum virtual wait from the first unacknowledged arrival (positive, at most 500ms)")
	c.rto = tcp.DefaultRTOConfig()
	c.congestion = tcp.DefaultCongestionConfig()
	closeConfig := tcp.DefaultCloseConfig()
	c.closeConfig = &closeConfig
	clientIdle, halfOpenIdle, establishedIdle := c.effectiveIdleTimeouts()
	c.clientIdleTimeout = &clientIdle
	c.lbHalfOpenIdleTimeout = &halfOpenIdle
	c.lbEstablishedIdleTimeout = &establishedIdle
	closingIdle, resetIdle := c.effectiveLBFinalIdleTimeouts()
	c.lbClosingIdleTimeout = &closingIdle
	c.lbResetIdleTimeout = &resetIdle
	backendHalfOpen, backendEstablished := c.effectiveBackendIdleTimeouts()
	c.backendHalfOpenIdleTimeout = &backendHalfOpen
	c.backendEstablishedIdleTimeout = &backendEstablished
	flag.DurationVar(&c.closeConfig.MSL, "tcp-msl", closeConfig.MSL,
		"maximum segment lifetime; TIME_WAIT lasts twice this virtual duration")
	flag.DurationVar(&c.closeConfig.FinWaitTimeout, "tcp-fin-wait-timeout", closeConfig.FinWaitTimeout,
		"maximum virtual wait for the peer FIN after our FIN is acknowledged")
	flag.IntVar(&c.closeConfig.MaxFINRetries, "tcp-fin-retries", closeConfig.MaxFINRetries,
		"maximum FIN retransmissions after the first send (0..30)")

	flag.Func(
		"tcp-congestion-control",
		"TCP congestion control: none, reno, newReno, tahoe, cubic or bbr (default reno)",
		func(value string) error {
			if !tcp.CongestionMode(value).Valid() {
				return errors.New(
					"tcp.congestionControl.mode: must be none, reno, newReno, tahoe, cubic or bbr",
				)
			}
			c.congestion.Mode = tcp.CongestionMode(value)
			return nil
		},
	)
	flag.IntVar(
		&c.congestion.InitialWindowSegments,
		"tcp-initial-window",
		c.congestion.InitialWindowSegments,
		"initial TCP congestion window in MSS-sized segments (default 4, 3 or 2 depending on MSS)",
	)
	flag.IntVar(
		&c.congestion.MaximumWindowSegments,
		"tcp-maximum-window",
		c.congestion.MaximumWindowSegments,
		"maximum congestion window in MSS-sized segments; 0 leaves it uncapped",
	)
	flag.BoolVar(
		&c.congestion.FastRetransmit,
		"tcp-fast-retransmit",
		c.congestion.FastRetransmit,
		"retry after three duplicate ACKs; the selected algorithm chooses its window response",
	)
	flag.BoolVar(
		&c.congestion.CubicFastConvergence,
		"tcp-cubic-fast-convergence",
		c.congestion.CubicFastConvergence,
		"enable CUBIC fast convergence; disable for experiments with one flow",
	)
	flag.Uint64Var(
		&c.congestion.InitialSlowStartThresholdBytes,
		"tcp-slow-start-threshold",
		c.congestion.InitialSlowStartThresholdBytes,
		"initial TCP slow-start threshold in bytes (at least twice the MSS)",
	)

	flag.Func(
		"tcp-rto-mode",
		"TCP retransmission timing: fixed or adaptive (default adaptive)",
		func(value string) error {
			if value != string(tcp.RTOFixed) && value != string(tcp.RTOAdaptive) {
				return errors.New("tcp.rto.mode: must be fixed or adaptive")
			}
			c.rto.Mode = tcp.RTOMode(value)
			return nil
		},
	)
	flag.BoolVar(
		&c.rto.ExponentialBackoff,
		"tcp-rto-backoff",
		c.rto.ExponentialBackoff,
		"double the retransmission delay after a timeout",
	)
	flag.DurationVar(
		&c.rto.InitialTimeout,
		"tcp-rto-initial",
		c.rto.InitialTimeout,
		"initial virtual TCP retransmission timeout",
	)
	flag.DurationVar(
		&c.rto.MinimumTimeout,
		"tcp-rto-minimum",
		c.rto.MinimumTimeout,
		"minimum virtual TCP retransmission timeout",
	)
	flag.DurationVar(
		&c.rto.MaximumTimeout,
		"tcp-rto-maximum",
		c.rto.MaximumTimeout,
		"maximum virtual TCP retransmission timeout",
	)
	flag.DurationVar(
		c.clientIdleTimeout,
		"tcp-idle-timeout",
		clientIdle,
		"client idle timeout; 0 disables idle cleanup",
	)
	flag.DurationVar(
		c.backendHalfOpenIdleTimeout,
		"backend-half-open-idle-timeout",
		backendHalfOpen,
		"backend handshake deadline; 0 disables cleanup",
	)
	flag.DurationVar(
		c.backendEstablishedIdleTimeout,
		"backend-established-idle-timeout",
		backendEstablished,
		"backend connection idle timeout; 0 disables cleanup",
	)
	flag.DurationVar(
		c.lbHalfOpenIdleTimeout,
		"lb-half-open-idle-timeout",
		halfOpenIdle,
		"LB half-open idle timeout; 0 disables cleanup",
	)
	flag.DurationVar(
		c.lbEstablishedIdleTimeout,
		"lb-established-idle-timeout",
		establishedIdle,
		"LB established idle timeout; 0 disables cleanup",
	)
	flag.DurationVar(
		c.lbClosingIdleTimeout,
		"lb-closing-idle-timeout",
		closingIdle,
		"LB closing idle timeout; 0 disables cleanup",
	)
	flag.DurationVar(
		c.lbResetIdleTimeout,
		"lb-reset-idle-timeout",
		resetIdle,
		"LB reset idle timeout; 0 disables cleanup",
	)
}

// effectiveMSSBytes supplies the shared default for older internal configurations.
func (c configuration) effectiveMSSBytes() int {
	if c.mssBytes == 0 {
		return tcp.DefaultMSSBytes
	}
	return c.mssBytes
}

// effectiveDelayedACKConfig keeps older configurations on immediate ACKs.
func (c configuration) effectiveDelayedACKConfig() tcp.DelayedACKConfig {
	if c.delayedACKConfig == nil {
		return tcp.DefaultDelayedACKConfig()
	}
	return *c.delayedACKConfig
}

// effectiveCloseConfig supplies shared defaults for older internal configurations.
func (c configuration) effectiveCloseConfig() tcp.CloseConfig {
	if c.closeConfig == nil {
		return tcp.DefaultCloseConfig()
	}
	return *c.closeConfig
}

// resolveCongestionFlagDefaults adapts omitted values after all flags are parsed.
// Explicit experimental windows and thresholds keep their supplied values.
func (c *configuration) resolveCongestionFlagDefaults() {
	explicitFastRetransmit := false
	explicitWindow := false
	explicitThreshold := false
	flag.Visit(func(option *flag.Flag) {
		switch option.Name {
		case "tcp-fast-retransmit":
			explicitFastRetransmit = true
		case "tcp-initial-window":
			explicitWindow = true
		case "tcp-slow-start-threshold":
			explicitThreshold = true
		}
	})

	defaults := tcp.DefaultCongestionConfigForMSS(c.effectiveMSSBytes())
	if !explicitWindow {
		c.congestion.InitialWindowSegments = defaults.InitialWindowSegments
	}
	if !explicitThreshold {
		c.congestion.InitialSlowStartThresholdBytes = defaults.InitialSlowStartThresholdBytes
	}
	if c.congestion.Mode == tcp.CongestionNone && !explicitFastRetransmit {
		c.congestion.FastRetransmit = false
	}
}

// effectiveRTOConfig keeps older internal configurations on the shared TCP defaults.
// A supplied mode marks a complete policy, including an explicit false backoff.
func (c configuration) effectiveRTOConfig() tcp.RTOConfig {
	if c.rto.Mode == "" {
		return tcp.DefaultRTOConfig()
	}
	return c.rto
}

// effectiveCongestionConfig gives older internal configurations the shared defaults.
// The explicit mode none preserves the earlier receive-window-only sender limit.
func (c configuration) effectiveCongestionConfig() tcp.CongestionConfig {
	if c.congestion.Mode == "" {
		return tcp.DefaultCongestionConfigForMSS(c.effectiveMSSBytes())
	}
	return c.congestion
}

// effectiveIdleTimeouts distinguishes omitted limits from explicitly disabled zeroes.
func (c configuration) effectiveIdleTimeouts() (client, halfOpen, established time.Duration) {
	client = tcp.DefaultClientIdleTimeout
	halfOpen = balancer.DefaultLBHalfOpenIdleTimeout
	established = balancer.DefaultLBEstablishedIdleTimeout
	if c.clientIdleTimeout != nil {
		client = *c.clientIdleTimeout
	}
	if c.lbHalfOpenIdleTimeout != nil {
		halfOpen = *c.lbHalfOpenIdleTimeout
	}
	if c.lbEstablishedIdleTimeout != nil {
		established = *c.lbEstablishedIdleTimeout
	}
	return
}

// effectiveLBFinalIdleTimeouts keeps closing and reset limits independent of endpoint timers.
func (c configuration) effectiveLBFinalIdleTimeouts() (closing, reset time.Duration) {
	closing = balancer.DefaultLBClosingIdleTimeout
	reset = balancer.DefaultLBResetIdleTimeout
	if c.lbClosingIdleTimeout != nil {
		closing = *c.lbClosingIdleTimeout
	}
	if c.lbResetIdleTimeout != nil {
		reset = *c.lbResetIdleTimeout
	}
	return
}

// effectiveBackendIdleTimeouts keeps omitted settings distinct from disabled cleanup.
func (c configuration) effectiveBackendIdleTimeouts() (halfOpen, established time.Duration) {
	halfOpen = tcp.DefaultBackendHalfOpenIdleTimeout
	established = tcp.DefaultBackendEstablishedIdleTimeout

	if c.backendHalfOpenIdleTimeout != nil {
		halfOpen = *c.backendHalfOpenIdleTimeout
	}
	if c.backendEstablishedIdleTimeout != nil {
		established = *c.backendEstablishedIdleTimeout
	}
	return
}
