# Metrics and results recording contract

Metrics configuration is separate from the scenario and the live WebSocket
snapshot. It selects endpoint history before data is copied or queued. The
configuration is versioned and retained with the run. The contract is defined in
`simulator/internal/results/metrics`; PostgreSQL setup is described in
[POSTGRESQL.md](POSTGRESQL.md).

The backend samples selected history and writes detached records asynchronously
to PostgreSQL. The Results page reads saved runs from that database. Recording
continues independently of browser tabs and WebSocket delivery. New phase
percentiles are final results and are not computed in the live interface.

## Configuration

This complete example selects LB and backend history plus two client groups:

```json
{
  "limits": {
    "maxHistorySamples": 100000,
    "maxHistoryPayloadMiB": 64
  },
  "metricsConfigVersion": 1,
  "history": {
    "loadBalancer": {
      "everyVirtualSeconds": 1,
      "fields": [
        "txBytes", "rxBytes", "droppedPacketsCPU", "offeredPacketsCPU",
        "droppedPacketsNetwork", "offeredPacketsNetwork", "cpuUtilization",
        "queuePackets", "activeClients", "cpuQueueWaitNanoseconds", "networkQueueWaitNanoseconds",
        "egressBandwidthBlockedNanoseconds"
      ]
    },
    "backends": {
      "select": { "all": true },
      "everyVirtualSeconds": 5,
      "fields": [
        "txBytes", "rxBytes", "droppedPacketsCPU", "offeredPacketsCPU",
        "droppedPacketsNetwork", "offeredPacketsNetwork", "cpuUtilization",
        "queuePackets", "receivedDataPackets", "dataACKPacketsSent",
        "cpuQueueWaitNanoseconds", "networkQueueWaitNanoseconds",
        "baseWeight", "proposedWeight", "appliedWeight"
      ]
    },
    "clients": {
      "select": { "groups": ["regular", "burst"] },
      "everyVirtualSeconds": 0.1,
      "fields": [
        "confirmedPayloadBytes", "cwndBytes", "networkQueueWaitNanoseconds",
        "cwndBlockedNanoseconds", "rwndBlockedNanoseconds",
        "workloadGapWaitNanoseconds", "dataACKPendingNanoseconds"
      ]
    }
  }
}
```

The default uses 100,000 records and 64 MiB. It records the singleton LB every
one virtual second and every backend every five virtual seconds, with the
packet/byte counters, CPU percentage and queue size shown above. LB defaults
also include `activeClients`, the current number of active clients. Backend
defaults also include `receivedDataPackets` and `dataACKPacketsSent`. Per-client history,
wait diagnostics and routing weights are opt-in. This avoids enabling periodic
history for tens of thousands of clients by default.

An omitted `history.loadBalancer`, `history.backends` or `history.clients`
disables that kind of endpoint history. An enabled section must have an explicit
interval and a nonempty, duplicate-free `fields` array. Unselected fields are
absent; absence never means zero. `"history": {}` disables all endpoint history
while final transfer measurements still share the recording budgets.

An omitted `select` means all endpoints of an enabled kind. An explicit
selection chooses exactly one mode: `{"all":true}`, nonempty `ids`, or nonempty
client `groups`. Groups are available only for clients. The singleton LB has no
`select` property. IDs and group IDs are case-sensitive, nonempty and unique,
without surrounding whitespace. They identify stable scenario endpoints or
groups; matching against a particular scenario belongs to admission/sampling.

Minimal LB-only recording:

```json
{
  "limits": { "maxHistorySamples": 1000, "maxHistoryPayloadMiB": 4 },
  "metricsConfigVersion": 1,
  "history": {
    "loadBalancer": {
      "everyVirtualSeconds": 1,
      "fields": ["txBytes", "rxBytes"]
    }
  }
}
```

For a weight-stability experiment, replace `history` with:

```json
{
  "backends": {
    "select": { "ids": ["backend-1", "backend-2"] },
    "everyVirtualSeconds": 0.5,
    "fields": ["baseWeight", "proposedWeight", "appliedWeight"]
  }
}
```

For a small client investigation, replace `history` with:

```json
{
  "clients": {
    "select": { "ids": ["client/regular/0", "client/regular/1"] },
    "everyVirtualSeconds": 0.05,
    "fields": ["confirmedPayloadBytes", "cwndBytes", "dataACKPendingNanoseconds"]
  }
}
```

The backend rejects unknown properties, unknown versions, malformed types,
unknown or unavailable field names, duplicates and invalid selections.
Intervals must be finite and at least 1 ns; seconds are rounded to the nearest
nanosecond, and values exceeding signed 64-bit nanoseconds are rejected. An
interval is virtual time, independently of the live UI's real-time refresh.

Both limits are positive integers. `maxHistorySamples` is at most
9,007,199,254,740,991 so configuration numbers remain exact in JavaScript.
`maxHistoryPayloadMiB` is at most 8,796,093,022,207 so its integer-byte conversion
fits signed 64-bit storage. These are representation limits. Large valid
configurations still need the estimated cost and shared recording budgets.
One MiB is 1,048,576 bytes. Omitted limits are invalid; `DefaultConfig()` supplies
defaults explicitly. `bufferMiB` is not a configuration property.

## Field catalogue

`LB`, `B` and `C` mean load balancer, backend and client. Counters are cumulative
from the relevant endpoint/resource lifetime. Gauges are values at the sample
timestamp. All `values` entries use decimal strings, including gauges and
floating-point weights. A real measured zero is the string `"0"`.

| Field | Unit | Kinds | Form and meaning |
| --- | --- | --- | --- |
| `txBytes` | bytes | LB, B, C | uint64 counter; bytes transmitted by assigned network resources, including packet overhead and retransmissions. |
| `rxBytes` | bytes | LB, B, C | uint64 counter; bytes received by assigned network resources, including packet overhead and retransmissions. |
| `droppedPacketsCPU` | packets | LB, B | uint64 counter; rejected packet-processing CPU jobs. |
| `offeredPacketsCPU` | packets | LB, B | uint64 counter; all packet-processing admission attempts to the same CPU, including rejected attempts. |
| `droppedPacketsNetwork` | packets | LB, B, C | uint64 counter; rejected admission attempts at assigned network resources. |
| `offeredPacketsNetwork` | packets | LB, B, C | uint64 counter; all admission attempts at the same network resources, including rejected attempts. |
| `cpuUtilization` | percent | LB, B | Integer gauge, rounded to 0–100 for the archive. Model/control-plane precision is unchanged. |
| `queuePackets` | packets | LB, B, C | uint64 gauge; packets waiting in assigned network queues, excluding CPU jobs and packets transmitting. |
| `activeClients` | clients | LB | uint64 gauge; current active clients in the simulation, including clients still completing teardown. |
| `receivedDataPackets` | packets | B | uint64 counter; received DATA packets, including retransmissions. |
| `dataACKPacketsSent` | packets | B | uint64 counter; sent data ACK packets. |
| `confirmedPayloadBytes` | bytes | C | uint64 counter; unique payload bytes cumulatively acknowledged to the client. |
| `cwndBytes` | bytes | C | uint64 gauge; current congestion-control window. |
| `cpuQueueWaitNanoseconds` | virtual ns | LB, B | uint64 counter; sum of FIFO waits across packet-processing jobs, excluding processing. |
| `networkQueueWaitNanoseconds` | virtual ns | LB, B, C | uint64 counter; sum of waits across packets in assigned network queues, excluding transmission/travel. |
| `egressBandwidthBlockedNanoseconds` | virtual ns | LB | Nonnegative int64 counter; ready egress waiting for the shared LB bandwidth budget. |
| `cwndBlockedNanoseconds` | virtual ns | C | Nonnegative int64 counter; ready new payload blocked by actual congestion-control sending rules. |
| `rwndBlockedNanoseconds` | virtual ns | C | Nonnegative int64 counter; ready new payload blocked by the peer receive-window boundary. |
| `workloadGapWaitNanoseconds` | virtual ns | C | Nonnegative int64 counter; remaining new payload waiting for the scenario's release time. |
| `dataACKPendingNanoseconds` | virtual ns | C | Nonnegative int64 counter; any sent payload awaiting cumulative ACK. |
| `baseWeight` | weight | B | Finite nonnegative floating-point gauge; base routing weight. |
| `proposedWeight` | weight | B | Finite nonnegative floating-point gauge; controller proposal. |
| `appliedWeight` | weight | B | Finite nonnegative floating-point gauge; weight used for new connections. |

The catalogue contains no `uniquePayloadBytesReceived` field. Reporting and
controller CPU jobs are excluded from both packet CPU counters. Network attempts
include SYN, FIN, RST, ACK, probes, telemetry and retransmissions. Count each
attempt once per resource; a dispatcher and its underlying link must not both
count the same queue or admission. Packet loss percentages are
`100 * SUM(delta(dropped)) / SUM(delta(offered))` for the same resources and time
range. They are not unique-packet end-to-end TCP loss. CPU and network percentages
must not be added together. DATA arrival and ACK counts need not be equal.

Wait counters include waits still in progress at the sample timestamp and waits
interrupted when a resource ends. Packet queue waits add across packets: two
packets waiting 3 ms contribute 6 ms. Egress and sender waits count time once per
resource/client, independently of the number of waiting packets. Concurrent
`cwnd` and `rwnd` blocking can increment both counters; they are not disjoint
causes to sum. Sender blocking applies to an active payload transfer after
handshake and uses actual sending eligibility, including SACK constraints.
Workload-gap waiting excludes congestion-control pacing and final ACK waiting.
ACK-pending time includes ordinary RTT without loss and does not by itself prove
retransmission or RTO waiting.

Weights come from the LB's per-backend routing state rather than the physical
backend host. They share the backend sampling interval. Their history may miss
changes between samples and does not replace a complete controller decision log.
Do not sum weight gauges as cumulative packet deltas.

## Records and exact values

A record contains exactly one `sample` or `transfer`. `EncodeRecord` validates it
and emits compact UTF-8 JSON. Its byte length, including the envelope and field
names, is `record_payload_bytes`; it excludes batch framing, SQL/index overhead
and simulated network payload. This same definition applies to both record kinds.

Endpoint samples preserve a run-local unsigned 64-bit `sequence`, `endpointKind`,
stable `endpointId`, optional `clientGroupId`, `sampleKind`, actual
`virtualTimeNanoseconds` and selected `values`. Sequence and timestamp are JSON
decimal strings, as are every field value. Their Go types remain exact integers.
The sample kinds are `periodic`, `clientStart` and `clientEnd`; the latter two
apply only to clients. Sequence distinguishes samples sharing a timestamp.
Counters accept the full uint64 range, including values above 2^53 and signed
BIGINT. Packet queue-wait sums also use uint64. Single-resource/sender elapsed
times use nonnegative signed 64-bit nanoseconds. Store unavailable values as
missing/NULL rather than zero.

Transfer measurements have stable `transferId` and `clientId`, optional group
and backend IDs, `outcome` (`succeeded`, `failed`, `inProgress`), a failure reason
for a failed transfer and the time the record was observed. They retain client
birth, first SYN, handshake completion, final DATA ACK and client end timestamps
when available. Optional times and durations are pointers in Go and exact decimal
strings in JSON; a missing phase differs from a zero-duration phase.

The phase definitions are:

| Phase | Start | End |
| --- | --- | --- |
| Handshake | First SYN / `transferStartedAtNanoseconds` | Client observes completed handshake. |
| Payload | First actual DATA transmission | Client observes cumulative ACK of the complete payload. |
| Overall transfer | First SYN | The same final DATA ACK. |
| Connection/client lifetime | Client creation | Actual client end, including TCP teardown where applicable. |

Payload start is retained by the model; the record supplies the measured payload
duration, which can be smaller than the handshake-to-final-ACK interval. For
example, handshake completes at 1 ms, a workload gap delays first DATA until
11 ms, and final ACK arrives at 13 ms: payload duration is 2 ms, while the
overall transfer from time zero is 13 ms. Later FIN/TIME_WAIT does not lengthen
these completed phases. RTT remains a separate measurement, and the existing
backend connection-life p95 retains its own SYN-to-FIN semantics and coverage.

One final transfer record is attempted at client end or run end. A client still
active when the run ends has a partial observation, not an invented success or
failure. Failed or cancelled work gets no successful final-DATA-ACK timestamp.
SYN-only traffic is excluded from ordinary transfer success/percentile cohorts.

## Sampling and shared budgets

The observation scheduler is separate from model events and does not consume
`MaxEvents`, model event IDs, pending events or RNG. The owner of the world reads
state after all model events at a virtual timestamp, including configuration
changes. A database worker receives detached records and never reads live model
objects. Sampling itself does not consume modeled CPU or network bandwidth.
History does not keep an already finished model alive.

Selected clients also attempt `clientStart` and `clientEnd` samples at their
actual lifecycle timestamps, using the selected fields and shared budgets.
These are separate from payload completion. A client alive for only 10 ms can
therefore have boundary samples even with a 50 ms periodic interval. Periodic
and boundary records at the same timestamp retain separate sequence numbers.

Endpoint samples and transfer measurements share both run limits, even when all
endpoint history is disabled. Each record consumes one `maxHistorySamples`
unit and its complete encoded byte count. Admission must check confirmed saved
plus reserved plus incoming records/bytes against both limits, alongside the
application-owned buffer (initially 16 MiB). Confirmed saved counters advance
after COMMIT. Existing admitted records retain their reservations while in flight.

A full or busy buffer immediately omits a new record, including lifecycle and
transfer records. The engine does not wait or retry admission. Saved/admitted
data is not replaced by newer samples. Adaptive recording may increase virtual
sampling intervals under pressure, with hysteresis, without changing simulation
time or model results. A run-wide sample/byte limit closes further recording,
flushes admitted data and retains the earlier history; it does not stop simulation
or its final aggregate counters. Later buffer drain does not reopen that history.
Manifest coverage identifies omissions, actual time range, interval changes and
the time/reason recording stopped. Do not extend the last point to the end of
the run after a budget cutoff.

## Cost estimate

`Estimate(config, clientCount, backendCount, duration)` reports selected endpoint
counts, approximate encoded bytes per endpoint sample, bytes for a collection of
all selected endpoints, periodic sample counts, extra client-boundary samples,
transfer measurements and total attempted records/bytes. All large output
integers are JSON decimal strings. The collection figure assumes all selected
sections are due together; their configured intervals may differ.

The estimate assumes endpoints live for the full virtual duration, periodic
sampling includes time zero, selected clients add two lifecycle samples and each
configured client may produce one transfer measurement. ID selection is capped
by the supplied endpoint count. Without scenario group membership, group
selection uses all clients as an explicit upper bound. Actual lifetimes,
SYN-only traffic, missing IDs, adaptive intervals and omitted samples can reduce
the count. Estimates show attempted cost before retention budgets, with separate
flags when either limit is exceeded.

Byte estimates use compact uncompressed JSON, 32-byte ASCII IDs, maximum-width
integer strings and a 23-byte floating-point weight representation. They include
the Record envelope, selected field names, timestamps and identity metadata.
Different identifier lengths, escaping and numeric values change actual sizes.
This is an approximation rather than a PostgreSQL disk-size guarantee; database
rows, indexes, compression and transport overhead are excluded. Overflow of
estimate arithmetic returns an error rather than wrapped totals. Faster real
execution can generate data faster than storage can accept it, independently of
virtual sample intervals.

## Missing data and aggregates

Rates use counter differences per endpoint and the actual time between available
samples. A missing sample must not lose a counter increment or cause division by
the nominal interval. Only presentation may interpolate; export preserves the
observations and gaps. `AVG` is the ordinary arithmetic mean of available
samples, with equal weight per sample. It is described as a "sample mean" and
does not reconstruct a fixed grid or compensate for adaptive sampling.

An unavailable metric displays `NO DATA` with a specific English explanation:

| Situation | Explanation |
| --- | --- |
| Metric not selected | `Reason: This metric was not selected in the sampler configuration.` |
| Derived metric missing dependencies | `Reason: Required fields were not selected: offeredPacketsNetwork.` |
| Endpoint not selected | Explain that this endpoint was outside the recording selection. |
| No stored samples in the requested range | Explain the empty range or recording gap. |
| A cumulative counter has no prior observation | Explain that there are too few samples to calculate a delta. |
| Drop-rate denominator is zero | Explain that no packets were offered to the resource in the interval. |

API responses use stable reason codes and missing dependency names. They do not
replace missing data with zeros. Zero drops with a positive offered-packet
denominator is a valid 0%. Partial histories retain valid points and expose gaps
and coverage. Loading and query errors have their own UI states.

New phase p95/p99 values are final Results data, available only after normal run
completion, Stop and save or a controlled engine error and storage finalization.
They use stored final transfer measurements and report sample counts and coverage;
chart interpolation and dropped history samples are not percentile observations.
They do not add a live percentile aggregator. The backend's final execution
counters remain authoritative independently of endpoint history gaps.

Percentiles use discrete observed durations, matching PostgreSQL
`percentile_disc(0.95)` and `percentile_disc(0.99)`, without interpolation between
durations. Queries select half-open virtual windows `[from,to)` by the phase's
completion timestamp: handshake completion for handshake, final DATA ACK for
payload/overall transfer, and client end for lifetime. Scope may be global or
filtered to a backend. A missing phase is excluded only from that phase's cohort;
a completed handshake can still count when payload later fails. Every result
reports its unit, contributing sample count, coverage and aggregation basis.

Stable `NO DATA` reason codes are `metricNotSelected`,
`requiredFieldsNotSelected`, `endpointNotSelected`, `noSamplesInRange`,
`insufficientSamples` and `noOfferedPackets`, respectively, for the situations
listed above. Missing dependencies accompany `requiredFieldsNotSelected`.

## Database Results interface

The Results list loads saved run summaries without endpoint histories. Opening a
run loads its summary, recording coverage and four bounded charts: load-balancer
TX rate, network drop percentage, CPU drop percentage and active clients. Each
chart query returns at most 500 points. Additional endpoint metrics and transfer
phase percentiles load only when their sections are expanded. Configuration and
the full coverage manifest are available in a separate details section.

Metric queries can select the endpoint kind, endpoint ID, client group, source
field, value or counter-rate mode, and a half-open virtual nanosecond window.
Value mode reports the mean recorded value, rather than a sum across endpoints.
Counter rates use actual observation intervals. Drop percentages use the ratio
of summed corresponding dropped and offered counter increments. CPU and network
drop percentages remain separate.

Recorded points are plotted at their real timestamps. The interface does not
draw invented points across gaps or extend a truncated history to the end of the
run. Plot coordinates are approximate, while point values, counters, nanosecond
timestamps and exports retain their exact decimal strings. `NO DATA` and its
server-provided reason are separate from loading and request failure states.

Percentiles are queried after successful persistence finalization. A phase can
be filtered by backend, client group, client ID and completion-time window.
The table shows contributing count, minimum, mean, maximum, p95 and p99. Missing
or unfinished phases remain unavailable; a measured zero is retained. Partial
recording exposes its omissions and coverage, and the table describes only the
measurements that were actually stored.

The simulation's disabled **Saving** control means the backend is still writing
or finalizing the result. **Saved** confirms successful database finalization.
Recording errors are shown separately from execution errors. Results no longer
depends on a browser-local result archive or on keeping a tab open for a local
save retry. The sampler editor and theme can still retain browser preferences.

**Export selected report JSON** and **Export selected report XLSX** include the
run metadata, scenario and sampler configuration, final summary, history
manifest, and the metric/percentile query results loaded in that run's open
details. Every query retains its filters and time bounds. Empty results retain
their reasons; gaps are not filled. These exports are selected reports, not a
full raw endpoint-history archive. To add a different metric or cohort, load it
before exporting. XLSX keeps exact counters and nanosecond values as text and
splits long JSON documents into numbered text parts.
