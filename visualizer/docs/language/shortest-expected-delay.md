# Shortest Expected Delay

## Summary

Compare `(mapping count + 1) / effective weight` and choose the smallest score.
The extra one includes the new connection in the choice.

## On this page

- [Select Shortest Expected Delay](#select-shortest-expected-delay)
- [Verified example](#verified-example)
- [Capacity example](#capacity-example)
- [Why include the next connection](#why-include-the-next-connection)

## Select Shortest Expected Delay

Set `algo sed` inside the load balancer:

```lb-fragment context=balancer
algo sed
```

## Verified example

Twelve clients each send 10 kB. With weights 0.25 and 0.75, the score sends three
connections and 30 kB to A, and nine connections and 90 kB to B.

## Capacity example

Here 64 clients share five backends with 1, 2, 3, 4 and 6 CPU cores. Each packet
costs 100 µs; fast links leave CPU as the limit in the capacity estimate.
`base-weights auto` derives the weights automatically. No backend supplies a manual
weight. SED then uses `(mapping count + 1) / applied weight` for each choice.

The tables separate the estimated capacity from the traffic actually sent.
See [capacity weights](/docs/language/capacity-weights) for the calculation.

## Why include the next connection

A has no mappings and weight 0.25: its score is `(0 + 1) / 0.25 = 4`.
B has one mapping and weight 1: its score is `(1 + 1) / 1 = 2`, so B wins.
[Weighted Least Connections](/docs/language/weighted-least-connections) would
choose the empty A because it does not add the next connection to its score.

This is a relative-load heuristic, not measured CPU, application or network delay.
Use [manual weights](/docs/language/manual-weights) or
[capacity weights](/docs/language/capacity-weights) to describe relative capacity.
The score has no unit of milliseconds and does not predict future transfer sizes.

Half-open and retained closing mappings count too. Ties keep backend registration
order; zero-weight and full backends cannot receive new mappings. Existing
connections keep their backend, including after weights or the algorithm change.
