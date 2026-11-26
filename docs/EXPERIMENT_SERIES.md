# Recorded experiment series

The regular CLI remains file-only. Opt in to PostgreSQL for a scenario or seed
series with `-record-results` and `LB_DATABASE_URL`:

```powershell
$env:LB_DATABASE_URL = 'postgres://loadbalancer:loadbalancer@localhost:5433/loadbalancer?sslmode=disable'
go run . -scenario ../examples/scenarios/timeline-static.json `
  -seeds 1,2,1 -output-dir ./series-output -record-results
```

Use a new output directory. Optionally add `-metrics-config ./metrics.json`;
without it the lightweight default sampler records LB/backend history and final
transfer measurements. Plain runs ignore database environment settings entirely.

Before the first simulation, the database receives a manifest containing **every
planned attempt**, including repetitions and exact decimal seeds. Each attempt
gets a unique public run ID. Its execution and persistence states are separate:
an event-limit failure can still have a successfully saved partial result.

The final run summary and that attempt's updated series manifest commit in the
same transaction. History writing runs on a worker; the model never waits for SQL.
The CLI waits for accepted writes after each run before moving to the next seed.
File reports and `index.json` remain available alongside the database archive.

Execution cancellation still allows a bounded, independent drain of accepted
writes and the partial result. A persistence timeout is reported as a storage
failure rather than model cancellation. If the 30-second drain deadline expires,
the CLI stops and joins its local writer before returning. The current attempt
has `persistenceStatus: "unknown"` in the local index and stdout; later attempts
stay unstarted. The database keeps its last durable checkpoint because a final
COMMIT may have succeeded without confirmation. The CLI does not overwrite that
checkpoint, resume automatically or promise recovery of the uncertain result.

Endpoint selections are validated before creating the output directory or
durable plan. If admission fails after a run ID is allocated, the unused recorder
is cleared before terminal series bookkeeping. File output failures do not skip
the separate database checkpoint or stdout attempt; all output errors are
returned together.

Deleting a result or cleaning up an incomplete write does not delete the series
manifest. It still shows which attempts were planned, completed, interrupted or
not started. Restart never resumes a series automatically.

## Comparing results

Compare the same phase, virtual window, backend/client scope and model version.
The Results page offers bounded histories and final handshake/payload/transfer/
lifetime percentiles. Missing history is shown explicitly; absence of a sample
does not mean zero traffic. Sample means are unweighted arithmetic means, while
drop percentages use matching sums of dropped and offered packet deltas.

Independent seeds measure variation. Repeated identical seeds are useful for
replay checks, but do not constitute independent trials.

## Experiment matrices

`-series-plan matrix.json -output-dir ./matrix-output` expands a versioned plan
through the same runner used by `-scenario ... -seeds ...`. Add `-record-results`
and optionally `-metrics-config` to archive the plan and results in PostgreSQL.
`-series-plan` cannot be combined with `-scenario`, `-seeds`, per-simulation CLI
overrides, `-output` or `-trace`.

For a matrix file beside a `scenarios` directory:

```json
{
  "seriesPlanVersion": 1,
  "scenarios": ["scenarios/healthy.json", "scenarios/degraded.json"],
  "algorithms": ["roundRobin", "leastConnections"],
  "weightPolicies": ["manual", "auto"],
  "payloadBytesPerClient": [1048576, 2097152],
  "seeds": ["1", "2", "9007199254740993"],
  "repetitions": 2
}
```

Scenario paths resolve relative to the matrix file. `scenarios` is required and
nonempty. Other dimensions are optional: omitted algorithm, base-weight policy,
payload and seed dimensions preserve their input values. Repetitions default to
one and must be from 1 through 100. Every explicitly supplied dimension must be
a nonempty array. Seeds are canonical signed int64 decimal **strings**; payload
byte counts are nonnegative JSON integers. Unknown fields, duplicate JSON keys,
malformed types and empty dimensions are rejected.

The Cartesian product is bounded to 256 attempts, including seeds and
repetitions. The same bound applies to legacy `-seeds` lists. Every referenced
scenario and every override combination is decoded, compiled and checked before
an output directory, durable series plan or simulation is created. A bad later
variant therefore cannot leave a partly executed matrix. Recorded manifests
must also fit the existing 1 MiB document limit.

Algorithm overrides apply to every timeline state. Weight-policy overrides set
the run-wide `fixed.baseWeights.policy` and pass the ordinary native capacity
validation for `auto`. A payload dimension sets bytes for every TCP group and
its individual overrides, preserving the remaining workload timing and network
configuration. SYN-only groups retain their existing settings. A scalar payload
dimension is rejected if any effective TCP group or client uses `bytesProfile`;
edit that input deliberately instead of silently replacing a random binding.

Each scenario/algorithm/weight/payload combination has one stable `variantId`,
shared by all its seeds and repetitions. Planned entries also carry scenario,
algorithm, weight policy and repetition metadata. The scenario label includes
the payload dimension so workloads with different byte counts remain distinct
in comparisons. Duplicate seed entries receive increasing repetition numbers
within that variant; they remain repeated trials of the same seed. Legacy
recorded seed series use the single `baseline` variant. Legacy file-only index
documents keep their existing optional-metadata shape.

Every attempt still owns a fresh world, independent report file and exact seed.
Cancellation, controlled model failures, asynchronous history writing, atomic
run/series finalization and uncertain-commit handling use the existing series
lifecycle. A matrix does not introduce a second execution runner or automatic
resume behavior.

An unconfirmed final COMMIT is distinct from an ordinary write failure. The worker
exposes `finalizationUncertain`; the CLI joins its local writer, stops further
attempts, and preserves the last durable series checkpoint. A later checkpoint
cannot label a potentially successful final transaction as a definite failure.
