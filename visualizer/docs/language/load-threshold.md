# Load thresholds

## Summary

`load-threshold` reduces a backend's proposed weight after consecutive reports of
high resource pressure, then restores its base weight after consecutive low
reports. Backends send resource reports through the modeled network and shared
CPU queues. Health probes continue independently; a healthy backend can receive
fewer new connections because its CPU or queues are busy.

## On this page

- [Configure the thresholds](#configure-the-thresholds)
- [What counts as load](#what-counts-as-load)
- [How reports change a weight](#how-reports-change-a-weight)
- [Reports and freshness](#reports-and-freshness)
- [Busy CPU example](#busy-cpu-example)
- [Validation and limits](#validation-and-limits)

## Configure the thresholds

This complete example states the default thresholds and report interval. The
thresholds are fractions: `0.8` means 80%. They have no time or percent unit.

```lb
run 30s
control_plane {
    policy load-threshold
    report-interval 1s
    load-threshold {
        high 0.8
        low 0.5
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

| Property | Native field under `fixed.controlPlane.loadThreshold` | Default |
| --- | --- | --- |
| `high` | `high` | `0.8` |
| `low` | `low` | `0.5` |
| `high-samples` | `highSamples` | `3` |
| `low-samples` | `lowSamples` | `3` |
| `reduced-factor` | `reducedFactor` | `0.25` |

Omitted or `null` parameters inherit defaults. Selecting this policy enables the
required resource reports automatically; there is no separate telemetry profile.
The [common settings](/docs/language/control-plane#controller-settings) control
report cadence, decision timing and freshness. Manual or automatic
[base weights](/docs/language/manual-weights) remain a separate choice.

## What counts as load

Each delivered report produces one pressure value: the largest available ratio
in this table, limited to the range `0` through `1`.

| Ratio | Intuitive meaning |
| --- | --- |
| CPU busy core-time / available core-time | How much CPU capacity was occupied during the actual report window. |
| CPU waiting packet-time / waiting capacity-time | How full the CPU waiting queue was, averaged over time. |
| Return-link waiting packets / waiting capacity | How full the backend's return queue was at measurement time. |
| CPU queue rejections / CPU jobs offered | What fraction of offered work the CPU queue rejected during the window. |
| Return-queue rejections / return packets offered | What fraction of offered return packets that queue rejected during the window. |

For example, CPU use `0.9`, average CPU queue occupancy `0.2` and empty return
queue produce pressure `0.9`. Pressure `0.9` is not a 90% packet-loss probability.
If a queue shrinks while work still waits, its ratio can exceed `1`; the policy
caps the pressure at `1`.

An unavailable ratio is skipped, rather than replaced with zero. A zero
denominator makes that ratio unavailable; a valid measurement of zero is still
useful. A zero-capacity CPU waiting queue can reject work, so its rejection
fraction can expose pressure even though normalized occupancy is unavailable.
If no usable ratio exists, the current proposal is retained.

## How reports change a weight

- Pressure **at least `high`** counts as a high report.
- Pressure **at most `low`** counts as a low report.
- A value between the thresholds clears both streaks and keeps the current regime.
- After `high-samples` high reports, proposed becomes **base × reduced-factor**.
- After `low-samples` low reports, proposed returns to **base**.

For base `0.8` and factor `0.25`, the reduced proposal is `0.2`. Availability and
drain still determine the final [applied weight](/docs/language/control-plane#read-the-three-weights).
The gap between high and low avoids switching weights on every small fluctuation.

A report sequence counts once per backend lifetime. Repeated decisions on the
same cached report do not advance a streak. Periodic decisions may skip
intermediate reports; they do not replay an unseen history. Missing or stale
reports do not advance metric streaks or consume a sample. Numeric base-value
changes and backend replacement still reset the policy's configuration state,
even without fresh measurements; an already consumed report is not replayed.
Metadata-only changes with the same base value retain the proposal.

## Reports and freshness

`report-interval` requests collection in virtual time. Collection costs one
ordinary job on the backend's shared packet CPU. Its completion freezes the
measurement, and a **256-byte report**, including modeled control headers,
travels through the backend return link and shared LB ingress. Receipt and the
controller decision use the LB CPU. These jobs compete with TCP and probes.
Busy collection ticks are coalesced, so one backend does not build an unbounded
backlog of report jobs.

The window ends at collection completion, not its nominal timer tick. CPU and
CPU queue ratios cover that actual window; return queue depth is a point sample.
Reports can be delayed or lost. Freshness is measured from **measurement time**,
not arrival time: a newly delivered old report remains old. Set the freshness
window with expected collection and network delays in mind. UI snapshot cadence
does not change these measurements.

## Busy CPU example

Load **Load thresholds: a busy healthy backend** from the **Control plane**
library category. It creates 1,000 transfers over 30 virtual seconds, one every
20 ms, with 64 KB per client. Both backends start at base `1` and use fast links.
From 5 s to 15 s, `api-1` needs 1 ms of CPU per packet instead of 5 microseconds.
Resource reports run every 500 ms. This example uses `high 0.8`, `low 0.2`,
three reports per streak and factor `0.25`.

The lower boundary is deliberately below the default `0.5`: steering work away
reduces the slow backend's pressure to roughly `0.48`. A low boundary of `0.5`
would legitimately restore its weight while its CPU was still slow, producing
repeated switching. The wider gap keeps this example focused on the recovery.

The verified run observes these checkpoints:

| Checkpoint or interval | Proposed A / B | New mappings A / B |
| --- | --- | --- |
| Initial 0–4 s | `1 / 1` | `100 / 100` |
| At 7 s, after high load reports | `1 / 0.25` | `240 / 60` during 8–14 s |
| At 17 s, after low load reports | `1 / 1` | `50 / 50` during 18–20 s |

Both backends remain observed healthy with no probe timeouts. All 1,000 transfers
complete, with 650 assigned to A and 350 to B overall. Delivered pressure for B
is `1` at 7 s, about `0.48` at 12 s, then about `0.0024` at 17 s. The middle
value sits between the thresholds and retains the reduced regime.

The preset runs unpaced (`speed 0`). Set `speed 1` to observe intermediate
weight changes in live topology. Planned topology shows the declared CPU change;
live topology and Results show the measured response. Existing mappings remain
pinned; only later connection assignments follow a changed weight.

The [canonical source](https://github.com/pawelos231/BalancerGo/blob/main/examples/control-plane/control-load-threshold.lb)
and [native JSON](https://github.com/pawelos231/BalancerGo/blob/main/examples/control-plane/control-load-threshold.json)
match the editable library source. Simulator tests verify the CPU bottleneck,
weight reduction and recovery without relying on a health exclusion.

## Validation and limits

Both thresholds must be finite fractions with **`0 <= low < high <= 1`**.
Sample counts range from `1` through `1,000,000`; the reduced factor is a finite
fraction from `0` through `1`. A non-null `load-threshold` block requires selecting
this policy. Every timeline state must use `wrr`, `wlc`, `sed` or `nq`.

This configuration has no gap between its thresholds and is rejected:

```lb-invalid error="high must exceed low"
run 30s
control_plane {
    policy load-threshold
    load-threshold {
        high 0.8
        low 0.8
    }
}
balancer lb {
    algo wrr
}
```

Load pressure does not describe every network bottleneck. Reports cannot see
the LB-owned outgoing forwarding queues, and reported byte/loss deltas are
diagnostics rather than automatic link-utilization estimates. Return queue depth
is only a point sample. [Latency thresholds](/docs/language/latency-threshold)
observe the whole probe path and can react differently. These are configurable
model rules, not a calibrated production profile.

This policy redistributes new mappings; it does not move active streams or
throttle global offered traffic. Reducing every backend by the same factor
leaves their relative shares unchanged. Controller reports and decisions also
consume resources, so reporting more frequently has a cost.
