# Power of Two Choices

## Summary

Draw two different eligible backends and give the new connection to the one with fewer LB mappings.

## On this page

- [Select Power of Two Choices](#select-power-of-two-choices)
- [Verified example](#verified-example)
- [How the pair is chosen](#how-the-pair-is-chosen)

## Select Power of Two Choices

Set `algo p2c` inside the load balancer:

```lb-fragment context=balancer
algo p2c
```

## Verified example

Twelve clients each send 10 kB. With only two eligible backends, every draw includes
both A and B, so each receives six connections and 60 kB. A tie goes to the first
backend drawn; seed `42` reproduces those choices in this unchanged experiment.

## How the pair is chosen

Each eligible backend has the same chance to enter the pair. Compare only that
pair: if A has four mappings and B has two, B wins even if an unsampled C is empty.
With one eligible backend, use it directly; with none, no new mapping is made.

Positive weight sizes do not influence the draw or comparison; effective zero
excludes a backend. Counts include handshakes and retained closing mappings, as in
[Least Connections](/docs/language/least-connections#what-the-counter-means).
Existing connections keep their backend.

The [larger-pool example](https://github.com/pawelos231/BalancerGo/blob/main/examples/routing/power-of-two-choices-pool.lb)
uses four eligible backends to show pair selection. P2C has its own
seeded random stream; switching away and back resumes it without resetting it.
