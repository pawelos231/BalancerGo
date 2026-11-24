# Manual base weights

## Summary

Manual weights are the default source of base routing weights. Declare a backend's
`weight` as a fraction from `0` through `1`; zero prevents new mappings. Weighted
round robin uses positive magnitudes for relative connection assignments.
Ordinary round-robin and random selection treat positive weights alike.

**Base weight source:** `manual` and `auto` supply the base weights at
startup and when the timeline changes their configuration. They do not choose
how a controller reacts to measured load. The separate [control plane](/docs/language/control-plane)
keeps those values with `static`, or can reduce them using
[latency thresholds](/docs/language/latency-threshold) or
[load thresholds](/docs/language/load-threshold), or adjust them gradually with
[latency feedback](/docs/language/latency-feedback) and
[load feedback](/docs/language/load-feedback).

## On this page

- [Select manual weights](#select-manual-weights)
- [New mappings and timeline updates](#new-mappings-and-timeline-updates)
- [Read base proposed and applied weights](#read-base-proposed-and-applied-weights)
- [Native JSON and complete states](#native-json-and-complete-states)
- [Example files and automatic base weights](#example-files-and-automatic-base-weights)

## Select manual weights

`base-weights manual` selects the run-wide policy explicitly. Leaving the declaration
out selects the same policy. A backend's `weight` is a unitless fraction, not a
percentage; values do not need to sum to one.

| Declaration | Declared value | Used by manual policy |
| --- | --- | --- |
| Omit `weight`, or write `weight null` | Default `1` | `1` |
| `weight 1` | Explicit `1` | `1` |
| `weight 0.25` | Explicit `0.25` | `0.25` |
| `weight 0` | Explicit `0` | Excluded from new mappings |

This complete scenario declares two weights, excludes one backend at 10s and
restores its default at 20s:

```lb
run 30s
base-weights manual
balancer lb {
}
backend api-0 {
    weight 0.5
}
backend api-1 {
    weight 1
}
at 10s {
    set backend api-0 weight 0
}
at 20s {
    set backend api-0 weight null
}
```

## New mappings and timeline updates

Zero excludes a backend from **new** mappings; existing connections stay pinned.
`weight null` restores the omitted default `1`. The policy is fixed, but weights
may change in [timeline blocks](/docs/language/timeline) or be assigned to added
[backends](/docs/language/backends).

Select an algorithm that uses positive weight magnitudes, such as
[Weighted Round Robin](/docs/language/weighted-round-robin), to distribute new
connections proportionally. [Weighted Least Connections](/docs/language/weighted-least-connections)
balances the current mapping counts relative to these weights. [Round Robin](/docs/language/round-robin) and
[Random](/docs/language/random-routing) treat positive weights alike.
For a score that also includes the incoming connection, use
[Shortest Expected Delay](/docs/language/shortest-expected-delay).
[Never Queue](/docs/language/never-queue) uses that weighted score only when no
eligible backend has zero mappings.
The [algorithm guide](/docs/language/algorithms) explains each selection rule.

## Read base proposed and applied weights

The declared input stays visible, including `1 (default)` versus explicit `weight 1`.
Base is the starting value; proposed is the controller request; applied is the
value used after health and drain checks. The [control-plane guide](/docs/language/control-plane#read-the-three-weights)
shows an example. Planned topology shows nominal starting values. Live topology
and Results retain the observed stages, including in JSON and XLSX exports.

## Native JSON and complete states

The native JSON fields are `fixed.baseWeights.policy` and each state's
`resources.backends[index].weight`. Set `fixed.baseWeights` to
`{"policy":"manual"}`; one backend object can include `"weight": 0.25`.
These are field fragments, not complete scenarios.

JSON states are complete: omitting a backend's weight in a later JSON state
resolves it to default `1`. Language `at` blocks carry unchanged settings
forward; use `set backend api-0 weight null` when you want to reset that setting.

## Example files and automatic base weights

The complete [manual weights](https://github.com/pawelos231/BalancerGo/blob/main/examples/weights/manual-weights.lb)
and [timeline weight changes](https://github.com/pawelos231/BalancerGo/blob/main/examples/weights/timeline-manual-weights.lb)
examples each run for 180 virtual seconds. Their runnable JSON files live beside
the sources under `examples/weights/`.
The [weighted round robin example](https://github.com/pawelos231/BalancerGo/blob/main/examples/weights/weighted-round-robin-manual.lb) adds proportional selection:
twelve clients create `3`, `9` and `0` mappings with weights `0.25`, `0.75` and `0`.

[Keepalived's IPVS configuration](https://www.keepalived.org/documentation/keepalived-conf/)
also accepts weights for individual backends, using integer values. Our `[0,1]`
contract is a simulator choice, rather than a copy of that configuration format.
This manual policy supplies values unchanged; it does not infer capacity from
CPU or links. [Automatic base weights](/docs/language/capacity-weights) select a separate
resource-based simulator heuristic; Apply asks for confirmation before ignoring
explicit backend weights.
