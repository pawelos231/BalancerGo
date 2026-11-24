# Smooth weighted round robin

Select `algo wrr` in the scenario language or `"weightedRoundRobin"` as the
state's `resources.loadBalancer.algorithm` in native JSON. The CLI also accepts
`-algorithm weightedRoundRobin`. The selector uses effective backend weights
from the run's `manual` or `auto` base-weight source for **new TCP mappings**.

## Selection rule

The simulator implements smooth weighted round robin. Each eligible backend
starts with zero credit. For every new mapping:

1. Add each eligible backend's effective weight to its credit.
2. Choose the backend with the largest credit; ties keep stable candidate order.
3. Subtract the sum of eligible weights from the selected backend's credit.

Weights are relative floating-point values in `[0,1]`. They need not sum to one;
`0.25:0.75` and `1/3:1` both describe a `1:3` ratio. The scheduler uses fractional
weights directly, without expanding them into integer slots or consuming RNG.
With stable eligibility, weights and mapping order, repeated runs make the same
choices regardless of seed. Equal positive weights produce a round-robin cycle.

For candidate order `api-0`, `api-1` and weights `0.25`, `0.75`, the first four
new mappings select `api-1`, `api-0`, `api-1`, `api-1`. Twelve mappings give counts
`3` and `9`. This measures connection assignments. Connection sizes, lifetimes,
TCP, links, queues and CPU can all change the observed byte and throughput ratios.

The credit update follows the smooth scheme visible in
[NGINX's round-robin upstream selector](https://github.com/nginx/nginx/blob/master/src/http/ngx_http_upstream_round_robin.c).
Our fractional `[0,1]` weights, eligibility rules and capacity formula are
simulator choices; this is not an integer-weight replica of IPVS or NGINX.

## Eligibility and changes

Normal eligibility checks still apply: observed health, administrative drain,
effective weight and the new-mapping limit. A zero effective weight receives no
new mappings. An empty eligible pool fails assignment without falling back to
equal weights. Ordinary `roundRobin` and `random` also exclude effective zero,
but ignore the magnitudes of positive weights.

Existing mappings remain pinned: later packets, retransmissions and returns use
their assigned backend without taking another weighted turn. A timeline edit to
weights, resources or the algorithm changes only future mapping decisions.
Capacity weights replace manual declarations, including explicit zero; use drain
to block new mappings independently of the weight policy.

The selector starts a fresh credit cycle when eligible backend identities, order
or effective weights change, including when a backend reaches its mapping limit.
Unrelated changes preserve credit if the eligible set and weights stay identical.
Switching away from WRR and back creates a new selector and a fresh cycle.
Frequent eligibility changes therefore do not promise one global fixed ratio.

## Runnable examples

Both examples appear in the Scenario library, run for 180 virtual seconds at
speed 1, and have canonical `.lb` sources whose compiler output exactly matches
the neighboring native JSON files.

| Library title | Effective weights | New mappings for twelve clients | Files |
| --- | --- | --- | --- |
| Weighted round robin: fractional manual weights | `0.25`, `0.75`, `0` | `3`, `9`, `0` | [Source](../examples/weights/weighted-round-robin-manual.lb), [JSON](../examples/weights/weighted-round-robin-manual.json) |
| Weighted round robin: CPU capacity weights | `1/3`, `1` from one and three cores at 100 us/packet | `3`, `9` | [Source](../examples/weights/weighted-round-robin-capacity.lb), [JSON](../examples/weights/weighted-round-robin-capacity.json) |

Run native JSON from `simulator/`:

```sh
go run . -scenario ../examples/weights/weighted-round-robin-manual.json
go run . -scenario ../examples/weights/weighted-round-robin-capacity.json
```

The CLI reads JSON. Compile `.lb` source in the frontend before exporting it for
native execution. See [capacity weights](capacity-weights.md) for the resource
estimate and [manual examples](../examples/weights/README.md) for zero-weight and
timeline controls.
