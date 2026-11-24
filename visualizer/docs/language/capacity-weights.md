# Automatic base weights

## Summary

`base-weights auto` estimates base routing weights from each backend's CPU,
data link and ACK link. These are nominal model estimates, not measured
throughput. The policy replaces explicit manual weights after confirmation and
keeps existing TCP mappings pinned.

**Base weight source:** `auto` supplies base weights from configured
resources at startup and recalculates them for subsequent timeline states.
It does not respond to measured load. The separate [control plane](/docs/language/control-plane)
keeps these values with `static`, or can reduce them using
[latency thresholds](/docs/language/latency-threshold) or
[load thresholds](/docs/language/load-threshold), or adjust them gradually with
[latency feedback](/docs/language/latency-feedback) and
[load feedback](/docs/language/load-feedback).

## On this page

- [Select automatic base weights](#select-automatic-base-weights)
- [Calculate nominal capacity](#calculate-nominal-capacity)
- [Read estimate limits](#read-estimate-limits)
- [Profile means and validation](#profile-means-and-validation)
- [Explicit weights and Apply confirmation](#explicit-weights-and-apply-confirmation)
- [Initial profile compatibility](#initial-profile-compatibility)
- [Examples](#examples)

## Select automatic base weights

Select `base-weights auto` to calculate base weights from configured backend
resources. The policy is fixed for the run; complete states prepare new estimates
when resources or pool membership change. Estimates stay constant between those
states, including during random outages. Existing TCP mappings stay pinned.

```lb-fragment context=top-level
base-weights auto
```

See [declaring backends](/docs/language/backends),
[CPU processing](/docs/language/cpu) and [endpoint links](/docs/language/endpoint-links)
for the resource settings used by this policy.

## Calculate nominal capacity

Capacity describes a nominal saturated transfer in full data segments per second.
Its reference payload is the configured [TCP MSS](/docs/language/tcp); ordinary
data packets add 40 wire bytes and standalone ACKs use 40 wire bytes. Delayed ACK
uses the configured segments-per-ACK threshold when enabled, otherwise one ACK
per segment.

| Component | Nominal limit in data segments/s |
| --- | --- |
| CPU | Nominal cores × 1,000,000,000 / mean processing cost in ns |
| Data link | Mean backend `from-lb` bit/s / (8 × (MSS + 40)) |
| ACK link | Mean backend `to-lb` bit/s × segments per ACK / (8 × 40) |

The smallest component is the backend's nominal capacity. Divide it by the largest
capacity in that complete state to obtain its base weight. A zero processing
cost means **no CPU limit**, rather than zero capacity. Shared LB bottlenecks,
queues, loss, travel time and intermittent availability do not enter this formula.
Physical availability, administrative drain and observed health remain separate
[eligibility checks](/docs/language/backend-availability).

## Read estimate limits

The capacity panel in planned topology, live topology and Results shows the
server's component limits, reference settings and mean inputs with their method
and absolute error. These are model estimates, not measured throughput. Short
transfers, final partial segments, TCP windows, ACK timers and retransmissions can
produce a different packet mix.

Select `algo wrr` to distribute new TCP mappings according to these effective
weights with smooth weighted round robin. Ordinary round-robin and random
algorithms ignore positive magnitudes. [Weighted Least Connections](/docs/language/weighted-least-connections)
uses them to compare mapping counts relative to estimated capacity.
[Shortest Expected Delay](/docs/language/shortest-expected-delay) adds the next
connection before comparing that count against the weight.
[Never Queue](/docs/language/never-queue) uses the weighted SED choice only after
every eligible backend has a mapping.
Effective zero still blocks new mappings;
existing connections remain pinned. A proportional mapping count does not
guarantee proportional bytes or achieved throughput. See the
[Weighted Round Robin selection rule](/docs/language/weighted-round-robin).
[Shared LB limits](/docs/language/shared-lb-limits),
[queues](/docs/language/queues) and [random network conditions](/docs/language/random-network-conditions)
can affect observed results even though they do not enter the capacity formula.

## Profile means and validation

For profiles, Go summarizes the sampler's realized whole units after flooring.
It caches each used profile's mean across the states during validation without
consuming RNG. Exact families use exact discrete calculations; bounded continuous
families use quantile integration with a reported error bound and a finite work
budget. An unresolved estimate rejects the affected field instead of falling back
to random samples or a distribution's nominal mean. A bandwidth process uses its
arithmetic mean rate as the nominal approximation.

## Explicit weights and Apply confirmation

All [manual weight declarations](/docs/language/manual-weights) remain visible and
valid, including `weight 0`, but `auto` replaces their effective values. Apply
lists every ignored declaration across all states and asks for confirmation.
**Back to editing**, Escape and a backdrop click preserve the applied JSON and
both editable drafts. Applying never starts a simulation.

An omitted weight or `weight null` means undeclared default one and needs no
confirmation. To stop new mappings independently of this policy, use `admin drain`.

## Initial profile compatibility

Backend `initial-profile` selection is unsupported with automatic base weights in any
state; choose fixed backend links or a fixed profile instead. Client
[initial profile selection](/docs/language/initial-endpoint-classes) remains supported.

## Examples

[Open the Scenario library](/) and try **Capacity estimate: sampled CPU and timeline**.
The [CPU cores](https://github.com/pawelos231/BalancerGo/blob/main/examples/capacity/capacity-cpu-bottleneck.lb)
and [data and ACK paths](https://github.com/pawelos231/BalancerGo/blob/main/examples/capacity/capacity-asymmetric-links.lb)
examples remain available as files. Each runs for 180 virtual seconds;
canonical source and native JSON pairs live under `examples/capacity/`.

**Weighted round robin: CPU capacity weights** uses `algo wrr` with one and three
CPU cores at the same packet cost. The resulting weights `1/3` and `1` give
twelve new TCP mappings a `3:9` split. This 180-second source/JSON pair lives under
`examples/weights/` and declares no manual weights.
