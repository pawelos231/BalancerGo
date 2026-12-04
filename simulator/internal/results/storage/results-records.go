package storage

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
	"load-balancer/internal/results/metrics"
)

// Field order mirrors the fixed nullable columns in sampleInsert. Selection
// changes values to NULL; it never changes the database schema.
var sampleFields = []string{
	"txBytes", "rxBytes", "droppedPacketsCPU", "droppedPacketsNetwork",
	"offeredPacketsCPU", "offeredPacketsNetwork", "cpuUtilization", "queuePackets",
	"receivedDataPackets", "dataACKPacketsSent", "confirmedPayloadBytes", "cwndBytes",
	"cpuQueueWaitNanoseconds", "networkQueueWaitNanoseconds",
	"egressBandwidthBlockedNanoseconds", "cwndBlockedNanoseconds",
	"rwndBlockedNanoseconds", "workloadGapWaitNanoseconds", "dataACKPendingNanoseconds",
	"baseWeight", "proposedWeight", "appliedWeight", "activeClients",
}

const sampleInsert = `
	INSERT INTO metric_samples (
		run_db_id, sample_seq, endpoint_kind, endpoint_id, client_group_id,
		sample_kind, virtual_time_ns, record_payload_bytes,
		tx_bytes, rx_bytes, dropped_packets_cpu, dropped_packets_network,
		offered_packets_cpu, offered_packets_network, cpu_utilization, queue_packets,
		received_data_packets, data_ack_packets_sent, confirmed_payload_bytes, cwnd_bytes,
		cpu_queue_wait_ns, network_queue_wait_ns, egress_bandwidth_blocked_ns,
		cwnd_blocked_ns, rwnd_blocked_ns, workload_gap_wait_ns, data_ack_pending_ns,
		base_weight, proposed_weight, applied_weight, active_clients, endpoint_lifetime
	) VALUES (
		$1, $2::text::numeric, $3, $4, $5, $6, $7, $8,
		$9::text::numeric, $10::text::numeric, $11::text::numeric, $12::text::numeric,
		$13::text::numeric, $14::text::numeric, $15, $16::text::numeric,
		$17::text::numeric, $18::text::numeric, $19::text::numeric, $20::text::numeric,
		$21::text::numeric, $22::text::numeric, $23, $24, $25, $26, $27, $28, $29, $30,
		$31::text::numeric, $32::text::numeric
	)
	ON CONFLICT (run_db_id, sample_seq) DO NOTHING
	RETURNING record_payload_bytes::text`

const transferInsert = `
	INSERT INTO transfer_measurements (
		run_db_id, transfer_id, client_id, client_group_id, backend_id,
		outcome, failure_reason, observed_at_ns, client_created_at_ns,
		transfer_started_at_ns, handshake_completed_at_ns, final_data_ack_at_ns,
		client_ended_at_ns, handshake_duration_ns, payload_duration_ns,
		transfer_duration_ns, connection_lifetime_ns, record_payload_bytes
	) VALUES (
		$1, $2, $3, $4, $5, $6, $7, $8, $9,
		$10, $11, $12, $13, $14, $15, $16, $17, $18
	)
	ON CONFLICT (run_db_id, transfer_id) DO NOTHING
	RETURNING record_payload_bytes::text`

type preparedRecord struct {
	args     []any
	sql      string
	isSample bool
}

func prepareRecord(runID int64, record metrics.Record) (preparedRecord, error) {
	encoded, err := metrics.EncodeRecord(record)
	if err != nil {
		return preparedRecord{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	payloadBytes := int64(len(encoded))
	if record.Sample != nil {
		sample := record.Sample
		args := []any{
			runID, strconv.FormatUint(sample.Sequence, 10), sample.EndpointKind,
			sample.EndpointID, nullString(sample.ClientGroupID), sample.SampleKind,
			sample.VirtualTimeNanoseconds, payloadBytes,
		}
		for _, name := range sampleFields {
			text, present := sample.Values[name]
			if !present {
				args = append(args, nil)
				continue
			}
			field, _ := metrics.FieldInfo(name)
			var value any
			switch field.ValueType {
			case metrics.ValueUint64:
				value = text // NUMERIC receives exact decimal text, including MaxUint64.
			case metrics.ValueInt64:
				value, err = strconv.ParseInt(text, 10, 64)
			case metrics.ValuePercentage:
				var percentage int64
				percentage, err = strconv.ParseInt(text, 10, 16)
				value = int16(percentage)
			case metrics.ValueFloat64:
				value, err = strconv.ParseFloat(text, 64)
			default:
				return preparedRecord{}, ErrInvalid
			}
			if err != nil {
				return preparedRecord{}, ErrInvalid
			}
			args = append(args, value)
		}
		args = append(args, strconv.FormatUint(sample.EndpointLifetime, 10))
		return preparedRecord{sql: sampleInsert, args: args, isSample: true}, nil
	}
	transfer := record.Transfer
	return preparedRecord{sql: transferInsert, args: []any{
		runID, transfer.TransferID, transfer.ClientID, nullString(transfer.ClientGroupID),
		nullString(transfer.BackendID), transfer.Outcome, nullString(transfer.FailureReason),
		transfer.ObservedAtNanoseconds, transfer.ClientCreatedAtNanoseconds,
		transfer.TransferStartedAtNanoseconds, transfer.HandshakeCompletedAtNanoseconds,
		transfer.FinalDataACKAtNanoseconds, transfer.ClientEndedAtNanoseconds,
		transfer.HandshakeDurationNanoseconds, transfer.PayloadDurationNanoseconds,
		transfer.TransferDurationNanoseconds, transfer.ConnectionLifetimeNanoseconds,
		payloadBytes,
	}}, nil
}

// WriteRecords inserts a bounded worker batch and adjusts run totals in the
// same transaction. Stable primary keys make identical retries harmless. It
// returns inserted counts only after COMMIT has been confirmed.
func (s *Store) WriteRecords(ctx context.Context, runID int64, records []metrics.Record) (WriteResult, error) {
	if s.pool == nil {
		return WriteResult{}, ErrUnavailable
	}
	prepared := make([]preparedRecord, 0, len(records))
	for _, record := range records {
		item, err := prepareRecord(runID, record)
		if err != nil {
			return WriteResult{}, err
		}
		prepared = append(prepared, item)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return WriteResult{}, err
	}
	defer tx.Rollback(ctx)
	// Serialize writes and deletion on the parent. A delayed batch after deletion
	// finds no parent, rather than recreating it or leaving orphan history.
	var parentID int64
	err = tx.QueryRow(ctx, "SELECT id FROM runs WHERE id = $1 FOR UPDATE", runID).Scan(&parentID)
	if errors.Is(err, pgx.ErrNoRows) {
		return WriteResult{}, ErrNotFound
	}
	if err != nil {
		return WriteResult{}, err
	}
	var result WriteResult
	if len(prepared) != 0 {
		batch := &pgx.Batch{}
		for _, item := range prepared {
			batch.Queue(item.sql, item.args...)
		}
		results := tx.SendBatch(ctx, batch)
		for _, item := range prepared {
			var payload string
			err := results.QueryRow().Scan(&payload)
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			if err != nil {
				results.Close()
				return WriteResult{}, err
			}
			bytes, err := strconv.ParseUint(payload, 10, 64)
			if err != nil {
				results.Close()
				return WriteResult{}, err
			}
			if item.isSample {
				result.InsertedSamples++
			} else {
				result.InsertedTransfers++
			}
			result.InsertedPayloadBytes += bytes
		}
		if err := results.Close(); err != nil {
			return WriteResult{}, err
		}
	}
	var savedSamples, savedBytes string
	err = tx.QueryRow(ctx, `
		UPDATE runs SET
			saved_samples = saved_samples + $2::text::numeric,
			saved_payload_bytes = saved_payload_bytes + $3::text::numeric
		WHERE id = $1
		RETURNING saved_samples::text, saved_payload_bytes::text`,
		runID, strconv.FormatUint(result.InsertedSamples+result.InsertedTransfers, 10),
		strconv.FormatUint(result.InsertedPayloadBytes, 10),
	).Scan(&savedSamples, &savedBytes)
	if err != nil {
		return WriteResult{}, err
	}
	result.SavedSamples, err = strconv.ParseUint(savedSamples, 10, 64)
	if err != nil {
		return WriteResult{}, err
	}
	result.SavedPayloadBytes, err = strconv.ParseUint(savedBytes, 10, 64)
	if err != nil {
		return WriteResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return WriteResult{}, err
	}
	return result, nil
}
