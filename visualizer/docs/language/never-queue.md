# Never Queue

## Summary

Give the next connection to a backend with no LB mappings. If every eligible
backend already has one, use Shortest Expected Delay instead.

## On this page

- [Select Never Queue](#select-never-queue)
- [Verified example](#verified-example)
- [Capacity example](#capacity-example)
- [What idle means here](#what-idle-means-here)

## Select Never Queue

Set `algo nq` inside the load balancer:

```lb-fragment context=balancer
algo nq
```

## Verified example

Twelve clients each send 10 kB. A and B each receive a first connection; later
choices use the SED score. With weights 0.25 and 0.75, A finishes with three
connections and 30 kB, and B with nine connections and 90 kB.

## Capacity example

Here 64 clients share five backends with 1, 2, 3, 4 and 6 CPU cores. Each packet
costs 100 µs; fast links leave CPU as the limit in the capacity estimate.
`base-weights auto` derives the weights without any manual declarations.

The first five connections fill the idle backends in registration order. Later
choices use SED with the computed weights. The topology and tables show that result;
the name still does not promise empty CPU or link queues. See
[capacity weights](/docs/language/capacity-weights) for the calculation.

## What idle means here

Idle means zero mappings known to the LB, not zero CPU usage. If A has no mappings
and weight 0.25, it wins over busy B even when B has weight 1. When several
backends have no mappings, registration order decides, regardless of positive
weight sizes.

When all eligible backends have mappings, compare `(mapping count + 1) / weight`
using [Shortest Expected Delay](/docs/language/shortest-expected-delay).
The [manual](/docs/language/manual-weights) or [capacity](/docs/language/capacity-weights)
weight then affects the choice. Zero-weight and full backends stay excluded.

Despite its name, Never Queue does not guarantee empty CPU or network queues.
It is an L4 mapping heuristic. Half-open and retained closing mappings count;
existing connections always keep their assigned backend.
