# Random

## Summary

Random gives every eligible backend the same chance for each new connection, so short runs can split unevenly.

## On this page

- [Select Random](#select-random)
- [Verified example](#verified-example)
- [Weights](#weights)

## Select Random

Set `algo ran` inside the load balancer:

```lb-fragment context=balancer
algo ran
```

## Verified example

Twelve clients each send 10 kB. With seed `42`, A gets four connections and
40 kB; B gets eight connections and 80 kB. Each had the same chance on every draw.

## Weights

A's weight of `0.25` and B's weight of `0.75` do not change those equal chances:
Random treats positive weights alike, while effective zero excludes a backend.
This applies to both [manual weights](/docs/language/manual-weights) and
[capacity weights](/docs/language/capacity-weights). Repeat the unchanged example
with seed `42` to reproduce this split; see the
[algorithm overview](/docs/language/algorithms) for shared connection behavior.
