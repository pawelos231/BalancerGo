package resolution

import (
	"fmt"
	"math"

	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/network/protocols/tcp"
)

// normalizeCongestion fills omitted fields and keeps byte-window arithmetic in range.
func normalizeCongestion(config models.CongestionConfig, mssBytes int) (models.NormalizedCongestionConfig, error) {
	defaults := tcp.DefaultCongestionConfigForMSS(mssBytes)
	resolved := models.NormalizedCongestionConfig{
		Mode:                           string(defaults.Mode),
		CubicFastConvergence:           defaults.CubicFastConvergence,
		InitialWindowSegments:          defaults.InitialWindowSegments,
		InitialSlowStartThresholdBytes: defaults.InitialSlowStartThresholdBytes,
	}
	if config.Mode != nil {
		resolved.Mode = *config.Mode
	}
	if config.CubicFastConvergence != nil {
		resolved.CubicFastConvergence = *config.CubicFastConvergence
	}
	if config.InitialWindowSegments != nil {
		resolved.InitialWindowSegments = *config.InitialWindowSegments
	}
	if config.MaximumWindowSegments != nil {
		resolved.MaximumWindowSegments = *config.MaximumWindowSegments
	}
	if config.InitialSlowStartThresholdBytes != nil {
		resolved.InitialSlowStartThresholdBytes = *config.InitialSlowStartThresholdBytes
	}

	if !tcp.CongestionMode(resolved.Mode).Valid() {
		return models.NormalizedCongestionConfig{}, fmt.Errorf(
			"tcp.congestionControl.mode: must be none, reno, newReno, tahoe, cubic or bbr",
		)
	}

	// Each enabled algorithm can detect losses early and choose its own window response.
	resolved.FastRetransmit = resolved.Mode != string(tcp.CongestionNone) && defaults.FastRetransmit
	if config.FastRetransmit != nil {
		resolved.FastRetransmit = *config.FastRetransmit
	}
	if resolved.FastRetransmit && resolved.Mode == string(tcp.CongestionNone) {
		return models.NormalizedCongestionConfig{}, fmt.Errorf(
			"tcp.congestionControl.fastRetransmit: " +
				"requires Reno, NewReno, Tahoe, CUBIC or BBR congestion control",
		)
	}

	// A segment count multiplied by this MSS must fit the sender's byte counters.
	maximumSegments := math.MaxInt64 / mssBytes
	if resolved.MaximumWindowSegments < 0 || resolved.MaximumWindowSegments > maximumSegments {
		return models.NormalizedCongestionConfig{}, fmt.Errorf(
			"tcp.congestionControl.maximumWindowSegments: must be in 0..%d; zero disables the cap",
			maximumSegments,
		)
	}
	if resolved.MaximumWindowSegments != 0 && resolved.Mode == string(tcp.CongestionNone) {
		return models.NormalizedCongestionConfig{}, fmt.Errorf(
			"tcp.congestionControl.maximumWindowSegments: requires congestion control",
		)
	}
	if resolved.InitialWindowSegments < 1 || resolved.InitialWindowSegments > maximumSegments {
		return models.NormalizedCongestionConfig{}, fmt.Errorf(
			"tcp.congestionControl.initialWindowSegments: must be in 1..%d",
			maximumSegments,
		)
	}
	minimumThresholdBytes := uint64(2 * mssBytes)
	if resolved.InitialSlowStartThresholdBytes < minimumThresholdBytes ||
		resolved.InitialSlowStartThresholdBytes > math.MaxInt64 {
		return models.NormalizedCongestionConfig{}, fmt.Errorf(
			"tcp.congestionControl.initialSlowStartThresholdBytes: must be in %d..%d",
			minimumThresholdBytes,
			int64(math.MaxInt64),
		)
	}
	return resolved, nil
}
