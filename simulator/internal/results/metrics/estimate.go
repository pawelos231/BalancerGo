package metrics

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"
)

// KindEstimate distinguishes the size of one endpoint record from the size of
// a collection across all selected endpoints of that kind.
type KindEstimate struct {
	EndpointKind          string `json:"endpointKind"`
	SelectedEndpoints     uint64 `json:"selectedEndpoints,string"`
	BytesPerSample        uint64 `json:"bytesPerSample,string"`
	BytesPerCollection    uint64 `json:"bytesPerCollection,string"`
	PeriodicSamples       uint64 `json:"periodicSamples,string"`
	ClientBoundarySamples uint64 `json:"clientBoundarySamples,string"`
	TotalPayloadBytes     uint64 `json:"totalPayloadBytes,string"`
	SelectionUpperBound   bool   `json:"selectionUpperBound"`
}

// Estimation describes attempted history before gaps, adaptive intervals or
// shared budgets reduce it. It estimates compact JSON payload, not PostgreSQL
// disk use. Exact integer strings prevent precision loss in browser previews.
type Estimation struct {
	ByKind                      []KindEstimate `json:"byKind"`
	BytesPerCollection          uint64         `json:"bytesPerCollection,string"`
	PeriodicSamples             uint64         `json:"periodicSamples,string"`
	ClientBoundarySamples       uint64         `json:"clientBoundarySamples,string"`
	TransferMeasurements        uint64         `json:"transferMeasurements,string"`
	BytesPerTransferMeasurement uint64         `json:"bytesPerTransferMeasurement,string"`
	TotalRecords                uint64         `json:"totalRecords,string"`
	TotalPayloadBytes           uint64         `json:"totalPayloadBytes,string"`
	MaxHistorySamples           uint64         `json:"maxHistorySamples,string"`
	MaxHistoryPayloadBytes      uint64         `json:"maxHistoryPayloadBytes,string"`
	ExceedsSampleLimit          bool           `json:"exceedsSampleLimit"`
	ExceedsPayloadLimit         bool           `json:"exceedsPayloadLimit"`
	Assumptions                 []string       `json:"assumptions"`
}

// Estimate assumes selected endpoints remain alive for the entire duration.
// Periodic sampling includes virtual time zero. Selected clients additionally
// get two lifecycle observations; every client may produce a transfer record,
// even with history disabled. Group membership is unavailable to this API, so
// selecting groups uses clientCount as an explicitly marked upper bound.
func Estimate(config Config, clientCount, backendCount int, duration time.Duration) (Estimation, error) {
	if err := Validate(config); err != nil {
		return Estimation{}, err
	}
	if clientCount < 0 || backendCount < 0 || duration < 0 {
		return Estimation{}, fmt.Errorf("metrics estimate: endpoint counts and duration must be nonnegative")
	}

	estimate := Estimation{
		ByKind:                      make([]KindEstimate, 0, 3),
		TransferMeasurements:        uint64(clientCount),
		BytesPerTransferMeasurement: estimatedTransferBytes(),
		MaxHistorySamples:           config.Limits.MaxHistorySamples,
		MaxHistoryPayloadBytes:      config.Limits.MaxHistoryPayloadMiB * (1 << 20),
		Assumptions: []string{
			"Compact UTF-8 JSON Record payload; no compression, SQL row, index or transport overhead.",
			"Identifiers use 32 ASCII bytes; counters use their maximum decimal width and weights use 23 bytes.",
			"All selected endpoints are present for the full duration, including a periodic sample at virtual time zero.",
			"Selected clients add two lifecycle samples; each configured client may produce one transfer measurement.",
			"Counts precede adaptation, omitted samples and the shared run budgets; group selections use all clients as an upper bound.",
		},
	}

	for _, entry := range config.sections() {
		if entry.section == nil {
			continue
		}
		count := uint64(1)
		switch entry.kind {
		case KindBackend:
			count = selectedCount(entry.section.Select, backendCount)
		case KindClient:
			count = selectedCount(entry.section.Select, clientCount)
		}
		interval, _ := intervalDuration(entry.section.EveryVirtualSeconds)
		ticks := uint64(duration/interval) + 1
		kind := KindEstimate{
			EndpointKind:        entry.kind,
			SelectedEndpoints:   count,
			BytesPerSample:      estimatedSampleBytes(entry.kind, entry.section.Fields),
			SelectionUpperBound: entry.section.Select != nil && len(entry.section.Select.Groups) != 0,
		}
		var err error
		kind.PeriodicSamples, err = checkedMultiply(ticks, count)
		if err != nil {
			return Estimation{}, err
		}
		if entry.kind == KindClient {
			kind.ClientBoundarySamples, err = checkedMultiply(2, count)
			if err != nil {
				return Estimation{}, err
			}
		}
		kind.BytesPerCollection, err = checkedMultiply(kind.BytesPerSample, count)
		if err != nil {
			return Estimation{}, err
		}
		records, err := checkedAdd(kind.PeriodicSamples, kind.ClientBoundarySamples)
		if err != nil {
			return Estimation{}, err
		}
		kind.TotalPayloadBytes, err = checkedMultiply(kind.BytesPerSample, records)
		if err != nil {
			return Estimation{}, err
		}
		estimate.ByKind = append(estimate.ByKind, kind)
		for _, sum := range []struct {
			target *uint64
			value  uint64
		}{
			{&estimate.BytesPerCollection, kind.BytesPerCollection},
			{&estimate.PeriodicSamples, kind.PeriodicSamples},
			{&estimate.ClientBoundarySamples, kind.ClientBoundarySamples},
			{&estimate.TotalPayloadBytes, kind.TotalPayloadBytes},
		} {
			*sum.target, err = checkedAdd(*sum.target, sum.value)
			if err != nil {
				return Estimation{}, err
			}
		}
	}

	var err error
	estimate.TotalRecords, err = checkedAdd(estimate.PeriodicSamples, estimate.ClientBoundarySamples)
	if err != nil {
		return Estimation{}, err
	}
	estimate.TotalRecords, err = checkedAdd(estimate.TotalRecords, estimate.TransferMeasurements)
	if err != nil {
		return Estimation{}, err
	}
	transferBytes, err := checkedMultiply(estimate.TransferMeasurements, estimate.BytesPerTransferMeasurement)
	if err != nil {
		return Estimation{}, err
	}
	estimate.TotalPayloadBytes, err = checkedAdd(estimate.TotalPayloadBytes, transferBytes)
	if err != nil {
		return Estimation{}, err
	}
	estimate.ExceedsSampleLimit = estimate.TotalRecords > estimate.MaxHistorySamples
	estimate.ExceedsPayloadLimit = estimate.TotalPayloadBytes > estimate.MaxHistoryPayloadBytes
	return estimate, nil
}

func selectedCount(selection *Selection, total int) uint64 {
	if selection == nil || selection.All || len(selection.Groups) != 0 {
		return uint64(total)
	}
	if len(selection.IDs) < total {
		return uint64(len(selection.IDs))
	}
	return uint64(total)
}

func estimatedSampleBytes(kind string, fields []string) uint64 {
	sample := Sample{
		Sequence:               math.MaxUint64,
		EndpointKind:           kind,
		EndpointID:             strings.Repeat("x", 32),
		SampleKind:             SamplePeriodic,
		VirtualTimeNanoseconds: math.MaxInt64,
		Values:                 make(map[string]string, len(fields)),
	}
	if kind == KindClient {
		sample.ClientGroupID = strings.Repeat("x", 32)
		sample.SampleKind = SampleClientStart
	}
	if kind == KindBackend {
		sample.EndpointLifetime = math.MaxUint64
	}
	for _, name := range fields {
		field, _ := FieldInfo(name)
		switch field.ValueType {
		case ValueUint64:
			sample.Values[name] = "18446744073709551615"
		case ValueInt64:
			sample.Values[name] = "9223372036854775807"
		case ValuePercentage:
			sample.Values[name] = "100"
		case ValueFloat64:
			sample.Values[name] = "1.7976931348623157e+308"
		}
	}
	encoded, _ := json.Marshal(Record{Sample: &sample})
	return uint64(len(encoded))
}

func estimatedTransferBytes() uint64 {
	maximum := int64(math.MaxInt64)
	transfer := TransferMeasurement{
		TransferID:                      strings.Repeat("x", 32),
		ClientID:                        strings.Repeat("x", 32),
		ClientGroupID:                   strings.Repeat("x", 32),
		BackendID:                       strings.Repeat("x", 32),
		Outcome:                         "inProgress",
		FailureReason:                   strings.Repeat("x", 32),
		ObservedAtNanoseconds:           maximum,
		ClientCreatedAtNanoseconds:      maximum,
		TransferStartedAtNanoseconds:    &maximum,
		HandshakeCompletedAtNanoseconds: &maximum,
		FinalDataACKAtNanoseconds:       &maximum,
		ClientEndedAtNanoseconds:        &maximum,
		HandshakeDurationNanoseconds:    &maximum,
		PayloadDurationNanoseconds:      &maximum,
		TransferDurationNanoseconds:     &maximum,
		ConnectionLifetimeNanoseconds:   &maximum,
	}
	encoded, _ := json.Marshal(Record{Transfer: &transfer})
	return uint64(len(encoded))
}

func checkedAdd(a, b uint64) (uint64, error) {
	if math.MaxUint64-a < b {
		return 0, fmt.Errorf("metrics estimate: record count or payload bytes exceed the uint64 range")
	}
	return a + b, nil
}

func checkedMultiply(a, b uint64) (uint64, error) {
	if a != 0 && b > math.MaxUint64/a {
		return 0, fmt.Errorf("metrics estimate: record count or payload bytes exceed the uint64 range")
	}
	return a * b, nil
}
