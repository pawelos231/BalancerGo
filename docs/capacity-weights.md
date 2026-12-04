# Capacity weights: model and limits

The public JSON and scenario language both support `manual` and `auto` base weights.
Use `fixed.baseWeights.policy` in JSON or `base-weights auto` in source. This policy
selects nominal base weights. The static controller proposes those values; health
and drain determine the applied weight. The `weightedRoundRobin` algorithm (`algo wrr` in
source) uses applied magnitudes for proportional new TCP mappings. Ordinary round
robin and random still treat all positive weights alike.

`manual` uses each backend's declared weight, defaulting to 1. The
`auto` source estimates relative capacity from configured backend resources
and replaces every manual weight, including an explicit zero. The declarations
remain available for inspection and still undergo normal validation.
This is a configured capacity estimate. The
[control plane](control-plane.md) keeps its base separate from proposed and applied values.

## One reference transfer

Capacity is measured in **full data segments per second**. The scenario's MSS
defines the reference payload. An ordinary data packet has `MSS + 40` wire bytes;
its standalone ACK has 40 bytes, matching this simulator's IPv4/TCP packet model.

Use one ACK per segment unless delayed ACK is enabled; then use its configured
segments-per-ACK threshold. This approximates a steady, saturated stream.
ACK timers, small windows, short final segments, retransmissions, SYN/FIN and SACK
options can change the actual packet mix. The estimate does not predict them.

## Resource limits

For one backend, let:

| Symbol | Configured input | Unit |
| --- | --- | --- |
| `T` | Mean realized packet-processing time | ns |
| `C` | Nominal core count | cores |
| `D` | Mean bandwidth from LB to backend | bit/s |
| `R` | Mean bandwidth from backend to LB | bit/s |
| `A` | Reference data segments per ACK | segments |

```text
CPU limit       = C * 1e9 / T
Data-link limit = D / (8 * (MSS + 40))
ACK-link limit  = R * A / (8 * 40)
Capacity        = min(CPU limit, Data-link limit, ACK-link limit)
Weight          = Capacity / largest capacity in the same complete state
```

The backend CPU processes the received data packet. Emitting its ACK does not
submit a second packet to that CPU in the current model. Mean cost zero bypasses
the CPU limit. Zero cores means zero CPU capacity in the pure calculator, even
with zero cost; ordinary scenario host settings require at least one core.

For example, with MSS 1460 B, one core at 10 microseconds per packet, and
1 Gbit/s in both directions, the limits are 100,000 data segments/s for CPU,
about 83,333 for the data link, and 3,125,000 for the ACK link with immediate ACKs.
The data link limits this backend. An otherwise identical backend at
20 microseconds per packet is CPU-limited to 50,000, giving relative weights
`1` and `0.6` in a state containing just these two backends.

Shared LB limits do not cap each backend separately: doing so would flatten
relative weights whenever the shared LB is the bottleneck. Queues, loss, travel
time, current use, health, drain and intermittent availability do not enter this
nominal formula. Health and drain still filter eligible backends separately.

## Profiles without random draws

Summaries describe **realized whole units**, including the sampler's `floor`.
They are prepared before Start and cached by profile name across all complete
states during each normalization. Unused definitions do not require capacity
summaries. Preparation never consumes RNG or changes seeded runtime draws.

- Constant: floor the exact declared value.
- Uniform `[a,b)`: average the integer buckets exactly. Integer bounds give
  `(a+b-1)/2`, not `(a+b)/2`.
- Discrete weighted and empirical: floor each outcome, then average with its
  declared probability; repeated empirical observations keep their multiplicity.
- Bernoulli: its probability of one.
- Bounded Poisson: use its conditional probabilities over the accepted support;
  the unbounded mean parameter is not the conditional mean.
- Other bounded continuous profiles: integrate the monotone conditional quantile
  after flooring it. Reuse the distribution's existing inverse implementation;
  do not substitute its location or untruncated mean.

For continuous summaries, adaptively subdivide probability intervals and bound
their integrals between the endpoint outcomes. Stop when the reported absolute
error is at most **0.5 base units or 0.01% of the mean**, including a floating
conversion allowance. For a CPU cost, 0.5 base units means 0.5 ns; for a link rate,
it means 0.5 bit/s. The target is the mean of the existing numerical sampler's
realized outcomes, rather than a new approximation of its unbounded parent law.
Include its finite probability-grid allowance too: these continuous samplers use
`2^52` midpoint cells, for which the realized support width divided by `2^52`
is a safe monotone-quantile error bound relative to the continuous integral.
The integral extends the quantile constantly beyond its first and last reachable
midpoints, so unreachable extreme tails do not inflate that support width.
Conditional endpoint probabilities are widened for floating interpolation, and
the error includes an allowance for its rounding jitter. The bound uses the
existing numerical inverses as monotone maps; it does not certify library CDF
accuracy against a separate ideal distribution.

Limit preparation to **131,072 quantile evaluations** per continuous summary.
Reject a profile with a field-specific error if the precision cannot be resolved.
There is no fallback to random samples or a nominal parameter. Exact rational
formulas account for conversion to binary64; Poisson summaries also account for
the numerical accumulation used by their finite-support recurrence.

A bandwidth process samples a rate per independent time period. Its arithmetic
mean rate is the nominal time-average approximation here. A harmonic mean would
instead describe rates redrawn per packet. A packet keeping its start rate across
a period boundary is an additional approximation. Duration profiles do not
weight rates because rate and duration draws are independent in this model.

Backend `initialProfileSelection` with `auto` is rejected at that field in
every complete state; its correlated directional mixture is unsupported. It
never falls back silently to unselected default links. Client profile selection
is unrelated to estimating backend-relative resources and remains supported.

## Time and edge cases

Prepare all complete states and their summaries before Start. Apply computed
weights atomically with the state's other edits; keep them constant until the
next declared state. Existing TCP mappings remain pinned. Random outages do not
recalculate this baseline; dynamic feedback belongs to the future control plane.

- Empty backend set: empty weights.
- All capacities zero: all weights zero, without manual or equal-weight fallback.
- Unbounded maximum: unbounded backends get 1, finite backends get 0.
- Do not serialize infinity: represent an unbounded component explicitly.
- Reject unrepresentable finite overflow or positive underflow instead of silently
  producing an unlimited limit or zero capacity/weight.
- Keep declared/default and effective weights separate, including explicit zero
  and explicit one, across normalized settings, live views and exports.

When applying a valid `auto` base-weight document that contains manual declarations,
the frontend lists every ignored backend, state and declared value and asks for
confirmation. Explicit zero and one both require confirmation. An omitted or
null weight supplies default one without being a declaration, so it does not.
Canceling preserves the previously applied JSON, the current JSON draft and
source edits. Confirming Apply never starts a run. The CLI and backend validate
the same declarations without an interactive prompt.

Planned topology, live topology and Results use the backend's recorded reference
MSS, segments per ACK, CPU/data/ACK limits, nominal capacity and input means.
Each mean retains its method (`fixed`, `exact`, `poisson` or `quantile`) and
absolute error. A zero-cost CPU is displayed as having no CPU limit. Display
rounding does not alter the raw JSON or XLSX values.

## Scope, evidence and validation

This formula is our configured-resource approximation, not an IPVS formula or a
hardware performance prediction. Keepalived's
[configuration reference](https://www.keepalived.org/documentation/keepalived-conf/)
documents a supplied relative `real_server` weight, defaulting to 1, and
`inhibit_on_failure`, which sets a failed server's weight to zero. It does not
define this CPU/link formula. A separate controller could later supply these
computed values to IPVS.

The local model assumptions come from:

- [Packet wire sizes](../simulator/internal/network/packet/packet.go): payload plus 40 bytes and any
  modeled TCP options.
- [Backend receive processing](../simulator/nodes/server/tcp.go): received packets
  enter the host CPU; outbound ACK generation has no separate CPU submission.
- [Host limits](../simulator/internal/host/types.go): positive configured cores and the
  zero-cost bypass.
- [Integer samplers](../simulator/internal/randomness/samplers/samplers.go): exact discrete
  outcomes or one floor operation for continuous samples.
- [Network processes](../simulator/internal/experiment/scenario/models/network-random-types.go): a sampled
  bandwidth stays in effect for a virtual period; active transmissions retain
  their captured rate.

## Runnable examples

These source/JSON pairs appear in the Scenario library under the same titles.
Each runs for 180 virtual seconds. The first three compare nominal estimates with
ordinary round robin; the WRR example uses those estimates for new mappings.
None promises measured throughput or a byte ratio.

| Library title | Focus | Canonical files |
| --- | --- | --- |
| Capacity estimate: CPU cores | Equal packet cost with different core counts | [Source](../examples/capacity/capacity-cpu-bottleneck.lb), [JSON](../examples/capacity/capacity-cpu-bottleneck.json) |
| Capacity estimate: data and ACK paths | Different limiting directions with delayed ACK | [Source](../examples/capacity/capacity-asymmetric-links.lb), [JSON](../examples/capacity/capacity-asymmetric-links.json) |
| Capacity estimate: sampled CPU and timeline | Profile means, resource and membership changes, ignored declarations | [Source](../examples/capacity/capacity-sampled-timeline.lb), [JSON](../examples/capacity/capacity-sampled-timeline.json) |
| Weighted round robin: CPU capacity weights | One and three cores produce a `3:9` new-mapping split | [Source](../examples/weights/weighted-round-robin-capacity.lb), [JSON](../examples/weights/weighted-round-robin-capacity.json) |

Validation covers equal resources, CPU and each link as the
bottleneck, CPU bypass, degenerate capacities, bounded skewed profiles, unchanged
RNG sequences, changes of membership/resources, ignored declarations and canceled
UI Apply. [Smooth weighted round robin](weighted-round-robin.md) uses positive
effective magnitudes directly for proportional new assignments. RR/Random ignore
positive magnitudes, while effective zero excludes new assignments with every
algorithm. Capacity weights alone promise no traffic ratio or achieved throughput.
