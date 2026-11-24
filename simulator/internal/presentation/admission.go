package presentation

import (
	"strconv"

	"load-balancer/internal/contract"
	"load-balancer/model"
)

func admissionStats(state model.AdmissionStats) *contract.AdmissionStats {
	return &contract.AdmissionStats{
		DroppedPackets:                strconv.FormatUint(state.DroppedPackets, 10),
		GlobalRateLimitDroppedPackets: strconv.FormatUint(state.GlobalRateLimitDroppedPackets, 10),
		IPRateLimitDroppedPackets:     strconv.FormatUint(state.IPRateLimitDroppedPackets, 10),
		IPStateLimitDroppedPackets:    strconv.FormatUint(state.IPStateLimitDroppedPackets, 10),
		TrackedIPCount:                state.TrackedIPCount,
	}
}

// Admission drops are separate from CPU queue drops: these packets never reach that queue.
func appendAdmissionMetrics(metrics []nodeMetric, state model.AdmissionStats) []nodeMetric {
	return append(metrics,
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
