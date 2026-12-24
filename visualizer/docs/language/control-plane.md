# Control plane

## Summary

The routing algorithm chooses a backend for a new TCP connection. The control
plane proposes the weights used by that choice. These are separate settings:
`base-weights manual` or `auto` supplies the starting values, while
`control_plane` selects how those values may be adjusted.

Choose `static` to keep base weights, a threshold policy for two-level changes,
or a feedback policy for gradual adjustments from delivered observations.
Health and drain checks still prevent new assignments to excluded backends.

The [static weights example](/docs/language/static-controller#timeline-example)
shows a complete library experiment with edited base weights and drain.

## On this page

- [Start with static weights](#start-with-static-weights)
- [Choose a policy](#choose-a-policy)
- [Read the three weights](#read-the-three-weights)
- [Controller settings](#controller-settings)
- [Decision clocks and CPU](#decision-clocks-and-cpu)
- [Delivered measurements](#delivered-measurements)
- [Validation examples](#validation-examples)
- [Planned topology and saved Results](#planned-topology-and-saved-results)
- [Inspect controller decisions](#inspect-controller-decisions)
- [Read the final E7 comparisons](#read-the-final-e7-comparisons)

## Start with static weights

This complete example uses weighted round robin with a static controller.
The positive weights `0.5` and `1` give the second backend roughly twice as many
new mappings. Existing TCP connections keep their assigned backend.

```lb
run 30s
base-weights manual
control_plane {
    policy static
}
balancer lb {
    algo wrr
}
backend api-0 {
    weight 0.5
}
backend api-1 {
    weight 1
}
clients regular {
    count 12
    payload 64KB
}
```

Omitting `control_plane` selects the same static policy. Selecting `auto` as the
base weight source estimates starting weights from configured resources; it
does not turn on adaptive control. See [manual base weights](/docs/language/manual-weights),
[automatic base weights](/docs/language/capacity-weights) and
[routing algorithms](/docs/language/algorithms).

## Choose a policy

| Policy | Observations | Effect |
| --- | --- | --- |
| [Static weights](/docs/language/static-controller) | No controller measurements; health checks remain active. | Keep the configured base values. |
| [Latency thresholds](/docs/language/latency-threshold) | Delivered results from dedicated latency probes. | Reduce or restore proposed weights after consecutive high or low results. |
| [Load thresholds](/docs/language/load-threshold) | Delivered backend CPU, queue and rejection measurements. | Reduce or restore proposed weights after consecutive high or low load reports. |
| [Latency feedback](/docs/language/latency-feedback) | Delivered results from dedicated latency probes. | Move gradually toward a desired fraction based on a reference RTT. |
| [Load feedback](/docs/language/load-feedback) | Delivered backend CPU, queue and rejection measurements. | Gradually correct the current proposal toward a target pressure. |

Adaptive control requires `wrr`, `wlc`, `sed` or `nq` in every timeline state.
These routing algorithms use weight magnitudes. Static control also works with
the algorithms that treat positive weights alike.

## Read the three weights

| Value | Meaning |
| --- | --- |
| **Base** | Starting weight from manual settings or automatic capacity calculation. Timeline changes can update it. |
| **Proposed** | Weight requested by the controller before availability checks. It starts at the base value. |
| **Applied** | Weight used for new mappings after observed health and administrative drain checks. |

For example, a controller could request `0.4` from a base of `1`. If the backend
is draining, the applied weight is `0`: **base `1` → proposed `0.4` → applied `0`**.
Static proposes the base value; adaptive policies can propose a reduced value.

The declared backend `weight` is separate input metadata. With `auto`, that
declaration may differ from the base weight. It is not a fourth control stage.
Changing the numeric base value on the timeline resets the proposed value to
that new base until another controller decision. Metadata-only changes with an
unchanged base value preserve the proposal. Existing mappings stay pinned.

## Controller settings

All settings are fixed for one run. Omitted or `null` properties inherit their
defaults. Declaring a report interval does not enable unnecessary resource
reports: the selected policy determines which measurements it requires.

```lb-fragment context=top-level
control_plane {
    policy static
    report-interval 1s
    decision-clock virtual
    decision-interval 0s
    freshness-window 5s
}
```

| Language property | Native field under `fixed.controlPlane` | Default | Meaning |
| --- | --- | --- | --- |
| `policy` | `policy` | `static` | Choose the weight-control policy. |
| `report-interval` | `reportIntervalNanoseconds` | `1s` | Nominal virtual cadence for dedicated latency attempts or resource reports, selected by policy. |
| `decision-clock` | `decisionClock` | `virtual` | Use virtual time, or experimental real time, for decision scheduling. |
| `decision-interval` | `decisionIntervalNanoseconds` | `0s` | Zero virtual cadence reacts to fresh delivery; a positive value requests periodic decisions. |
| `freshness-window` | `freshnessWindowNanoseconds` | `5s` | Maximum virtual age of a measurement before it is considered stale. |

The report interval and freshness window must be positive. The decision interval
must be nonnegative, and must be positive when the decision clock is `real`.
These settings are independent of `run snapshots`, which refreshes the UI in
real time.

Latency policies start a dedicated probe attempt after each report interval,
with a fixed `1s` virtual timeout. Each backend has at most one pending latency
attempt; ticks while it is pending are skipped. The deadline starts before LB
CPU admission. A locally rejected request can therefore time out. Queued or
in-flight packets still consume physical resources after timeout; a late or
duplicate reply cannot change the finished result. `health_checks` controls a
separate stream with its own interval, timeout and availability thresholds.

## Decision clocks and CPU

With a positive virtual interval, the first periodic decision is requested after
that interval. Default `static` needs no extra resource reports or per-probe
decision jobs. Explicit periodic decisions use the shared LB CPU; computation
can wait behind packet work. At most one decision job waits, and missed ticks
are coalesced rather than building a backlog. A decision reads the current
configuration when its CPU job completes, then applies the checked proposal
locally in the LB. Changing a weight requires no packet to the backend.

`decision-clock real` is experimental. The engine owner checks real deadlines
between event batches and during playback waits. Actual virtual application
times depend on the machine and execution speed; a seed alone does not make
this mode reproducible. A fast CLI run can finish before its first real interval.
Packet transmission, CPU service and TCP timers still use virtual time.

## Delivered measurements

[Health probes](/docs/language/backend-availability#probe-traffic) and dedicated
latency probes use the same CPU pools and physical links as client traffic.
Their counters and outcomes remain separate: only health checks change observed
health. Resource-based policies
such as [load thresholds](/docs/language/load-threshold) and
[load feedback](/docs/language/load-feedback) also receive backend
reports about CPU, queues, traffic and drops.
Collection and delivery have a cost and may be delayed or lost.

The controller consumes delivered observations, not fresh hidden backend state.
A report records its measurement window and delivery time. Missing or stale
data is distinct from measured zero load; the current proposal is retained
until usable data arrives. Health and drain restrictions apply independently.
Repeated decisions on the same cached sample must not count as new evidence.

`static` requests neither dedicated latency probes nor backend resource reports.
Latency policies enable dedicated probes at `report-interval` without resource
reports. Load policies enable resource collection and transport at that interval
without dedicated latency probes. Health checks run independently in all cases.

## Validation examples

This real clock has no positive decision interval:

```lb-invalid context=top-level error="fixed.controlPlane.decisionIntervalNanoseconds"
control_plane {
    decision-clock real
}
```

Use a positive cadence, such as:

```lb-fragment context=top-level
control_plane {
    decision-clock real
    decision-interval 100ms
}
```

Declare the block once, before all `at` blocks. It cannot appear inside an `at`
block. Unknown policies and parameters are rejected rather than silently ignored.

## Planned topology and saved Results

Planned topology shows starting weights: proposed equals base, and configured
drain makes applied zero. It does not predict observed health or future controller
decisions. A declared physical failure appears separately; the preview does not
predict when health probes will exclude that backend.

Live topology shows the current stages. Weight updates can arrive without a new
topology revision. Results reads the stages from the selected observation and
preserves them in JSON and XLSX exports. Older Results retain their original
`effective` value, labeled **Recorded nominal weight**; that old measurement did
not include today's health and drain restrictions.

## Inspect controller decisions

In live topology, select the load balancer to inspect its controller summary and
recent decision history. Select a backend to focus on its current lifetime.
In saved Results, expand **Control plane** to see the terminal decision history.
The table is loaded into the view when expanded; no chart or per-client log is
required.

Records explain weight changes and important restrictions, including observed
health, drain, missing or stale measurements, base changes and rejected work.
When available, the source measurement, its age and the base/proposed/applied
weights explain why a decision happened. A declared physical failure does not
pretend that a health probe has already discovered it.

The simulator keeps the latest **256 records** in one bounded history. If older
records are replaced, the dropped-record count makes that explicit. Repeated
unchanged decisions and unchanged restrictions do not create a record for every
packet or probe. Summary counters can therefore exceed the number of rows.

Ordinary live publications carry only the compact controller summary. History
travels on demand when inspecting a resource, and in the final publication used
by Results and JSON/XLSX exports. A missing terminal sample or a collection
memory limit can make saved history unavailable; it does not mean that no
decisions occurred. Older saved Results without diagnostics remain readable.

## Read the final E7 comparisons

The [final E7 comparison guide](https://github.com/pawelos231/BalancerGo/blob/main/examples/comparisons/e7-final/README.md)
compares all five controller policies on the same CPU workload and seed. Separate
cases exercise health changes, four backend defense configurations and the usual
simulator-throughput reference. These cases test different tradeoffs; they do not
establish a universally best policy or calibrate the model against a real system.

Read the measurements with these distinctions:

- **ACK goodput, bytes per virtual second:** payload confirmed by clients divided
  by simulated duration. This describes transfer progress in the modeled network.
- **LB egress packets per real second:** forwarded packets divided by execution
  time. This describes how quickly the simulator computes the experiment.
- **Completed, failed and in-progress transfers:** legitimate TCP outcomes;
  SYN-only sources are counted separately. Timing sample counts show which
  transfers contributed to a reported duration.
- **Drop categories:** CPU queue rejection counts describe rejected work, while
  network and TCP admission counters describe packet drops. Keep their recorded
  units and causes separate. Cookie challenges and accepted-cookie connections
  are events, not drops.

The guide links the exact inputs, raw CLI reports,
[measurements](https://github.com/pawelos231/BalancerGo/blob/main/examples/comparisons/e7-final/measurements.json),
[environment](https://github.com/pawelos231/BalancerGo/blob/main/examples/comparisons/e7-final/environment.json)
and [runner](https://github.com/pawelos231/BalancerGo/blob/main/examples/comparisons/e7-final/run.ps1).
Use those artifacts when comparing results, rather than treating one summary
number as evidence of general superiority.
