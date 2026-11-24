# Static weights

## Summary

`static` keeps the configured base weights. It never lowers a backend's proposed
weight because of measured latency or load. Health and administrative drain still
limit which backends can receive **new** connections.

## On this page

- [Select static control](#select-static-control)
- [Timeline example](#timeline-example)
- [Cost and interpretation](#cost-and-interpretation)

## Select static control

```lb-fragment context=top-level
control_plane {
    policy static
}
```

This is also the default when the block is omitted. The separate
[base weight source](/docs/language/control-plane#read-the-three-weights) can be
`manual` or `auto`: static uses whichever base values the configuration supplies.
For example, base `0.5` means proposed `0.5`; drain makes applied `0` without
changing either of those values. Restoring `admin active` restores eligibility,
subject to observed health.

## Timeline example

Load **Static weights: timeline edits and drain** from the **Control plane**
library category. This 20-second experiment creates 1,000 TCP transfers, one
every 20 ms, sending 64 KB each. Both backends have one core, a 5 µs packet cost,
256 waiting slots and 100 MB/s links with 1 ms travel time. It runs unpaced.

The load balancer uses weighted round robin. Its starting manual weights are
`api-0 = 0.5` and `api-1 = 1`:

| Virtual interval | Base A / B | Applied A / B | Verified new mappings A / B | Why |
| --- | --- | --- | --- | --- |
| Before 6 s | `0.5 / 1` | `0.5 / 1` | `100 / 200` | One to A for every two to B. |
| 6–10 s | `0.5 / 1` | `0.5 / 0` | `200 / 0` | Only A receives new mappings while B drains. |
| 10–12 s | `0.25 / 1` | `0.25 / 0` | `100 / 0` | Only A; editing its base also changes its proposal. |
| 12–16 s | `0.25 / 1` | `0.25 / 1` | `40 / 160` | One to A for every four to B. |
| From 16 s | `1 / 1` | `1 / 1` | `100 / 100` | Equal weights share new mappings equally. |

The canonical [source](https://github.com/pawelos231/BalancerGo/blob/main/examples/control-plane/control-static-timeline.lb)
and [native JSON](https://github.com/pawelos231/BalancerGo/blob/main/examples/control-plane/control-static-timeline.json)
are checked against the library source. Simulator tests verify the observed
mapping changes and weight stages. This is an engineering example, not a
calibrated hardware experiment. Packets already travelling at a timeline
boundary can be processed afterward; the table describes new TCP mappings,
not a packet or throughput split. At the 20 s cutoff, all 1,000 clients have been
created and 999 payload transfers have completed; the final transfer is still in progress.

Existing mappings remain pinned throughout drain and weight changes. Watch the
[three stages](/docs/language/control-plane#read-the-three-weights) in live
topology or Results; a proposed weight remains nonzero during drain while the
applied value becomes zero.

## Cost and interpretation

Default static control requests no backend resource reports and adds no
controller job for each health reply. Normal network probes still use their
shared CPU and links. Applying timeline configuration still has its normal
atomic configuration behavior.

Explicit [periodic decisions](/docs/language/control-plane#decision-clocks-and-cpu)
use the LB's shared CPU. Reporting and UI intervals remain separate. Static is a
baseline for comparing later adaptive policies: it does not guarantee that CPU,
links or queues are balanced, and proportional mapping counts do not guarantee
proportional throughput.
