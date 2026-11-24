# Latency thresholds

## Summary

`latency-threshold` reduces a backend's proposed weight after consecutive slow
health-probe results, then restores its base weight after consecutive fast
results. It uses the same network probes as health checking, without extra backend
resource reports. A backend can remain healthy while receiving a smaller share
of new connections.

## On this page

- [Configure the thresholds](#configure-the-thresholds)
- [How results change a weight](#how-results-change-a-weight)
- [Slower path example](#slower-path-example)
- [Missing data and configuration changes](#missing-data-and-configuration-changes)
- [Validation and interpretation](#validation-and-interpretation)

## Configure the thresholds

This complete example states the default parameters. Choose a routing algorithm
that uses positive weight magnitudes: `wrr`, `wlc`, `sed` or `nq`.

```lb
run 30s
control_plane {
    policy latency-threshold
    latency-threshold {
        high 50ms
        low 20ms
        high-samples 3
        low-samples 3
        reduced-factor 0.25
    }
}
balancer lb {
    algo wrr
}
backend api-0 {}
backend api-1 {}
```

| Property | Native field under `fixed.controlPlane.latencyThreshold` | Default |
| --- | --- | --- |
| `high` | `highNanoseconds` | `50ms` |
| `low` | `lowNanoseconds` | `20ms` |
| `high-samples` | `highSamples` | `3` |
| `low-samples` | `lowSamples` | `3` |
| `reduced-factor` | `reducedFactor` | `0.25` |

Omitted or `null` parameters inherit defaults. The nested block can be omitted
when selecting the policy. These are model settings, not a calibrated production
profile. See the [common controller settings](/docs/language/control-plane#controller-settings)
for decision timing and measurement freshness.

## How results change a weight

Probe RTT includes waiting for CPU, packet transmission, travel and response
processing. It measures the whole probe path, not just backend computation.

- RTT **at least `high`**, or a probe timeout, counts as a high result.
- RTT **at most `low`** counts as a low result; a measured zero is valid.
- An RTT between the thresholds breaks both streaks and retains the current regime.
- After `high-samples` consecutive high results, proposed becomes **base × reduced-factor**.
- After `low-samples` consecutive low results, proposed returns to **base**.

For example, base `0.8` and factor `0.25` produce proposed `0.2`, not `0.25`.
Observed health and drain can still make the [applied weight](/docs/language/control-plane#read-the-three-weights)
zero. Health checking and weight adjustment are separate decisions.

Each new probe result counts once. A periodic decision reading the same cached
sample does not advance a streak again. With the default event-driven decision
cadence, delivered results request controller work on the shared LB CPU.
Periodic decisions can coalesce intermediate results; they do not recreate
samples that were never consumed. Adjust `health_checks interval` to change
probe sampling frequency. `report-interval` and UI snapshots do not control it.

## Slower path example

Load **Latency thresholds: a slower healthy backend** from the **Control plane**
library category. It creates 300 TCP transfers over 30 virtual seconds, one
every 100 ms, with 64 KB per client. Both backends start with weight `1`, fast
100 MB/s links, 1 ms travel time and a 5 µs packet CPU cost.

From 5 s to 15 s, `api-1` has 25 ms travel time in both directions. Its probe RTT
becomes roughly 50 ms. The scenario uses `high 20ms`, `low 10ms`, three samples
per streak and factor `0.25`. Probes run every second with a 500 ms timeout, so
the slower backend remains healthy while its proposed weight can decrease.

The preset runs unpaced (`speed 0`). Set `speed 1` in its run block to watch the
intermediate changes in live topology.

The verified run observes these checkpoints:

| Checkpoint or interval | Proposed A / B | New mappings A / B |
| --- | --- | --- |
| Initial 0–4 s | `1 / 1` | `20 / 20` |
| At 8 s, after three high results | `1 / 0.25` | `48 / 12` during 8–14 s |
| At 18 s, after three low results | `1 / 1` | `30 / 30` during 18–24 s |

Both backends remain physically available and observed healthy, with no probe
timeouts. All 300 transfers complete; the run assigns 181 clients to A and 119
to B overall. These checkpoints avoid implying that decisions happen exactly
at a rounded second: probe travel, queues and CPU processing precede application.

The [canonical source](https://github.com/pawelos231/BalancerGo/blob/main/examples/control-plane/control-latency-threshold.lb)
and [native JSON](https://github.com/pawelos231/BalancerGo/blob/main/examples/control-plane/control-latency-threshold.json)
match the editable library source. Simulator tests verify the causal change in
weights and the absence of resource-report traffic. Planned topology shows the
declared path change; live topology and Results show the resulting weight changes.
Existing mappings remain pinned.

## Missing data and configuration changes

Missing or stale results retain the current proposal and do not advance a
streak. A sample's identity uses probe result counters, not its timestamp alone.
Two results at the same virtual time must remain distinguishable.

Changing the **numeric base value** resets the regime and streaks to the new
baseline, even while measurements are missing or stale. The already consumed
sample is not replayed as new evidence. Renaming
a backend, changing explanatory metadata or making default `1` explicit leaves
the proposal unchanged when the numeric base stays the same.

The controller uses delivered observations, not hidden physical backend state.
Health and administrative drain restrictions continue to apply independently.

## Validation and interpretation

`high` must exceed `low`, and `low` must be nonnegative. Sample counts range from
`1` to `1,000,000`; the factor is a finite fraction from `0` through `1` without
a percent unit. Factor zero stops new assignments once reduced; probes still run
and can restore the weight. A non-null threshold block requires selecting this
policy. Every timeline state must keep a weight-aware routing algorithm.

This equal-threshold configuration is rejected:

```lb-invalid error="highNanoseconds must exceed lowNanoseconds"
run 30s
control_plane {
    policy latency-threshold
    latency-threshold {
        high 20ms
        low 20ms
    }
}
balancer lb {
    algo wrr
}
```

The policy redistributes **new mappings**; it does not throttle clients or move
active streams. Reducing every backend by the same factor leaves their relative
shares unchanged. Latency can reflect a congested path or shared LB resources,
so this policy does not identify the cause of a slow response by itself.
