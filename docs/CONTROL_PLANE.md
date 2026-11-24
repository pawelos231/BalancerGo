# Control plane and routing weights

The control plane proposes relative weights for new TCP mappings. It uses a
separate policy from the connection selector: `static` supplies nominal base
weights, while algorithms such as weighted round robin choose among eligible
backends. Static is currently the only admitted controller policy.

Each backend has three current numeric values:

| Stage | Meaning |
| --- | --- |
| Base | Manual declaration, default 1, or the configured automatic capacity estimate. |
| Proposed | Last accepted controller request; initially the base. |
| Applied | Proposed weight while observed healthy and outside drain; otherwise zero. |

The author's declared weight and whether it was explicit remain separate
metadata. An automatic base can therefore differ from a retained declaration.
Health and drain preserve the proposal, so recovery restores it. Existing TCP
mappings remain pinned when any weight changes. A committed timeline base edit
resets the affected proposal to its new base before requesting a new decision.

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
