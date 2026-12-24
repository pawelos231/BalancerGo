# Latency feedback

## Summary

`latency-feedback` gradually adjusts proposed weights from delivered dedicated latency-probe
response times. Each fresh result gives a desired fraction of the backend's base
weight; the proposal moves partway toward it. It uses probes without extra
resource reports. Healthy backends can receive different shares of new mappings.

## On this page

- [Configure feedback](#configure-feedback)
- [How a probe changes the proposal](#how-a-probe-changes-the-proposal)
- [Timing and missing data](#timing-and-missing-data)
- [Slower path example](#slower-path-example)
- [Validation and interpretation](#validation-and-interpretation)

## Configure feedback

This complete example states the defaults. The reference is a time; smoothing
and minimum factor are unitless fractions.

```lb
run 30s
control_plane {
    policy latency-feedback
    report-interval 1s
    latency-feedback {
        reference 20ms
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

| Property | Native field under `fixed.controlPlane.latencyFeedback` | Default | Meaning |
| --- | --- | --- | --- |
| `reference` | `referenceNanoseconds` | `20ms` | RTT used to calculate the desired fraction. |
| `smoothing` | `smoothing` | `0.2` | Fraction of the remaining difference covered per fresh result. |
| `minimum-factor` | `minimumFactor` | `0.1` | Lowest desired fraction of the base weight. |

Omitted or `null` parameters inherit defaults; the nested block can be omitted.
Manual and automatic [base weights](/docs/language/control-plane#read-the-three-weights)
are independent of feedback. Choose `wrr`, `wlc`, `sed` or `nq` so the proposal's
positive magnitude influences routing.

## How a probe changes the proposal

For a successful probe with a positive RTT:

1. Calculate `factor = reference / RTT`, limited to `[minimum-factor, 1]`.
2. Calculate `desired = base × factor`.
3. Set `next proposed = current proposed + smoothing × (desired − current proposed)`.

For base `1`, reference `10ms` and RTT `50ms`, the desired weight is `0.2`.
With smoothing `0.2`, successive results move the proposal:

| Fresh result | Current proposal | Next proposal |
| --- | --- | --- |
| First slow reply | `1` | `0.84` |
| Second slow reply | `0.84` | `0.712` |
| Third slow reply | `0.712` | `0.6096` |

A stable 50 ms path approaches `0.2`; it does not repeatedly multiply the
current weight by `0.2`. The reference is a scoring baseline, not a promise that
the controller can make the path reach that RTT. Propagation delay can be
unavoidable.

An RTT at or below the reference, including a valid zero RTT, gives desired
weight equal to base. A timeout gives desired **base × minimum-factor**. Both
changes still use smoothing. After recovery, smoothing below `1` generally
approaches base over several samples instead of immediately reaching it.
Health and drain can independently make [applied weight](/docs/language/control-plane#read-the-three-weights)
zero; the minimum factor does not override those restrictions.

## Timing and missing data

Probe RTT includes shared CPU waits, network queues, transmission, travel and
response processing. The controller uses delivered results, rather than reading
hidden backend state. Each new probe result is consumed once, using result
counters to distinguish it; repeated decisions on the same cached sample do not
take more smoothing steps.

Missing or stale measurements keep the proposal and do not advance metric state.
Changing a numeric base value or replacing a backend still resets configuration
state even without fresh data. Already consumed results are not replayed.
Metadata-only edits with the same base value preserve the proposal.

`report-interval` sets the nominal virtual cadence for dedicated latency attempts;
their timeout is fixed at `1s`. Each backend has at most one pending attempt,
and ticks while it is pending are skipped. Late replies still use physical
resources but cannot change a finished result. `health_checks` configures a
separate stream that controls availability. This latency policy requests no
resource-report traffic. With default event-driven
decisions, delivered results request shared LB CPU work. Periodic decisions may
coalesce results; they do not replay intermediate samples. See the
[common controller settings](/docs/language/control-plane#controller-settings)
for freshness, CPU cost and the experimental real decision clock.

## Slower path example

Load **Latency feedback: gradual path steering** from the **Control plane**
library category. It creates 300 transfers over 30 virtual seconds, one every
100 ms, with 64 KB per client. Both backends start at base `1`, with fast links
and a 5 microsecond packet CPU cost. From 5 s to 15 s, `api-1` has 25 ms travel
time in both directions instead of 1 ms.

The example uses reference `10ms`, smoothing `0.2` and minimum factor `0.1`.
Dedicated latency attempts run every second with their fixed 1 s timeout.
Separate health probes run every second with a 500 ms timeout. The backend can remain healthy
while feedback gradually reduces its proposed share, then increases it after
the path recovers. Existing mappings remain pinned.

Both backends remain physically available. Backend A's fast path requests base
weight, while B's roughly 50 ms RTT requests a factor near `0.2`. Successive
fresh latency results move B's proposal toward that score. After recovery, the
desired factor returns to `1` and smoothing raises its proposal gradually.
Shared CPU and link queues determine the exact delivery and decision times.

The preset runs unpaced (`speed 0`). Set `speed 1` to watch intermediate proposals
in live topology. Planned topology shows the declared path changes, while live
topology and Results show the resulting weight stages.

The [canonical source](https://github.com/pawelos231/BalancerGo/blob/main/examples/control-plane/control-latency-feedback.lb)
and [native JSON](https://github.com/pawelos231/BalancerGo/blob/main/examples/control-plane/control-latency-feedback.json)
match the library source. Simulator tests verify gradual decline and recovery
using network-delivered probes, without enabling resource reports.

## Validation and interpretation

The reference must be positive. Smoothing must be finite, greater than `0` and at
most `1`; the minimum factor must be finite and between `0` and `1`.
Only the selected policy's non-null parameter block is accepted. Every timeline
state must retain a weight-aware routing algorithm.

Zero smoothing would never react and is rejected:

```lb-invalid error="latencyFeedback.smoothing"
run 30s
control_plane {
    policy latency-feedback
    latency-feedback {
        smoothing 0
    }
}
balancer lb {
    algo wrr
}
```

This model redistributes new mappings; it does not move active streams or enforce
a global sending rate. Applying the same relative factor to every backend keeps
their relative shares unchanged. A slow probe can reflect the path or shared LB
resources as well as backend work, so feedback does not identify the cause by
itself. These settings are model choices, not a calibrated production profile.
