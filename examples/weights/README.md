# Manual backend weights

These examples are available in the frontend Scenario library. Each `.lb` file
matches its library source, and the compiler produces the neighboring `.json`
file exactly. Both scenarios run for 180 virtual seconds at speed 1.

- `manual-weights`: omitted `1`, explicit `1`, fractional `0.25` and explicit
  zero across four backends. Eight clients send 256 MB each over 2 MB/s links.
- `timeline-manual-weights`: clients arrive every 10 seconds. At 30 seconds the
  only eligible backend changes; at 90 seconds the first backend returns to
  default `1` and the second gets `0.25`. Existing connections stay pinned.

The current round-robin and random selectors ignore positive weight magnitudes.
They still exclude zero-weight backends from new mappings, so these examples
test admission and configuration changes rather than proportional traffic.

Run a native example from `simulator/`:

```sh
go run . -scenario ../examples/weights/manual-weights.json
```

The CLI receives JSON; it does not compile `.lb` source.
