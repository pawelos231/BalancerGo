CREATE TABLE runs (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    run_id TEXT NOT NULL UNIQUE,
    seed BIGINT NOT NULL,
    model_version TEXT NOT NULL,
    result_contract_version INTEGER NOT NULL,
    metrics_catalogue_version INTEGER NOT NULL,
    scenario_name TEXT,
    scenario_config JSONB NOT NULL,
    metrics_config JSONB NOT NULL,
    execution_context JSONB NOT NULL,
    execution_status TEXT NOT NULL DEFAULT 'running',
    persistence_status TEXT DEFAULT 'writing',
    started_at TIMESTAMPTZ NOT NULL,
    finished_at TIMESTAMPTZ,
    saved_at TIMESTAMPTZ,
    observed_until_ns BIGINT NOT NULL DEFAULT 0,
    max_history_samples NUMERIC(20,0) NOT NULL
        CHECK (max_history_samples BETWEEN 0 AND 18446744073709551615),
    max_history_payload_bytes NUMERIC(20,0) NOT NULL
        CHECK (max_history_payload_bytes BETWEEN 0 AND 18446744073709551615),
    saved_samples NUMERIC(20,0) NOT NULL DEFAULT 0
        CHECK (saved_samples BETWEEN 0 AND 18446744073709551615),
    saved_payload_bytes NUMERIC(20,0) NOT NULL DEFAULT 0
        CHECK (saved_payload_bytes BETWEEN 0 AND 18446744073709551615),
    summary JSONB,
    history_manifest JSONB,
    series_id TEXT,
    variant_id TEXT,
    repetition INTEGER
);

CREATE TABLE metric_samples (
    run_db_id BIGINT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    sample_seq NUMERIC(20,0) NOT NULL
        CHECK (sample_seq BETWEEN 0 AND 18446744073709551615),
    endpoint_kind TEXT NOT NULL,
    endpoint_id TEXT NOT NULL,
    client_group_id TEXT,
    sample_kind TEXT NOT NULL,
    virtual_time_ns BIGINT NOT NULL,
    record_payload_bytes NUMERIC(20,0) NOT NULL
        CHECK (record_payload_bytes BETWEEN 0 AND 18446744073709551615),
    tx_bytes NUMERIC(20,0)
        CHECK (tx_bytes BETWEEN 0 AND 18446744073709551615),
    rx_bytes NUMERIC(20,0)
        CHECK (rx_bytes BETWEEN 0 AND 18446744073709551615),
    dropped_packets_cpu NUMERIC(20,0)
        CHECK (dropped_packets_cpu BETWEEN 0 AND 18446744073709551615),
    dropped_packets_network NUMERIC(20,0)
        CHECK (dropped_packets_network BETWEEN 0 AND 18446744073709551615),
    offered_packets_cpu NUMERIC(20,0)
        CHECK (offered_packets_cpu BETWEEN 0 AND 18446744073709551615),
    offered_packets_network NUMERIC(20,0)
        CHECK (offered_packets_network BETWEEN 0 AND 18446744073709551615),
    cpu_utilization SMALLINT CHECK (cpu_utilization BETWEEN 0 AND 100),
    queue_packets NUMERIC(20,0)
        CHECK (queue_packets BETWEEN 0 AND 18446744073709551615),
    received_data_packets NUMERIC(20,0)
        CHECK (received_data_packets BETWEEN 0 AND 18446744073709551615),
    data_ack_packets_sent NUMERIC(20,0)
        CHECK (data_ack_packets_sent BETWEEN 0 AND 18446744073709551615),
    confirmed_payload_bytes NUMERIC(20,0)
        CHECK (confirmed_payload_bytes BETWEEN 0 AND 18446744073709551615),
    cwnd_bytes NUMERIC(20,0)
        CHECK (cwnd_bytes BETWEEN 0 AND 18446744073709551615),
    cpu_queue_wait_ns NUMERIC(20,0)
        CHECK (cpu_queue_wait_ns BETWEEN 0 AND 18446744073709551615),
    network_queue_wait_ns NUMERIC(20,0)
        CHECK (network_queue_wait_ns BETWEEN 0 AND 18446744073709551615),
    egress_bandwidth_blocked_ns BIGINT,
    cwnd_blocked_ns BIGINT,
    rwnd_blocked_ns BIGINT,
    workload_gap_wait_ns BIGINT,
    data_ack_pending_ns BIGINT,
    base_weight DOUBLE PRECISION,
    proposed_weight DOUBLE PRECISION,
    applied_weight DOUBLE PRECISION,
    active_clients NUMERIC(20,0)
        CHECK (active_clients BETWEEN 0 AND 18446744073709551615),
    PRIMARY KEY (run_db_id, sample_seq)
);

CREATE TABLE transfer_measurements (
    run_db_id BIGINT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    transfer_id TEXT NOT NULL,
    client_id TEXT NOT NULL,
    client_group_id TEXT,
    backend_id TEXT,
    outcome TEXT NOT NULL,
    failure_reason TEXT,
    observed_at_ns BIGINT NOT NULL,
    client_created_at_ns BIGINT NOT NULL,
    transfer_started_at_ns BIGINT,
    handshake_completed_at_ns BIGINT,
    final_data_ack_at_ns BIGINT,
    client_ended_at_ns BIGINT,
    handshake_duration_ns BIGINT,
    payload_duration_ns BIGINT,
    transfer_duration_ns BIGINT,
    connection_lifetime_ns BIGINT,
    record_payload_bytes NUMERIC(20,0) NOT NULL
        CHECK (record_payload_bytes BETWEEN 0 AND 18446744073709551615),
    PRIMARY KEY (run_db_id, transfer_id)
);

-- The series plan survives deletion or startup cleanup of any individual run.
CREATE TABLE experiment_series (
    series_id TEXT PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    revision BIGINT NOT NULL DEFAULT 1,
    manifest JSONB NOT NULL
);

CREATE INDEX runs_results_saved_at_idx
    ON runs (saved_at DESC, id DESC)
    WHERE persistence_status = 'success';

CREATE INDEX metric_samples_endpoint_time_idx
    ON metric_samples (run_db_id, endpoint_kind, endpoint_id, virtual_time_ns, sample_seq);

CREATE INDEX metric_samples_group_time_idx
    ON metric_samples (run_db_id, client_group_id, virtual_time_ns, sample_seq)
    WHERE client_group_id IS NOT NULL;
