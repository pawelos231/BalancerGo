# Control plane and routing weights

The control plane proposes relative weights for new TCP mappings. It uses a
separate policy from the connection selector: `static` supplies nominal base
weights, while algorithms such as weighted round robin choose among eligible
backends. The available policies are `static`, `latency-threshold`,
`load-threshold`, `latency-feedback` and `load-feedback`.

Each backend has three current numeric values:

| Stage | Meaning |
| --- | --- |
| Base | Manual declaration, default 1, or the configured automatic capacity estimate. |
| Proposed | Last accepted controller request; initially the base. |
| Applied | Proposed weight while observed healthy and outside drain; otherwise zero. |

The author's declared weight and whether it was explicit remain separate
metadata. An automatic base can therefore differ from a retained declaration.
Health and drain preserve the proposal, so recovery restores it. Existing TCP
mappings remain pinned when any weight changes. A committed numeric base-value
edit resets the affected proposal to its new base before requesting a decision.
Declaration metadata, names and capacity explanations preserve the proposal when
the numeric base stays the same.

## Static controller

`static` is the default and accepts every supported connection selector. It
proposes the current base unchanged. Weighted round robin, weighted least
connections, shortest expected delay and Never Queue use positive weight
magnitudes; ordinary round robin and other unweighted selectors still use zero
as an exclusion for new mappings.

With `base-weights auto`, the source estimates nominal capacity from configured
CPU and link settings. Timeline resource edits can change that estimate. Static
does not adapt to delivered load measurements, queue occupancy or probe response
time. Probe thresholds independently control health exclusion. Scaling every
backend's positive weight by the same factor does not impose global admission
control or resolve a shared LB bottleneck.

The runnable [static timeline example](../examples/control-plane/README.md) uses
continuous new arrivals, an administrative drain and two manual base edits.
Its verified mapping windows distinguish the retained base/proposal from the
health-and-drain mask, while existing mappings remain pinned. Default and
explicit static configuration produce identical virtual results and CPU/link
counters. Optional periodic static decisions still pay ordinary shared LB CPU
cost, although their proposal remains the configured base.

## Latency-threshold controller

`latency-threshold` reduces the weight of a reachable backend after consecutive
high native probe response times, then restores it after consecutive low results.
It requires an algorithm that uses weight magnitudes in every timeline state:
weighted round robin, weighted least connections, shortest expected delay or
Never Queue. Admission rejects incompatible future states before starting a run.
The controller sends dedicated latency probes at `report-interval` and requests
no backend resource reports. Health checks keep their own schedule and thresholds;
their results do not advance the latency policy.

Both latency probes and resource reports default to a one-second virtual interval.
A latency attempt has a separate, fixed one-second deadline, including CPU and
network waiting. Only one attempt per backend may be pending: intervening ticks
are skipped, and the next free tick starts a new attempt. A timeout counts as a
high-latency result without changing observed health. Late and duplicate replies
still consume ordinary network/CPU resources but cannot resolve an attempt twice.
The two probe purposes share the same physical transport, not their outcome state.

Select it in native JSON with the optional, sparse parameter object:

```json
{
  "policy": "latency-threshold",
  "latencyThreshold": {
    "highNanoseconds": 50000000,
    "lowNanoseconds": 20000000,
    "highSamples": 3,
    "lowSamples": 3,
    "reducedFactor": 0.25
  }
}
```

The values shown are the selected defaults. Omitted or null fields inherit them.
High must be greater than low, low must be nonnegative, each sample count must
be in `1..1000000`, and the factor must be finite and in `[0,1]`. Static rejects
a nonnull `latencyThreshold` block rather than ignoring its settings. Normalized
output includes concrete parameters only for the selected policy.

A timely RTT at or above high advances the high streak and clears the low one;
a timeout is also a high result. A timely RTT at or below low advances the low
streak and clears the high one, including a valid zero-time response. A result
strictly between the boundaries clears both streaks and retains the current
normal or reduced regime. Duration comparisons retain exact integer nanoseconds.
When the corresponding streak reaches its threshold, the proposal becomes
`base * reducedFactor` or returns to base. A zero base stays zero.

Only a fresh, distinct resolved probe outcome advances this state. Identity is
the pair of reply and timeout counters, so different results at the same virtual
instant remain distinct. Repeated periodic decisions and another backend's
receipt do not consume a cached outcome again. Missing or stale data preserves
the last proposal without advancing streaks or consuming the token. A numeric
base-value change resets the regime and streaks while retaining consumed tokens;
the next unseen fresh outcome can be used once with the new base. Replacement
lifetimes reset all state, and absent backends are pruned. This configuration and
lifetime bookkeeping still runs while delivered measurements are stale.
An internal numeric-base revision preserves these resets when several commits
coalesce behind one pending CPU decision, including a change away and back to
the same value. Declaration-only edits do not advance that revision. It adds no
scenario field or public weight stage.

The [latency-threshold example](../examples/control-plane/README.md#latency-threshold)
increases both directed paths to one backend while keeping probe replies within
the health deadline. Its proposal falls and recovers while observed health stays
true. Probe RTT includes CPU waits, all three network hops and serialization; it
is an end-to-end control-path measurement, rather than TCP payload latency or a
direct measure of application demand. Relative weight changes redistribute new
mappings and leave existing flows pinned.

## Load-threshold controller

`load-threshold` consumes delivered backend resource reports. It requires the
same four weight-aware algorithms as latency threshold in every timeline state.
It requests reports at the common report interval, without requiring fresh probe
RTT observations for its pressure calculation. Probe health independently masks
the applied weight when a backend becomes unhealthy.

The optional selected parameter block has these defaults:

```json
{
  "policy": "load-threshold",
  "loadThreshold": {
    "high": 0.8,
    "low": 0.5,
    "highSamples": 3,
    "lowSamples": 3,
    "reducedFactor": 0.25
  }
}
```

High and low must be finite with `0 <= low < high <= 1`. Sample counts use the
same `1..1000000` limit and the factor must be finite in `[0,1]`. Omitted or null
selected fields inherit their defaults. Other policies reject a nonnull
`loadThreshold` block, and load threshold rejects latency-specific parameters.

Pressure is the maximum known ratio below, clamped to `[0,1]`:

| Ratio | Measurement |
| --- | --- |
| CPU utilization | Busy core-time divided by available core-time over the report window. |
| CPU queue occupancy | Waiting packet-time divided by queue-capacity-time over the window. |
| Return queue occupancy | Queue depth divided by capacity at collection time. |
| CPU queue rejection | CPU queue drops divided by offered CPU work over the window. |
| Return queue rejection | Return queue drops divided by offered return packets over the window. |

A zero denominator makes that component unknown. Measured zero is valid and can
advance recovery; wholly unknown pressure retains the previous proposal without
consuming its report sequence. Zero-capacity queue full-time does not substitute
for normalized occupancy. A queue shrink can produce raw occupancy above one;
the report retains it and the policy clamps only its pressure value. The report's
CPU-enabled flag describes its final instant and does not invalidate a known
utilization ratio measured over that window.

Wire-byte rates and loss deltas remain diagnostics, rather than invented link
utilization or physical loss probabilities. The backend report does not expose
the LB-owned forwarding FIFO. Pressure is a resource heuristic, not a count of
application requests or an estimate of shared LB load.

At or above high, a fresh report advances the high streak; at or below low, it
advances the low streak. The middle band clears both streaks while retaining the
current regime. Reaching a streak threshold proposes `base * reducedFactor` or
restores base. The policy consumes a report sequence at most once for a backend
lifetime; stale, missing or reordered data never advances its metric state.
Base-value revisions and lifetime resets follow the same bookkeeping rules as
latency threshold, including resets while reports are stale and coalesced base
round trips behind a pending CPU job.

Collection costs one shared backend CPU job and a 256-byte report on its return
link and shared LB ingress. Receipt and a resulting decision each cost one shared
LB CPU job. A completed local sample cannot affect steering before its report
arrives and the decision finishes. See [resource-report timing](resource-reports.md).

The [load-threshold example](../examples/control-plane/README.md#load-threshold)
keeps both backends probe-healthy while temporarily increasing one CPU's cost.
Its wider low threshold holds the reduced regime until resources recover.
With other settings, steering can itself lower pressure enough for re-entry
before a physical slowdown ends; this is a consequence of the feedback loop.

## Latency-feedback controller

`latency-feedback` gradually adjusts a reference-latency score from fresh native
probe outcomes. It uses the same weight-aware selectors and probe-only source as
latency threshold. Its selected optional parameters default to:

```json
{
  "policy": "latency-feedback",
  "latencyFeedback": {
    "referenceNanoseconds": 20000000,
    "smoothing": 0.2,
    "minimumFactor": 0.1
  }
}
```

Reference must be positive, smoothing finite in `(0,1]`, and minimum factor finite
in `[0,1]`. Omitted or null selected fields inherit defaults. Other policies
reject a nonnull `latencyFeedback` block, and this policy rejects other selected
parameter objects. Normalized output and compiled inspection values detach the
concrete settings from input and each other.

For a timely positive RTT, one fresh outcome applies:

```text
factor = clamp(reference / RTT, minimumFactor, 1)
desiredWeight = base * factor
nextWeight = proposed + smoothing * (desiredWeight - proposed)
```

A valid zero RTT makes the desired weight equal to base. Timeout makes it
`base * minimumFactor`. Smoothing one applies the desired score immediately;
smaller gains approach it over distinct outcomes. An intrinsic 50 ms RTT with a
20 ms reference therefore approaches factor `0.4` on repeated results. It does
not repeatedly multiply the existing proposal by `0.4` toward the floor. The
reference defines a relative score and supplies no promise that RTT will reach
that value. Changing weights also cannot remove intrinsic path travel time.

The accepted LB proposal is the smoothing state. The policy retains only one
backend lifetime and consumed probe-counter pair per present ID. Missing or stale
results, repeated clock decisions and another backend's receipt do not add a
smoothing step. Numeric base edits reset the accepted proposal in its owner while
preserving consumed tokens, including coalesced base round trips. There is no
second private filter value to fall out of sync after a rejected proposal batch.
Replacement lifetimes reset sample identity and removed IDs are pruned.

The [latency-feedback example](../examples/control-plane/README.md#latency-feedback)
uses a 10 ms reference and 0.2 smoothing. Its physically available, healthy backend
gradually receives fewer new mappings as its path slows, then gradually recovers.
Finite smoothing generally leaves its proposal below one at the run horizon.
Earlier TCP mappings remain pinned, and the policy requests no resource reports.

## Load-feedback controller

`load-feedback` incrementally adjusts the accepted weight using delivered
resource pressure. It uses the same report-only source, pressure definition and
weight-aware selectors as load threshold. Its selected optional parameters
default to:

```json
{
  "policy": "load-feedback",
  "loadFeedback": {
    "targetPressure": 0.7,
    "smoothing": 0.2,
    "minimumFactor": 0.1
  }
}
```

Target pressure and smoothing must be finite in `(0,1]`; minimum factor must be
finite in `[0,1]`. Omitted or null selected fields inherit defaults, while other
policies reject a nonnull `loadFeedback` block. This policy rejects their
parameter blocks as well.

For each fresh, known positive pressure, the desired weight is:

```text
seed = proposed
if seed == 0 and base > 0: seed = base
desiredWeight = clamp(seed * targetPressure / pressure, base * minimumFactor, base)
nextWeight = proposed + smoothing * (desiredWeight - proposed)
```

Known zero pressure requests the base. A zero base stays zero. Base-seeding a zero
proposal permits recovery even when the minimum factor is zero; smoothing still
starts from the actual accepted proposal. The floor constrains the desired
weight, and recovery from zero can initially be below that desired floor.

Unlike the latency reference score, each correction scales the accepted weight.
Repeated pressure above target therefore continues reducing its desired value
until pressure falls or the configured floor limits correction. This can approach
the requested pressure when other backends have spare capacity. Delayed and noisy
report windows, relative routing shares and floors prevent a guaranteed target
or SLO; uniformly reducing all weights cannot relieve shared overload.

The accepted LB proposal is the only smoothing state. The policy stores only a
backend lifetime and consumed report sequence per present ID. Duplicate, older,
stale, missing and wholly unknown reports add no smoothing step. The owner resets
the accepted proposal on numeric base changes while preserving consumed tokens;
replacement and removal reset sample identity. Reports and decisions retain the
shared resource costs described above.

The [load-feedback example](../examples/control-plane/README.md#load-feedback)
keeps probe health true while one backend's CPU temporarily slows. Its pressure
and proposal decline gradually, followed by gradual recovery while new clients
are still arriving. The proposal remains below one at the run horizon, and all
earlier mappings stay pinned.

## Common configuration

All fields of native `fixed.controlPlane` are optional. Omitted and null fields
use these defaults:

```json
{
  "policy": "static",
  "reportIntervalNanoseconds": 1000000000,
  "decisionClock": "virtual",
  "decisionIntervalNanoseconds": 0,
  "freshnessWindowNanoseconds": 5000000000
}
```

The equivalent source block is:

```text
control_plane {
  policy static
  report-interval 1s
  decision-clock virtual
  decision-interval 0s
  freshness-window 5s
}
```

Report interval and freshness window must be positive. Decision interval must be
nonnegative; a real clock requires a positive interval. A zero virtual interval
requests a decision when the selected policy's required measurements arrive.
Static requires neither probe-result decisions nor resource reports, so its
default configuration adds no periodic control work. Probe health still runs
independently and immediately masks the applied weight after its thresholds.

A positive interval chooses clock-only periodic decisions. Fresh measurements
still update the cache but do not bypass the clock. The first virtual decision
is due after one interval. The real clock is polled by the execution owner between
bounded event batches, using the latest poll plus one interval as its next due
time. It creates no background writer or backlog of missed ticks. A fast unpaced
run can finish before any real periodic decision. Real-clock outcomes can depend
on execution hardware and pacing; the read and apply still occur in virtual time.

A committed configuration change explicitly requests a decision after its atomic
configuration phase, for either cadence.

## Ownership, measurement and cost

The standalone `controlplane` package contains the policy interface, detached
observations, proposals and policy implementations. It has no server, network, engine or
queue references. Each backend observation contains its registration lifetime,
the three weight stages, LB-owned health results, World-owned controller latency
results and the most recent delivered
[resource report](resource-reports.md). Probe outcome counters identify new
results, including distinct results at the same virtual timestamp.

World owns scheduling and freshness. It uses measurement time rather than receipt
time to determine age. Missing or stale required measurements retain the previous
proposal; before the first valid measurement that is the base. Staleness does not
invent a measurement of zero or query fresh physical resource state. Freshness
is evaluated when a decision runs, without a separate expiry timer.

Requests coalesce to at most one pending decision. An ordinary zero-delay owner
event precedes submission to the shared LB CPU, so even an immediate CPU cannot
overtake remaining configuration work at the same timestamp. CPU completion
reads current committed configuration and delivered caches. Decision processing
costs one ordinary LB packet-processing job; a full queue rejects it and releases
the pending slot for a later request. No synthetic packet, client or TCP mapping
is created. Static does not request resource collection or controller latency
probes; the common report interval schedules latency attempts or resource reports
according to the selected policy.

The entire returned proposal batch must name known, unique backend IDs with
finite weights in `[0,1]`. Invalid batches change nothing. Accepted updates are
also checked against captured backend lifetimes and the current configuration
revision. Retiring a backend or stopping/resetting the world invalidates old
work. Policies receive detached values and cannot mutate live measurement caches.

Live topology samples carry only `{base, proposed, applied}` for each backend.
The immutable topology definition retains declared-weight and capacity metadata.
Health and controller changes therefore appear without resending definitions or
client metadata; final results read the current three stages directly.

The [control diagnostics guide](control-diagnostics.md) describes the bounded
history, source evidence, summary counters and terminal/inspection delivery.
