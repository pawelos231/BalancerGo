package presentation

import (
	"strconv"
	"time"

	"load-balancer/http/contract"
	"load-balancer/internal/control-plane"
	measurements "load-balancer/internal/control-plane/measurements"
)

// BuildControlDiagnostics maps detached owner observations into the public seconds/string contract.
func BuildControlDiagnostics(value controlplane.Diagnostics, now time.Duration) *contract.ControlPlaneDiagnostics {
	result := &contract.ControlPlaneDiagnostics{
		Summary: controlSummary(value.Summary),
		History: BuildControlHistory(value.History),
	}
	if value.Backend != nil {
		backend := value.Backend
		result.Backend = &contract.ControlPlaneBackend{
			BackendID:       backend.ID,
			NodeLifetime:    controlCounter(backend.NodeLifetime),
			BaseRevision:    controlCounter(backend.BaseRevision),
			Weights:         controlWeights(backend.BaseWeight, backend.ProposedWeight, backend.AppliedWeight),
			ObservedHealthy: backend.Probe.ObservedHealthy,
			Draining:        backend.Draining,
			Probe:           controlProbe(backend.Probe, backend.ProbeFresh, now),
			Report:          controlReport(backend.ResourceReport, backend.ResourceReportFresh, now),
		}
		if backend.LatencyProbe.AttemptCount > 0 {
			result.Backend.LatencyProbe = controlValue(controlProbe(backend.LatencyProbe, backend.LatencyProbeFresh, now))
		}
	}
	return result
}

// BuildControlHistory allocates a detached chronological public history for an explicit request.
func BuildControlHistory(value controlplane.History) contract.ControlPlaneHistory {
	result := contract.ControlPlaneHistory{
		Capacity: value.Capacity, DroppedRecordCount: controlCounter(value.DroppedRecordCount),
		Records: make([]contract.ControlPlaneRecord, len(value.Records)),
	}
	for index, record := range value.Records {
		mapped := contract.ControlPlaneRecord{
			Sequence: controlCounter(record.Sequence), ConfigurationRevision: controlCounter(record.ConfigurationRevision),
			VirtualTimeSeconds: controlSeconds(record.At), Policy: record.Policy, Reason: string(record.Reason),
			Source: controlSource(record.Source),
		}
		if record.HasBackend {
			mapped.BackendID = record.BackendID
			mapped.NodeLifetime = controlValue(controlCounter(record.NodeLifetime))
			mapped.BaseRevision = controlValue(controlCounter(record.BaseRevision))
			mapped.Weights = controlValue(controlWeights(record.BaseWeight, record.ProposedWeight, record.AppliedWeight))
		}
		result.Records[index] = mapped
	}
	return result
}

func controlSummary(value controlplane.Summary) contract.ControlPlaneSummary {
	result := contract.ControlPlaneSummary{
		Policy:                  value.Policy,
		DecisionClock:           value.DecisionClock,
		DecisionIntervalSeconds: controlSeconds(value.DecisionInterval),
		ReportIntervalSeconds:   controlSeconds(value.ReportInterval),
		FreshnessWindowSeconds:  controlSeconds(value.FreshnessWindow),
		CompletedDecisions:      controlCounter(value.CompletedDecisions),
		ChangedDecisions:        controlCounter(value.ChangedDecisions),
		RejectedBatches:         controlCounter(value.RejectedBatches),
		CPUAdmissionDrops:       controlCounter(value.CPUAdmissionDrops),
		HealthTransitions:       controlCounter(value.HealthTransitions),
		DrainTransitions:        controlCounter(value.DrainTransitions),
	}
	if value.HasRead {
		result.LastReadAtSeconds = controlValue(controlSeconds(value.LastReadAt))
	}
	if value.HasApply {
		result.LastApplyAtSeconds = controlValue(controlSeconds(value.LastApplyAt))
	}
	return result
}

func controlSource(value controlplane.Source) contract.ControlPlaneSource {
	result := contract.ControlPlaneSource{Kind: string(value.Kind)}
	if result.Kind == "" {
		result.Kind = "none"
	}
	switch value.Kind {
	case controlplane.SourceProbe, controlplane.SourceLatencyProbe:
		result.ProbeReplyCount = controlValue(controlCounter(value.ProbeToken.ReplyCount))
		result.ProbeTimeoutCount = controlValue(controlCounter(value.ProbeToken.TimeoutCount))
		if value.HasMeasurement {
			result.TimedOut = controlValue(value.TimedOut)
			if value.HasRTT {
				result.ResponseTimeSeconds = controlValue(controlSeconds(value.ResponseTime))
			}
		}
	case controlplane.SourceResourceReport:
		if value.HasMeasurement {
			result.ReportSequence = controlValue(controlCounter(value.ReportSequence))
			if value.HasPressure {
				result.LoadPressure = controlValue(value.Pressure)
			}
		}
	default:
		return result
	}
	if value.HasMeasurement {
		result.MeasuredAtSeconds = controlValue(controlSeconds(value.MeasuredAt))
		result.AgeSeconds = controlValue(controlSeconds(value.Age))
	}
	return result
}

func controlProbe(value measurements.ProbeObservation, fresh bool, now time.Duration) contract.ControlPlaneProbe {
	hasResult := value.ReplyCount > 0 || value.TimeoutCount > 0
	result := contract.ControlPlaneProbe{
		AttemptCount: controlCounter(value.AttemptCount),
		ReplyCount:   controlCounter(value.ReplyCount),
		TimeoutCount: controlCounter(value.TimeoutCount),
		HasResult:    hasResult,
		HasResponse:  value.HasResponse,
		Fresh:        hasResult && fresh,
	}
	if value.AttemptCount > 0 {
		result.LastAttemptAtSeconds = controlValue(controlSeconds(value.LastAttemptAt))
	}
	if hasResult {
		result.LastResultAtSeconds = controlValue(controlSeconds(value.LastResultAt))
		result.AgeSeconds = controlValue(controlSeconds(now - value.LastResultAt))
		result.LastResultSucceeded = controlValue(value.LastResultSucceeded)
	}
	if value.HasResponse {
		result.LastReplyAtSeconds = controlValue(controlSeconds(value.LastReplyAt))
		result.LastResponseTimeSeconds = controlValue(controlSeconds(value.LastResponseTime))
	}
	return result
}

func controlReport(value measurements.Observation, fresh bool, now time.Duration) contract.ControlPlaneReport {
	result := contract.ControlPlaneReport{HasReport: value.HasReport, Fresh: value.HasReport && fresh}
	if !value.HasReport {
		return result
	}
	report := value.Report
	result.Sequence = controlValue(controlCounter(report.Sequence))
	result.WindowStartSeconds = controlValue(controlSeconds(report.WindowStart))
	result.MeasuredAtSeconds = controlValue(controlSeconds(report.MeasuredAt))
	result.DeliveredAtSeconds = controlValue(controlSeconds(value.DeliveredAt))
	result.AgeSeconds = controlValue(controlSeconds(now - report.MeasuredAt))
	if pressure, known := controlplane.LoadPressure(report); known {
		result.LoadPressure = controlValue(pressure)
	}
	if report.HasCPUUtilization {
		result.CPUUtilization = controlValue(report.CPUUtilization)
	}
	if report.HasQueueOccupancy {
		result.CPUQueueOccupancy = controlValue(report.QueueOccupancy)
	}
	if report.ReturnQueueCapacity > 0 {
		result.ReturnQueueOccupancy = controlValue(float64(report.ReturnQueuedPackets) / float64(report.ReturnQueueCapacity))
	}
	if report.OfferedPackets > 0 {
		result.CPUQueueRejectionFraction = controlValue(float64(report.CPUQueueDroppedPackets) / float64(report.OfferedPackets))
	}
	if report.ReturnOfferedPackets > 0 {
		result.ReturnQueueRejectionFraction = controlValue(float64(report.ReturnQueueDroppedPackets) / float64(report.ReturnOfferedPackets))
	}
	return result
}

func controlWeights(base, proposed, applied float64) contract.RoutingWeightValues {
	return contract.RoutingWeightValues{Base: base, Proposed: proposed, Applied: applied}
}

func controlCounter(value uint64) string         { return strconv.FormatUint(value, 10) }
func controlSeconds(value time.Duration) float64 { return max(0, value.Seconds()) }
func controlValue[T any](value T) *T             { return &value }
