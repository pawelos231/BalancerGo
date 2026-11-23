# Load balancing algorithms

## Summary

An algorithm decides which backend receives each new connection.

## On this page

- [Choose an algorithm](#choose-an-algorithm)
- [What a turn assigns](#what-a-turn-assigns)
- [Choose a weight policy](#choose-a-weight-policy)

## Choose an algorithm

Set `algo` inside the `balancer` block; Round Robin is the default:

```lb-fragment context=balancer
algo rr
```

| Setting | Algorithm | Intuition |
| --- | --- | --- |
| `algo rr` | [Round Robin](/docs/language/round-robin) | Give each backend a turn in order. |
| `algo wrr` | [Weighted Round Robin](/docs/language/weighted-round-robin) | Give more turns to backends with larger weights. |
| `algo ran` | [Random](/docs/language/random-routing) | Give every eligible backend an equal chance on each draw. |
| `algo lc` | [Least Connections](/docs/language/least-connections) | Choose the backend with the fewest LB mappings. |
| `algo wlc` | [Weighted Least Connections](/docs/language/weighted-least-connections) | Choose the fewest LB mappings relative to the backend's weight. |
| `algo p2c` | [Power of Two Choices](/docs/language/power-of-two-choices) | Draw two different backends and choose the one with fewer LB mappings. |
| `algo sh` | [Source Hashing](/docs/language/source-hashing) | Keep the same source IP on the same backend while the pool stays unchanged. |
| `algo fh` | [Flow Hashing](/docs/language/flow-hashing) | Choose from the connection's source, destination, ports and protocol. |
| `algo ch` | [Consistent Hashing](/docs/language/consistent-hashing) | Place flow keys on a ring to limit new assignments moving when the pool changes. |
| `algo maglev` | [Maglev](/docs/language/maglev) | Hash a flow key into a prebuilt backend table. |
| `algo sed` | [Shortest Expected Delay](/docs/language/shortest-expected-delay) | Compare mapping counts plus the next connection against each backend's weight. |
| `algo nq` | [Never Queue](/docs/language/never-queue) | Prefer a backend with no LB mappings; otherwise use SED. |

Each chapter compares the same twelve-client simulation using a topology diagram
and measured link traffic.

WRR, WLC, SED and NQ also include a second example: 64 clients, five different CPU
configurations and weights calculated by `capacity`. NQ uses those weights after
its idle-first choices. The other algorithms ignore positive weight sizes, so
their chapters keep the shared example.

In this stable capacity example, all four finish with 4, 8, 12, 16 and 24
connections. Their selection order and behavior under changing conditions can differ.

For a shared experiment with unequal CPU resources and changing weights, see
[Comparing routing algorithms](/docs/language/routing-comparisons).

**Invalid algorithm:** only `rr`, `wrr`, `lc`, `wlc`, `p2c`, `sh`, `fh`, `ch`, `maglev`, `sed`, `nq` and `ran` are supported.

```lb-invalid context=balancer error="Expected one of: rr, wrr, lc, wlc, p2c, sh, fh, ch, maglev, sed, nq, ran."
algo least-connections
```

## What a turn assigns

A turn assigns a new TCP mapping. The connection's later packets keep using that
backend; algorithm or weight changes affect future mappings. Eligible backends
must be observed healthy, admit new mappings, have positive effective weight and
have room for another mapping. See [backend availability](/docs/language/backend-availability).

Counts describe connections, so different payload sizes can produce different
byte totals even with equal turns. The examples use equal payloads to make the
split easy to see. Random's seed reproduces an unchanged experiment; a short run
can still split unevenly.

## Choose a weight policy

The algorithm chooses a backend; the policy supplies its effective weight.
[Manual weights](/docs/language/manual-weights) use declared values, while
[capacity weights](/docs/language/capacity-weights) estimate them from CPU and
links. All algorithms exclude effective zero. Weighted Round Robin, Weighted
Least Connections and Shortest Expected Delay also use the relative sizes of
positive weights. Never Queue uses those sizes only when every eligible backend
already has a mapping and it falls back to SED.
