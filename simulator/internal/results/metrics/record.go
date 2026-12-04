package metrics

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
)

// EncodeRecord is the compact, uncompressed JSON representation used to account
// record_payload_bytes. The envelope is included; batching and SQL overhead are
// not. Validation prevents unavailable fields and invalid numeric strings from
// reaching storage.
func EncodeRecord(record Record) ([]byte, error) {
	if err := ValidateRecord(record); err != nil {
		return nil, err
	}
	return json.Marshal(record)
}

func ValidateRecord(record Record) error {
	if (record.Sample == nil) == (record.Transfer == nil) {
		return fmt.Errorf("metrics record: expected exactly one sample or transfer")
	}
	if record.Sample != nil {
		return validateSample(*record.Sample)
	}
	return validateTransfer(*record.Transfer)
}

func validateSample(sample Sample) error {
	switch sample.EndpointKind {
	case KindLoadBalancer, KindBackend, KindClient:
	default:
		return fmt.Errorf("metrics sample.endpointKind: unknown endpoint kind %q", sample.EndpointKind)
	}

	if err := validateIdentifiers("metrics sample.endpointId", []string{sample.EndpointID}); err != nil {
		return err
	}
	if sample.ClientGroupID != "" {
		if sample.EndpointKind != KindClient {
			return fmt.Errorf("metrics sample.clientGroupId: available only for clients")
		}
		if err := validateIdentifiers("metrics sample.clientGroupId", []string{sample.ClientGroupID}); err != nil {
			return err
		}
	}
	if sample.VirtualTimeNanoseconds < 0 {
		return fmt.Errorf("metrics sample.virtualTimeNanoseconds: must be nonnegative")
	}
	switch sample.SampleKind {
	case SamplePeriodic:
	case SampleClientStart, SampleClientEnd:
		if sample.EndpointKind != KindClient {
			return fmt.Errorf("metrics sample.sampleKind: lifecycle samples are available only for clients")
		}
	default:
		return fmt.Errorf("metrics sample.sampleKind: unknown sample kind %q", sample.SampleKind)
	}
	if len(sample.Values) == 0 {
		return fmt.Errorf("metrics sample.values: expected at least one field")
	}
	for name, value := range sample.Values {
		field, exists := FieldInfo(name)
		if !exists || !supportsKind(field, sample.EndpointKind) {
			return fmt.Errorf("metrics sample.values.%s: unavailable for %s", name, sample.EndpointKind)
		}
		if err := validateValue(field, value); err != nil {
			return fmt.Errorf("metrics sample.values.%s: %w", name, err)
		}
	}
	return nil
}

func validateValue(field Field, value string) error {
	switch field.ValueType {
	case ValueUint64:
		parsed, err := strconv.ParseUint(value, 10, 64)
		if err != nil || strconv.FormatUint(parsed, 10) != value {
			return fmt.Errorf("expected a canonical uint64 decimal string")
		}
	case ValueInt64:
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil || parsed < 0 || strconv.FormatInt(parsed, 10) != value {
			return fmt.Errorf("expected a nonnegative canonical int64 decimal string")
		}
	case ValuePercentage:
		parsed, err := strconv.ParseUint(value, 10, 8)
		if err != nil || parsed > 100 || strconv.FormatUint(parsed, 10) != value {
			return fmt.Errorf("expected a whole percentage from 0 through 100")
		}
	case ValueFloat64:
		parsed, err := strconv.ParseFloat(value, 64)
		if err != nil || !json.Valid([]byte(value)) || math.IsNaN(parsed) || math.IsInf(parsed, 0) || parsed < 0 {
			return fmt.Errorf("expected a finite nonnegative decimal weight")
		}
	}
	return nil
}

func validateTransfer(transfer TransferMeasurement) error {
	if err := validateIdentifiers("metrics transfer.transferId", []string{transfer.TransferID}); err != nil {
		return err
	}
	if err := validateIdentifiers("metrics transfer.clientId", []string{transfer.ClientID}); err != nil {
		return err
	}
	for _, identity := range []struct{ name, value string }{
		{"clientGroupId", transfer.ClientGroupID},
		{"backendId", transfer.BackendID},
	} {
		if identity.value != "" {
			if err := validateIdentifiers("metrics transfer."+identity.name, []string{identity.value}); err != nil {
				return err
			}
		}
	}
	switch transfer.Outcome {
	case "succeeded", "inProgress":
		if transfer.FailureReason != "" {
			return fmt.Errorf("metrics transfer.failureReason: only failed transfers have a failure reason")
		}
	case "failed":
		if transfer.FailureReason == "" {
			return fmt.Errorf("metrics transfer.failureReason: required for a failed transfer")
		}
	default:
		return fmt.Errorf("metrics transfer.outcome: expected succeeded, failed or inProgress")
	}
	if transfer.ClientCreatedAtNanoseconds < 0 || transfer.ObservedAtNanoseconds < transfer.ClientCreatedAtNanoseconds {
		return fmt.Errorf("metrics transfer: observation must be at or after the nonnegative client creation time")
	}
	previous := transfer.ClientCreatedAtNanoseconds
	for _, point := range []struct {
		name  string
		value *int64
	}{
		{"transferStartedAtNanoseconds", transfer.TransferStartedAtNanoseconds},
		{"handshakeCompletedAtNanoseconds", transfer.HandshakeCompletedAtNanoseconds},
		{"finalDataACKAtNanoseconds", transfer.FinalDataACKAtNanoseconds},
		{"clientEndedAtNanoseconds", transfer.ClientEndedAtNanoseconds},
	} {
		if point.value == nil {
			continue
		}
		if *point.value < previous || *point.value > transfer.ObservedAtNanoseconds {
			return fmt.Errorf("metrics transfer.%s: timestamps must be ordered and no later than observation", point.name)
		}
		previous = *point.value
	}
	for _, phase := range []struct {
		name     string
		start    *int64
		end      *int64
		duration *int64
	}{
		{
			name:     "handshakeDurationNanoseconds",
			start:    transfer.TransferStartedAtNanoseconds,
			end:      transfer.HandshakeCompletedAtNanoseconds,
			duration: transfer.HandshakeDurationNanoseconds,
		},
		{
			name:     "transferDurationNanoseconds",
			start:    transfer.TransferStartedAtNanoseconds,
			end:      transfer.FinalDataACKAtNanoseconds,
			duration: transfer.TransferDurationNanoseconds,
		},
		{
			name:     "connectionLifetimeNanoseconds",
			start:    &transfer.ClientCreatedAtNanoseconds,
			end:      transfer.ClientEndedAtNanoseconds,
			duration: transfer.ConnectionLifetimeNanoseconds,
		},
	} {
		if phase.duration == nil {
			continue
		}
		if phase.start == nil || phase.end == nil || *phase.duration < 0 || *phase.duration != *phase.end-*phase.start {
			return fmt.Errorf("metrics transfer.%s: must equal the difference of its available phase timestamps", phase.name)
		}
	}
	// Payload timing starts at the first actual DATA send. A workload release gap
	// after handshake belongs to the overall transfer, not the payload phase.
	if duration := transfer.PayloadDurationNanoseconds; duration != nil {
		if transfer.HandshakeCompletedAtNanoseconds == nil || transfer.FinalDataACKAtNanoseconds == nil ||
			*duration < 0 || *duration > *transfer.FinalDataACKAtNanoseconds-*transfer.HandshakeCompletedAtNanoseconds {
			return fmt.Errorf("metrics transfer.payloadDurationNanoseconds: must fit between handshake completion and final DATA ACK")
		}
	}
	if transfer.Outcome == "succeeded" && transfer.FinalDataACKAtNanoseconds == nil {
		return fmt.Errorf("metrics transfer.finalDataACKAtNanoseconds: required for a successful transfer")
	}
	if transfer.Outcome != "succeeded" && transfer.FinalDataACKAtNanoseconds != nil {
		return fmt.Errorf("metrics transfer.finalDataACKAtNanoseconds: unavailable before successful payload completion")
	}
	return nil
}
