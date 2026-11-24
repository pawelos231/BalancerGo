# Backend weights and weighted round robin

These examples are available in the frontend Scenario library. Each `.lb` file
matches its library source, and the compiler produces the neighboring `.json`
file exactly. All scenarios run for 180 virtual seconds without pacing (`speed 0`).
Set a positive speed manually for slower observation.

- `manual-weights`: omitted `1`, explicit `1`, fractional `0.25` and explicit
  zero across four backends. Eight clients send 256 MB each over 2 MB/s links.
- `timeline-manual-weights`: clients arrive every 10 seconds. At 30 seconds the
  only eligible backend changes; at 90 seconds the first backend returns to
  default `1` and the second gets `0.25`. Existing connections stay pinned.
- `weighted-round-robin-manual`: smooth weighted round robin with fractional
  relative weights `0.25`, `0.75` and `0`. Twelve staggered clients create
  `3`, `9` and `0` new TCP mappings.
- `weighted-round-robin-capacity`: `base-weights auto` estimates weights `1/3`
  and `1` from one and three CPU cores at the same processing cost. Smooth
  weighted round robin gives twelve staggered clients a `3:9` mapping split.

Round-robin and random selectors ignore positive weight magnitudes.
They still exclude zero-weight backends from new mappings, so these examples
use round robin to test admission and configuration changes. The two weighted
round-robin examples use the magnitudes for proportional **new mappings**.
Their ratio does not guarantee equal throughput per connection or a byte ratio.
See the [weighted round-robin contract](../../docs/weighted-round-robin.md).

Run a native example from `simulator/`:

```sh
go run . -scenario ../examples/weights/manual-weights.json
go run . -scenario ../examples/weights/weighted-round-robin-manual.json
```

The CLI receives JSON; it does not compile `.lb` source.
