# CPU processing

## Summary

The load balancer and each backend can model packet processing with a `host`
block. Set a core count, a cost per packet and a waiting queue to introduce a
CPU bottleneck. Client generators do not accept host settings.

## On this page

[Host settings](#host-settings) ·
[Random packet times](#random-packet-times) ·
[Timeline changes](#timeline-changes) ·
[Other capacity limits](#other-capacity-limits)

## Host settings

This valid fragment goes inside a backend declaration. The same `host` block
also works inside `balancer lb`:

```lb-fragment context=backend
host {
    cores 2
    packet-time 10us
    queue 1024
}
```

Two workers can process packets in parallel, each taking `10us` per packet.
The queue holds up to 1024 waiting packets; packets already in service occupy
workers rather than waiting slots. These settings describe this simulator's
packet processing model; they do not emulate a Linux host stack.

| Host field | Meaning | Default |
| --- | --- | --- |
| `cores` | Parallel packet workers, from 1 through 1024 | `1` |
| `packet-time` | Nonnegative scalar processing time, a named time distribution with `use`, or an inline time distribution | `0ns` |
| `queue` | Waiting CPU packets, from 0 through 1,000,000 | `1024` |

With cores available, scalar `packet-time 0ns` bypasses CPU processing. The
default is therefore an ideal CPU; a CPU bottleneck needs an explicit positive
cost. [Outside CPU work](/docs/language/outside-cpu-work) can temporarily reduce
available cores, including to zero, even with this scalar zero cost.

The CPU waiting queue is separate from [network queues](/docs/language/queues).
`queue 0` provides no CPU waiting slots.

## Random packet times

To vary packet cost, use a time-valued named distribution or an inline range:

```lb-fragment context=backend
host {
    cores 2
    packet-time uniform {
        min 5us
        max 15us
    }
    queue 8
}
```

Each packet samples when CPU service starts, after leaving the FIFO waiting
queue. Its sampled cost is floored once to whole nanoseconds. Core count and
the waiting limit still apply when a sample is zero; a sampled zero does not
use the scalar zero-cost bypass.

Each host uses an isolated seeded CPU stream, even when multiple hosts select
the same definition. Compilation, validation, planned topology and previews
do not draw runtime samples. Planned topology displays the selected definition.

The [uniform chapter](/docs/language/uniform#bind-cpu-packet-time) shows
`packet-time use cpu-time`, native JSON references and analytical previews.
For variable travel, bandwidth, loss or duplication, see
[random network conditions](/docs/language/random-network-conditions).

## Timeline changes

A [timeline update](/docs/language/timeline) leaves active packet completion
times unchanged. Waiting packets use the current processing cost when they
start service, including when the update replaces a scalar cost with a
distribution or selects another definition.

An outside-work availability process has its own phase behavior. See
[outside CPU work](/docs/language/outside-cpu-work) for how limited cores and
timeline changes interact.

## Other capacity limits

CPU capacity, [endpoint links](/docs/language/endpoint-links),
[shared LB limits](/docs/language/shared-lb-limits),
[queues](/docs/language/queues) and [TCP settings](/docs/language/tcp) can all
affect the observed result. Configured capacity is a ceiling, not guaranteed
throughput. [Backend capacity weights](/docs/language/capacity-weights)
use nominal CPU and link resources to estimate routing weights.

Read [how CPU processing works](concept:cpu) for the model behind these settings.
