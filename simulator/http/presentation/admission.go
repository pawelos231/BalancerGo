package presentation

import (
	"strconv"

	"load-balancer/http/contract"
	"load-balancer/nodes/server"
)

func admissionStats(state server.AdmissionStats) *contract.AdmissionStats {
	return &contract.AdmissionStats{
		SYNCookieChallengesSent:           strconv.FormatUint(state.SYNCookieChallengesSent, 10),
		SYNCookieAcceptedConnections:      strconv.FormatUint(state.SYNCookieAcceptedConnections, 10),
		SYNCookieValidationDroppedPackets: strconv.FormatUint(state.SYNCookieValidationDroppedPackets, 10),
		HandshakeLimitDroppedPackets:      strconv.FormatUint(state.HandshakeLimitDroppedPackets, 10),
		DroppedPackets:                    strconv.FormatUint(state.DroppedPackets, 10),
		GlobalRateLimitDroppedPackets:     strconv.FormatUint(state.GlobalRateLimitDroppedPackets, 10),
		IPRateLimitDroppedPackets:         strconv.FormatUint(state.IPRateLimitDroppedPackets, 10),
		IPStateLimitDroppedPackets:        strconv.FormatUint(state.IPStateLimitDroppedPackets, 10),
		TrackedIPCount:                    state.TrackedIPCount,
	}
}

// Rate-limit drops precede CPU; handshake-limit drops occur after CPU at new-SYN admission.
func appendAdmissionMetrics(metrics []nodeMetric, state server.AdmissionStats) []nodeMetric {
	return append(metrics,
		nodeMetric{
			"synCookieChallengesSent", "SYN-cookie challenges sent", "packets",
			integerMetric(state.SYNCookieChallengesSent), false,
		},
		nodeMetric{
			"synCookieAcceptedConnections", "Connections accepted with SYN cookies", "connections",
			integerMetric(state.SYNCookieAcceptedConnections), false,
		},
		nodeMetric{
			"synCookieValidationDroppedPackets", "Invalid SYN-cookie reply drops", "packets",
			integerMetric(state.SYNCookieValidationDroppedPackets), false,
		},
		nodeMetric{
			"handshakeLimitDroppedPackets", "Pending-handshake limit drops", "packets",
			integerMetric(state.HandshakeLimitDroppedPackets), false,
		},
		nodeMetric{"admissionDroppedPackets", "TCP admission drops", "packets", integerMetric(state.DroppedPackets), false},
		nodeMetric{
			"globalRateLimitDroppedPackets", "Backend-wide rate-limit drops", "packets",
			integerMetric(state.GlobalRateLimitDroppedPackets), false,
		},
		nodeMetric{
			"ipRateLimitDroppedPackets", "Source-IP rate-limit drops", "packets",
			integerMetric(state.IPRateLimitDroppedPackets), false,
		},
		nodeMetric{
			"ipStateLimitDroppedPackets", "Source-IP state-limit drops", "packets",
			integerMetric(state.IPStateLimitDroppedPackets), false,
		},
		nodeMetric{"trackedIPCount", "Tracked source-IP buckets", "sources", integerMetric(state.TrackedIPCount), false},
	)
}
