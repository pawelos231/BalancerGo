# Load feedback

## Summary

`load-feedback` gradually corrects proposed weights from delivered backend
resource reports. Pressure above the configured target reduces the proposal;
pressure below it lets the proposal recover toward base. Unlike a threshold
policy, it does not switch between just two weight levels.

## On this page

- [Configure feedback](#configure-feedback)
- [How a report changes the proposal](#how-a-report-changes-the-proposal)
- [Reports, freshness and resets](#reports-freshness-and-resets)
- [Busy CPU example](#busy-cpu-example)
- [Validation and limits](#validation-and-limits)

## Configure feedback

This complete example states the defaults. All three policy parameters are
unitless fractions: target pressure `0.7` means 70%.

```lb
run 30s
control_plane {
    policy load-feedback
    report-interval 1s
    load-feedback {
        target-pressure 0.7
        smoothing 0.2
        minimum-factor 0.1
    }
}
balancer lb {
    algo wrr
}
backend api-0 {}
backend api-1 {}
```

| Property | Native field under `fixed.controlPlane.loadFeedback` | Default | Meaning |
| --- | --- | --- | --- |
| `target-pressure` | `targetPressure` | `0.7` | Pressure level used to correct the current proposal. |
| `smoothing` | `smoothing` | `0.2` | Fraction of the remaining correction applied per fresh report. |
| `minimum-factor` | `minimumFactor` | `0.1` | Lowest desired fraction of the base weight. |

Omitted or `null` parameters inherit defaults; the nested block can be omitted.
The selected policy enables resource reports automatically. Base weights from
`manual` or `auto` remain a separate input, and every state must use `wrr`, `wlc`,
`sed` or `nq` so positive weight magnitudes influence new assignments.

## How a report changes the proposal

Pressure is the largest available CPU utilization, time-weighted CPU queue,
point return queue or queue-rejection fraction, capped at `1`. See
[what counts as load](/docs/language/load-threshold#what-counts-as-load) for the
ratios and unavailable measurements.

For positive pressure:

1. Start with the current accepted **proposed** weight. If it is zero while base
   is positive, use base as the starting value for the correction.
2. Calculate `desired = starting value × target-pressure / pressure`, limited to
   `[base × minimum-factor, base]`.
3. Set `next proposed = current proposed + smoothing × (desired − current proposed)`.

With base `1`, current proposal `1`, target `0.7` and pressure `1`, desired is
`0.7`. Smoothing `0.2` changes the proposal to `0.94`. Another fresh report with
the same pressure corrects from `0.94`, producing desired `0.658` and next
proposal `0.8836`. This is an incremental load correction;
[latency feedback](/docs/language/latency-feedback) instead calculates its desired
fraction from base and a reference RTT.

Measured zero pressure gives desired equal to base. A zero proposal can therefore
recover: with base `1` and smoothing `0.2`, its next proposal is `0.2`.
Unavailable pressure is not measured zero and makes no metric step. The minimum
factor bounds the desired value, not the health/drain mask; applied weight can
still be zero. A recovering proposal with smoothing below `1` can approach base
over many reports without exactly reaching it during a finite run.

## Reports, freshness and resets

The policy uses the same [resource-report path](/docs/language/load-threshold#reports-and-freshness)
as load thresholds. Collection uses backend CPU; a 256-byte report traverses
its return link and shared LB ingress. Receipt and controller decisions use LB
CPU. Reports share resources with TCP and health probes, and can wait or be lost.
`report-interval` sets collection cadence in virtual time; UI snapshots do not.

Each delivered report sequence is used once per backend lifetime. Repeated
decisions on one cached report do not repeat a correction. Periodic decisions
may coalesce reports rather than replay their history. Freshness uses measurement
time, so delayed delivery does not make an old measurement fresh.

Missing or stale reports retain the current proposal and do not advance metric
state. Numeric base-value edits and backend replacement still reset configuration
state even without fresh reports. Already consumed samples are not replayed;
metadata-only edits with an unchanged base preserve the proposal. Health and
administrative drain always apply independently.

## Busy CPU example

Load **Load feedback: gradual CPU steering** from the **Control plane** library
category. It creates 1,000 transfers over 30 virtual seconds, one every 20 ms,
with 64 KB per client. Both backends start at base `1`. From 5 s to 15 s,
`api-1` needs 1 ms of CPU per packet instead of 5 microseconds. Resource reports
run every 500 ms; feedback uses target `0.7`, smoothing `0.2` and minimum factor
`0.1`.

The verified run keeps both backends physically available and observed healthy,
with no probe timeouts. Backend A stays at proposed `1`; B changes gradually:

| Virtual checkpoint | B proposed weight | Delivered pressure for B |
| --- | --- | --- |
| 4 s | `1` | Before the CPU slowdown. |
| 6 s | about `0.947` | about `0.95` |
| 8 s | about `0.740` | `1` |
| 12 s | about `0.468` | about `0.80` |
| 14 s | about `0.438` | about `0.77` |
| 18 s | about `0.808` | about `0.0048` after CPU recovery. |
| 30 s | about `0.999` | Recovery has approached base without exactly reaching it. |

All 1,000 transfers complete, assigned 582 to A and 418 to B overall. New
mappings during 8–14 s split `197 / 103`; during 18–20 s they split `53 / 47`.
The pressure measurements move toward the target while steering changes load,
but discrete arrivals and delayed windows do not guarantee an exact `0.7`.

The preset runs unpaced (`speed 0`). Set `speed 1` to watch intermediate proposals
in live topology. Planned topology shows the declared CPU change; live topology
and Results show the delivered-load response. Existing mappings stay pinned.

The [canonical source](https://github.com/pawelos231/BalancerGo/blob/main/examples/control-plane/control-load-feedback.lb)
and [native JSON](https://github.com/pawelos231/BalancerGo/blob/main/examples/control-plane/control-load-feedback.json)
match the library source. Simulator tests verify gradual steering and recovery
through delivered reports rather than hidden backend state.

## Validation and limits

Target pressure and smoothing must be finite, greater than `0` and at most `1`.
The minimum factor must be finite and between `0` and `1`. Only the selected
policy's non-null parameter block is accepted. Every timeline state must retain
a weight-aware routing algorithm.

Zero target pressure is rejected:

```lb-invalid error="loadFeedback.targetPressure"
run 30s
control_plane {
    policy load-feedback
    load-feedback {
        target-pressure 0
    }
}
balancer lb {
    algo wrr
}
```

The target expresses desired spare capacity, not a throughput or latency
guarantee. Old flows stay pinned, reports arrive late and queues may stay busy
after a weight changes. The controller cannot enforce the target if all
backends lack capacity: reducing every backend by the same factor leaves their
relative shares unchanged and does not throttle offered traffic.

The report score cannot see every network bottleneck, including LB-owned
outgoing forwarding queues. These configurable model rules are not a calibrated
production profile. Faster reporting and larger smoothing steps can react sooner
but also increase work and oscillation when observations lag behind changes.
