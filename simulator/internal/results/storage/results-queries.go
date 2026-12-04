package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"load-balancer/internal/results/metrics"
)

// Only these application-owned identifiers may be interpolated into queries.
// Client field names never become SQL identifiers directly.
var metricColumns = map[string]string{
	"txBytes":                           "tx_bytes",
	"rxBytes":                           "rx_bytes",
	"droppedPacketsCPU":                 "dropped_packets_cpu",
	"droppedPacketsNetwork":             "dropped_packets_network",
	"offeredPacketsCPU":                 "offered_packets_cpu",
	"offeredPacketsNetwork":             "offered_packets_network",
	"cpuUtilization":                    "cpu_utilization",
	"queuePackets":                      "queue_packets",
	"receivedDataPackets":               "received_data_packets",
	"dataACKPacketsSent":                "data_ack_packets_sent",
	"confirmedPayloadBytes":             "confirmed_payload_bytes",
	"cwndBytes":                         "cwnd_bytes",
	"cpuQueueWaitNanoseconds":           "cpu_queue_wait_ns",
	"networkQueueWaitNanoseconds":       "network_queue_wait_ns",
	"egressBandwidthBlockedNanoseconds": "egress_bandwidth_blocked_ns",
	"cwndBlockedNanoseconds":            "cwnd_blocked_ns",
	"rwndBlockedNanoseconds":            "rwnd_blocked_ns",
	"workloadGapWaitNanoseconds":        "workload_gap_wait_ns",
	"dataACKPendingNanoseconds":         "data_ack_pending_ns",
	"baseWeight":                        "base_weight",
	"proposedWeight":                    "proposed_weight",
	"appliedWeight":                     "applied_weight",
	"activeClients":                     "active_clients",
}

func validWindow(from, to int64) bool {
	return from >= 0 && to >= 0 && (to == 0 || to > from)
}

func historySection(config metrics.Config, kind string) *metrics.Section {
	switch kind {
	case metrics.KindLoadBalancer:
		return config.History.LoadBalancer
	case metrics.KindBackend:
		return config.History.Backends
	case metrics.KindClient:
		return config.History.Clients
	default:
		return nil
	}
}

func endpointSelected(section *metrics.Section, query MetricQuery) bool {
	if section == nil {
		return false
	}
	selection := section.Select
	if selection == nil || selection.All {
		return true
	}
	if query.EndpointID != "" && len(selection.IDs) != 0 && !slices.Contains(selection.IDs, query.EndpointID) {
		return false
	}
	if query.ClientGroupID != "" && len(selection.Groups) != 0 && !slices.Contains(selection.Groups, query.ClientGroupID) {
		return false
	}
	if query.EndpointKind == metrics.KindClient {
		group := clientGroup(query.EndpointID)
		if query.EndpointID != "" {
			if query.ClientGroupID != "" && query.ClientGroupID != group {
				return false
			}
			if len(selection.Groups) != 0 && !slices.Contains(selection.Groups, group) {
				return false
			}
		}
		if query.ClientGroupID != "" && len(selection.IDs) != 0 {
			for _, id := range selection.IDs {
				if clientGroup(id) == query.ClientGroupID {
					return true
				}
			}
			return false
		}
	}
	return true
}

func clientGroup(id string) string {
	if !strings.HasPrefix(id, "client/") {
		return ""
	}
	separator := strings.LastIndex(id, "/")
	if separator <= len("client/") {
		return ""
	}
	return id[len("client/"):separator]
}

func historyReason(history *MetricHistory, code string, missing ...string) {
	history.ReasonCode = code
	history.MissingFields = missing
	switch code {
	case "metricNotSelected":
		history.Message = "Reason: This metric was not selected in the sampler configuration."
	case "requiredFieldsNotSelected":
		history.Message = "Reason: Required fields were not selected: " + strings.Join(missing, ", ") + "."
	case "endpointNotSelected":
		history.Message = "Reason: This endpoint was outside the recording selection."
	case "noSamplesInRange":
		history.Message = "Reason: No stored samples are available in the requested range."
	case "insufficientSamples":
		history.Message = "Reason: Too few samples are available to calculate a counter delta."
	case "noOfferedPackets":
		history.Message = "Reason: No packets were offered to the resource in this interval."
	}
}

// QueryMetric performs differencing and bounded aggregation in PostgreSQL.
// Raw value mode is the arithmetic mean of recorded samples in each bucket.
// Counter rates first difference each endpoint over its actual observation gap,
// then sum endpoint rates at each timestamp and average those sums per bucket.
func (s *Store) QueryMetric(ctx context.Context, runID int64, query MetricQuery) (MetricHistory, error) {
	if s.pool == nil {
		return MetricHistory{}, ErrUnavailable
	}
	if !validWindow(query.FromNanoseconds, query.ToNanoseconds) ||
		len(metrics.FieldsForKind(query.EndpointKind)) == 0 ||
		(query.ClientGroupID != "" && query.EndpointKind != metrics.KindClient) {
		return MetricHistory{}, ErrInvalid
	}
	if query.Mode == "" {
		query.Mode = "value"
	}
	if query.Mode != "value" && query.Mode != "rate" {
		return MetricHistory{}, ErrInvalid
	}
	if query.MaxPoints <= 0 {
		query.MaxPoints = 500
	}
	if query.MaxPoints > 2000 {
		query.MaxPoints = 2000
	}
	fields := []string{query.Field}
	derived := false
	switch query.Field {
	case "cpuDropPercent":
		fields, derived = []string{"droppedPacketsCPU", "offeredPacketsCPU"}, true
	case "networkDropPercent":
		fields, derived = []string{"droppedPacketsNetwork", "offeredPacketsNetwork"}, true
	}
	var source metrics.Field
	for _, name := range fields {
		field, exists := metrics.FieldInfo(name)
		if !exists || metricColumns[name] == "" || !slices.Contains(field.Kinds, query.EndpointKind) {
			return MetricHistory{}, ErrInvalid
		}
		if query.Mode == "rate" && !field.Cumulative {
			return MetricHistory{}, ErrInvalid
		}
		source = field
	}
	if derived && query.Mode != "value" {
		return MetricHistory{}, ErrInvalid
	}
	run, err := s.queryMetadata(ctx, runID)
	if err != nil {
		return MetricHistory{}, err
	}
	history := MetricHistory{
		Field: query.Field, Unit: source.Unit, Mode: query.Mode, Aggregation: "sampleMean",
		Points: make([]MetricPoint, 0), HistoryManifest: run.HistoryManifest,
	}
	sqlMode := query.Mode
	if derived {
		history.Unit, history.Aggregation, sqlMode = "percent", "ratioOfSummedCounterDeltas", "drop"
	} else if query.Mode == "rate" {
		history.Unit += "/second"
		history.Aggregation = "sumEndpointRatesThenSampleMean"
	}
	var config metrics.Config
	if err := json.Unmarshal(run.MetricsConfig, &config); err != nil {
		return MetricHistory{}, fmt.Errorf("storage: invalid stored metrics configuration: %w", err)
	}
	section := historySection(config, query.EndpointKind)
	if !endpointSelected(section, query) {
		historyReason(&history, "endpointNotSelected")
		return history, nil
	}
	missing := make([]string, 0)
	for _, field := range fields {
		if !slices.Contains(section.Fields, field) {
			missing = append(missing, field)
		}
	}
	if len(missing) != 0 {
		if derived {
			historyReason(&history, "requiredFieldsNotSelected", missing...)
		} else {
			historyReason(&history, "metricNotSelected")
		}
		return history, nil
	}
	offeredColumn := ""
	if derived {
		offeredColumn = metricColumns[fields[1]]
	}
	rows, err := s.pool.Query(ctx, metricQuerySQL(metricColumns[fields[0]], offeredColumn, sqlMode),
		runID, query.EndpointKind, query.EndpointID, query.ClientGroupID,
		query.FromNanoseconds, query.ToNanoseconds, query.MaxPoints)
	if err != nil {
		return MetricHistory{}, err
	}
	defer rows.Close()
	var sourceCount, intervalCount, offeredCount int64
	for rows.Next() {
		var timestamp *int64
		var value, count *string
		if err := rows.Scan(&sourceCount, &intervalCount, &offeredCount, &timestamp, &value, &count); err != nil {
			return MetricHistory{}, err
		}
		if timestamp == nil || value == nil || count == nil {
			continue
		}
		contributing, err := strconv.ParseUint(*count, 10, 64)
		if err != nil {
			return MetricHistory{}, err
		}
		history.SampleCount += contributing
		history.Points = append(history.Points, MetricPoint{VirtualTimeNanoseconds: *timestamp, Value: decimalText(*value)})
	}
	if err := rows.Err(); err != nil {
		return MetricHistory{}, err
	}
	if len(history.Points) == 0 {
		switch {
		case sourceCount == 0:
			historyReason(&history, "noSamplesInRange")
		case intervalCount == 0:
			historyReason(&history, "insufficientSamples")
		case derived && offeredCount == 0:
			historyReason(&history, "noOfferedPackets")
		default:
			historyReason(&history, "noSamplesInRange")
		}
	}
	return history, nil
}

// QueryPercentiles uses completed phase observations only, independent of a
// transfer's later outcome. New percentiles are unavailable until persistence
// finalization confirms the run documents and history accounting.
func (s *Store) QueryPercentiles(ctx context.Context, runID int64, query PercentileQuery) (PercentileSummary, error) {
	if s.pool == nil {
		return PercentileSummary{}, ErrUnavailable
	}
	phaseColumns := map[string][2]string{
		"handshake": {"handshake_duration_ns", "handshake_completed_at_ns"},
		"payload":   {"payload_duration_ns", "final_data_ack_at_ns"},
		"transfer":  {"transfer_duration_ns", "final_data_ack_at_ns"},
		"lifetime":  {"connection_lifetime_ns", "client_ended_at_ns"},
	}
	columns, exists := phaseColumns[query.Phase]
	if !exists || !validWindow(query.FromNanoseconds, query.ToNanoseconds) {
		return PercentileSummary{}, ErrInvalid
	}
	run, err := s.queryMetadata(ctx, runID)
	if err != nil {
		return PercentileSummary{}, err
	}
	if run.PersistenceStatus != "success" {
		return PercentileSummary{}, ErrNotFinalized
	}
	result := PercentileSummary{
		Phase: query.Phase, Unit: "nanoseconds", Aggregation: "recordedCompletedPhases", HistoryManifest: run.HistoryManifest,
	}
	var count string
	err = s.pool.QueryRow(ctx, percentileQuerySQL(columns[0], columns[1]), runID,
		query.BackendID, query.ClientGroupID, query.ClientID,
		query.FromNanoseconds, query.ToNanoseconds,
	).Scan(&count, &result.Mean, &result.Min, &result.Max, &result.P95, &result.P99)
	if err != nil {
		return PercentileSummary{}, err
	}
	result.Count, err = strconv.ParseUint(count, 10, 64)
	if err != nil {
		return PercentileSummary{}, err
	}
	if result.Mean != nil {
		*result.Mean = decimalText(*result.Mean)
	}
	if result.Count == 0 {
		result.ReasonCode = "noSamplesInRange"
		result.Message = "Reason: No completed phase measurements are available in the requested range."
	}
	return result, nil
}

func decimalText(value string) string {
	if strings.Contains(value, ".") && !strings.ContainsAny(value, "eE") {
		value = strings.TrimRight(strings.TrimRight(value, "0"), ".")
	}
	return value
}
