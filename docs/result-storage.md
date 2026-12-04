# PostgreSQL result storage

Migration `0002_results.sql` adds four application tables after the E8.1 migration
ledger. The schema is fixed: selecting different metrics changes which nullable
columns receive values. It does not create tables or columns. The versioned
application catalogue in `simulator/internal/results/metrics` defines the fields, units,
endpoint availability and cumulative-counter semantics.

`runs` stores the public run ID, exact signed 64-bit seed, model and contract
versions, scenario and sampler configuration, execution context, history limits,
durable counters and final documents. Its internal BIGINT ID is the history
foreign key. Execution and persistence status are independent: a controlled
simulation failure can be saved with `execution_status = 'failed'` and
`persistence_status = 'success'`.

`metric_samples` stores one endpoint observation per `(run_db_id, sample_seq)`.
Its 23 nullable metric columns cover the complete initial catalogue, including
the offered-packet denominators, diagnostic waits and backend routing weights.
`transfer_measurements` stores one final transfer record per
`(run_db_id, transfer_id)`, including the timestamps and nullable durations of
completed phases. A missing phase or unselected metric stays NULL; a measured
zero stays zero. Both tables cascade when their parent run is deleted.

`experiment_series` stores a bounded JSONB plan document, its creation/update
times and an increasing revision. The application supplies the complete
versioned manifest with all planned variants, exact seeds as decimal strings,
repetition numbers, optional run IDs and separate execution/persistence states.
The document is limited to 1 MiB before encoding into JSONB. It has no cascading
foreign key to a run: cleanup and manual deletion preserve the planned attempts.
Saving a series does not start or resume an experiment.

Counters and packet-queue wait sums use `NUMERIC(20,0)` with the complete uint64
range, including `18446744073709551615`. Virtual timestamps, phase durations and
resource/sender wait times use BIGINT nanoseconds. CPU utilization is a whole
percentage in SMALLINT, constrained to 0–100. Routing weights use DOUBLE
PRECISION, matching the model. Repository row DTOs encode large counts, seeds,
IDs and virtual nanoseconds as decimal JSON strings so JavaScript consumers do
not lose precision. Configuration and final documents remain JSON objects.

The initial indexes are the primary/unique keys, the finalized Results ordering
on `runs(saved_at DESC, id DESC) WHERE persistence_status = 'success'`, endpoint
history by run/kind/ID/time/sequence, and client-group history by run/group/time/
sequence. There are no per-metric indexes, batch ledger or automatic CLUSTER.

## Repository lifecycle

`storage.Store` exposes detached operations for a persistence worker:

1. `CreateRun` inserts the minimal parent with execution `running` and persistence
   `writing` before accepting history. Retrying the same public run ID returns
   its existing database ID without replacing configuration or resetting
   counters, including after an uncertain initial commit.
2. `WriteRecords` validates and encodes each `metrics.Record`, writes one bounded
   batch transaction and increments `saved_samples` and `saved_payload_bytes`
   only for inserted primary keys. `saved_samples` counts both endpoint samples
   and transfer records. The result reports inserted counts and durable totals
   only after a confirmed commit. Repeating a batch inserts no duplicates and
   adds no bytes or records to the totals; a mixed retry adds only new records.
3. `FinalizeRun` commits execution/persistence status, observation extent,
   summary and history manifest together. Persistence defaults to `success`.
   For a series run, the caller must supply the updated complete series manifest
   in `Finalization.Series`; that manifest and the final run documents commit
   in the same transaction.
4. `ListRuns` lists only persistence successes, ordered by save time and ID.
   Lists omit scenario, metrics and execution configuration blobs; detail reads
   fetch those documents when requested.
   `GetRun` and `FindRun` also serve worker/admin operations on unfinished rows.
   Lists default to 100 entries and never exceed 100. Finalized-result HTTP
   handlers must check persistence status when resolving a public run ID.
5. `DeleteRun` removes the parent and cascades to all history. Deleting a missing
   run is harmless. Delayed `WriteRecords` and `FinalizeRun` calls return
   `ErrNotFound`; they never recreate a deleted parent.
6. After migrations, backend startup calls `CleanupIncomplete` before exposing
   storage readiness. It removes every run whose persistence status is distinct
   from `success`, including NULL. The operation is idempotent and preserves
   the series manifest. It does not resume interrupted writes.

`record_payload_bytes` is the length of `metrics.EncodeRecord(record)`: compact,
uncompressed JSON containing the record envelope. It is the shared history
budget measurement, not transferred client bytes, PostgreSQL row size or SQL
protocol overhead. Serialization occurs before opening the write transaction.
The transaction locks the existing parent while writing so concurrent deletion
cannot leave orphan records. SQL constraints provide the final uint64 range
check before counters commit.

The worker owns buffer admission, history limits, retry policy and finalization
ordering. No repository operation reads live simulation objects.

## Recorded metric and percentile queries

`QueryMetric(ctx, runDatabaseID, MetricQuery)` selects a catalogue field by
endpoint kind, with optional endpoint ID or client group. Windows are half-open
`[fromNanoseconds,toNanoseconds)`; an omitted/zero upper bound covers the remaining
recorded history. `maxPoints` defaults to 500 and is capped at 2000. The database
performs aggregation and returns bounded points; the application does not fetch
the complete history and then downsample it. SQL identifiers come from a fixed
catalogue-to-column map, while scope, times and limits are query parameters.

Mode `value` reports the **mean recorded value**, including for cumulative
counters. It is an arithmetic sample mean with equal weight per stored sample,
not an endpoint total or a time-weighted mean. When necessary, SQL combines
timestamps into buckets and retains the last actual timestamp for each bucket.
When the number of distinct timestamps fits the point limit, each timestamp
gets its own point. Decimal strings preserve exact integer source values and
SQL NUMERIC results.

Mode `rate` applies to cumulative fields. SQL first differences each endpoint
separately, divides by its actual available observation gap and scales to a
per-second rate. At a shared endpoint timestamp, the greatest sample sequence
is the canonical observation for differencing; every original sample remains
stored. An observation before the requested lower bound can provide the first
baseline. Missing observations therefore enlarge the measured interval rather
than discard counter increments. Negative counter deltas are excluded. SQL
sums endpoint rates at each timestamp, then takes a sample mean of these sums
when reducing points into buckets. It does not interpolate missing endpoints
onto a fixed time grid.

Derived fields `cpuDropPercent` and `networkDropPercent` require both matching
dropped/offered counters to have been selected. They use
`100 * SUM(endpoint dropped delta) / SUM(endpoint offered delta)` per bucket,
including zero-drop intervals with positive offered counts. A zero offered
denominator produces `noOfferedPackets`, rather than a fabricated 0%. Endpoint
selection, unselected fields, missing dependencies, empty ranges and too few
observations use the stable `NO DATA` codes documented in [METRICS.md](METRICS.md).
Responses include the contributing sample count, unit, aggregation basis and
saved history manifest for coverage information.

`QueryPercentiles(ctx, runDatabaseID, PercentileQuery)` is available only after
the run's persistence status is `success`; earlier calls return
`ErrNotFinalized`. Its phases are `handshake`, `payload`, `transfer` and
`lifetime`, with optional backend, client-group and client filters. The same
half-open window applies to each phase's completion timestamp: handshake end,
final DATA ACK or client end. A completed handshake remains in its cohort when
payload later fails. Missing phases are excluded from their own cohort.

SQL returns count, sample mean, minimum, maximum and discrete p95/p99 using
`percentile_disc`, with nanosecond units and the saved coverage manifest. Counts
and statistics are decimal strings; an empty cohort has a zero count, nullable
statistics and `noSamplesInRange`. These queries add no live percentile behavior
or packet trace.

## Interactive recording and HTTP Results

Interactive Start accepts either the existing native scenario document or
`{"scenario": <native document>, "metricsConfig": <recording configuration>}`.
Native requests use the default recording configuration. The browser sends its
applied Metrics configuration in this envelope. The native scenario codec still
checks exact integers, unknown keys and duplicate fields. The envelope also
rejects unknown and duplicate keys. Before admission, recording ID/group
selections are checked against compact declarations across every timeline state;
client groups are not expanded into objects for this validation.

The interactive owner calls `Manager.Begin`, observes through the sampler and
hands detached records to the background worker. It completes and finalizes
recording after natural completion, Stop and save, or a controlled engine error.
The final summary contains simulation/performance/transfer aggregates, source
counts and physical network/CPU totals; it does not expand client arrays.
`recording.FinalDocuments` is shared with other application entry points.

WebSocket Stop accepts `saveResults: true` for Stop and save. The default is
false, retaining Stop and clear behavior. Stop and clear detaches observation
and records a reliable discard intent; SQL deletion and cascading cleanup happen
asynchronously. A retained finished run can still be cleared after its recording
has succeeded. Browser connectivity and receipt of final WebSocket frames do
not control whether backend recording occurs.

The Results HTTP API uses public run IDs:

| Method and path | Response |
| --- | --- |
| `GET /api/results?limit=100` | `{ "runs": [...] }`, at most 100 finalized summaries. |
| `GET /api/results/{runId}` | One finalized result, including configuration documents. |
| `DELETE /api/results/{runId}` | 204 after the run and history have been deleted. |
| `GET /api/results/{runId}/progress` | Cached worker progress, with a saved-row fallback after restart. |
| `GET /api/results/{runId}/metrics` | Bounded SQL metric query. |
| `GET /api/results/{runId}/percentiles` | Finalized phase percentile query. |

Metric query parameters are `endpointKind`, optional `endpointId` and
`clientGroupId`, `field`, optional `mode`, `fromNanoseconds`, `toNanoseconds` and
`maxPoints`. Percentile parameters are `phase`, optional `backendId`,
`clientGroupId`, `clientId`, `fromNanoseconds` and `toNanoseconds`. Times use exact
decimal integer text. Unknown and repeated query parameters are rejected.

Progress remains available from the manager during a database outage. Result
reads return 503 while storage is unavailable, 404 for a missing result and 409
while its persistence is unfinished. Database diagnostics are not exposed in
HTTP error messages. Detail reads never include raw history by default.

## Integration verification

The storage integration tests use `LB_TEST_DATABASE_URL`, which must point to a
PostgreSQL server where the test user can create databases. Each test creates
and later drops a unique `lb_storage_test_*` database. URL query aliases
`database` and `dbname` are removed from the generated test URL so they cannot
redirect writes into the administrator database.

Run from `simulator`:

```powershell
go test ./internal/results/storage/tests/behavior/integration
```

The result tests cover exact numeric boundaries, nullable phases, retries and
mixed batches, successful persistence of failed execution, cascading deletion,
startup cleanup including NULL status, preserved planned variants, and rollback
when updating a series manifest fails during finalization. Query tests cover
per-endpoint differencing, same-time canonical samples, actual observation gaps,
weighted packet ratios, bounded SQL points, explicit missing-data reasons,
phase completion windows, failed transfers with completed phases, finalization
gating and exact discrete percentile values.
