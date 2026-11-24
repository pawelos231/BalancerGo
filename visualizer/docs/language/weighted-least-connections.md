# Weighted Least Connections

## Summary

Give the next connection to the backend with the fewest LB mappings relative to its weight.

## On this page

- [Select Weighted Least Connections](#select-weighted-least-connections)
- [Verified example](#verified-example)
- [Capacity example](#capacity-example)
- [How weights change the choice](#how-weights-change-the-choice)

## Select Weighted Least Connections

Set `algo wlc` inside the load balancer:

```lb-fragment context=balancer
algo wlc
```

## Verified example

Twelve clients each send 10 kB. A has weight 0.25 and B has weight 0.75.
B can hold three times as many mappings at the same relative load: A gets three
connections and 30 kB; B gets nine connections and 90 kB.

## Capacity example

Here 64 clients share five backends with 1, 2, 3, 4 and 6 CPU cores. Each packet
costs 100 µs; links are fast enough for CPU to set the capacity estimate.
`base-weights auto` calculates all weights from those resources, with no manual
weight declarations. WLC compares each current mapping count with its applied weight.

The topology and tables show the measured split. A finite number of connections
need not follow the weight ratios exactly. Read about
[capacity weights](/docs/language/capacity-weights) for the calculation.

## How weights change the choice

Compare `mapping count / effective weight`; choose the smaller result.
For example, A with two mappings and weight 0.5 scores 4; B with three mappings
and weight 1 scores 3, so the next connection goes to B.
Ties use backend registration order, even when both counts are zero.

Counts include unfinished handshakes and mappings waiting for cleanup, as in
[Least Connections](/docs/language/least-connections#what-the-counter-means).
Existing connections keep their backend. Effective zero excludes new assignments.

Choose [manual weights](/docs/language/manual-weights) or
[capacity weights](/docs/language/capacity-weights). The ratio measures mappings
relative to a configured weight, not actual CPU utilization or byte throughput.
