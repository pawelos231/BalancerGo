# Round Robin

## Summary

Round Robin gives each eligible backend a turn in order, like taking turns around a table.

## On this page

- [Select Round Robin](#select-round-robin)
- [Verified example](#verified-example)
- [Weights](#weights)

## Select Round Robin

Set `algo rr` inside the load balancer, or omit `algo` to use this default:

```lb-fragment context=balancer
algo rr
```

## Verified example

Twelve clients each send 10 kB. The LB alternates between A and B, so each
backend gets six connections and 60 kB.

## Weights

A's weight of `0.25` and B's weight of `0.75` still give equal turns: Round Robin
treats positive weights alike, while effective zero excludes a backend. This
applies to both [manual weights](/docs/language/manual-weights) and
[capacity weights](/docs/language/capacity-weights); choose
[Weighted Round Robin](/docs/language/weighted-round-robin) for unequal shares.
See the [algorithm overview](/docs/language/algorithms) for shared connection behavior.
