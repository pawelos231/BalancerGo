# Weighted Round Robin

## Summary

Weighted Round Robin gives a backend with three times the weight roughly three times as many new connections, while the eligible pool stays stable.

## On this page

- [Select Weighted Round Robin](#select-weighted-round-robin)
- [Verified example](#verified-example)
- [Capacity example](#capacity-example)
- [Weights](#weights)

## Select Weighted Round Robin

Set `algo wrr` inside the load balancer:

```lb-fragment context=balancer
algo wrr
```

## Verified example

Twelve clients each send 10 kB. B has three times A's weight, so B gets nine
connections and 90 kB; A gets three connections and 30 kB.

## Capacity example

Here 64 clients share five backends with 1, 2, 3, 4 and 6 CPU cores. Each packet
costs 100 µs of CPU time; fast links leave CPU as the limit in the capacity estimate.
`base-weights auto` calculates the weights from these resources. No backend declares
a manual weight. The larger estimates receive more turns.

The topology and tables show the simulator's applied weights and measured traffic.
See [capacity weights](/docs/language/capacity-weights) for the calculation.

## Weights

[Manual weights](/docs/language/manual-weights) let you choose the ratio;
[capacity weights](/docs/language/capacity-weights) derive effective weights from
CPU and links. Effective zero excludes a backend, and a changing eligible pool
can change the observed split. See the
[algorithm overview](/docs/language/algorithms) for shared connection behavior.
