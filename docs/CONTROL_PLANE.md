# Control plane and routing weights

The control plane proposes relative weights for new TCP mappings. It uses a
separate policy from the connection selector: `static` supplies nominal base
weights, while algorithms such as weighted round robin choose among eligible
backends. The available policies are `static` and `latency-threshold`.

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
The controller uses the existing health probe observations and requests no backend
resource reports.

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
observations, proposals and static policy. It has no server, network, engine or
queue references. Each backend observation contains its registration lifetime,
the three weight stages, LB-owned probe results and the most recent delivered
[resource report](RESOURCE_REPORTS.md). Probe outcome counters identify new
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
is created. Static does not request resource collection; the common report
interval is used only by policies that require reports.

The entire returned proposal batch must name known, unique backend IDs with
finite weights in `[0,1]`. Invalid batches change nothing. Accepted updates are
also checked against captured backend lifetimes and the current configuration
revision. Retiring a backend or stopping/resetting the world invalidates old
work. Policies receive detached values and cannot mutate live measurement caches.

Live topology samples carry only `{base, proposed, applied}` for each backend.
The immutable topology definition retains declared-weight and capacity metadata.
Health and controller changes therefore appear without resending definitions or
client metadata; final results read the current three stages directly.
