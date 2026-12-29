# Outside CPU work

## Summary

A load balancer or backend host can alternate normal CPU capacity and a limited
phase representing outside work. Packets already in service keep their
completion deadlines; available cores determine when waiting packets can start.

## On this page

[Configure phases](#configure-phases) ·
[While capacity is limited](#while-capacity-is-limited) ·
[Timeline changes](#timeline-changes) ·
[Related settings](#related-settings)

## Configure phases

Put `availability` inside the host's `host` block. This valid backend fragment
uses both cores during a normal phase lasting from 5ms up to 10ms, then pauses
new CPU service for 5ms:

```lb-fragment context=backend
host {
    cores 2
    packet-time 10us
    queue 32
    availability {
        available-for uniform {
            min 5ms
            max 10ms
        }
        limited-for 5ms {
            cores 0
        }
    }
}
```

The same host block works inside `balancer lb`. The process starts with the
configured base core count and alternates normal and limited phases.

| Availability field | Meaning |
| --- | --- |
| `available-for` | Positive normal-phase duration, as a scalar time, named time distribution or inline time distribution |
| `limited-for` | Positive limited-phase duration, as a scalar time, named time distribution or inline time distribution |
| `cores` inside `limited-for` | Cores available during the limited phase, from zero through the host's base core count |

Both phase durations must be positive. The example pauses new work for 5ms.
Use `limited-for 5ms { cores 1 }` to keep one of the two cores available.
If `busy-time` is a named time distribution, write
`limited-for use busy-time { cores 1 }` to sample the duration.

## While capacity is limited

A packet already in service finishes at its original deadline, even when the
available core count falls. Waiting packets use the currently available cores.
The finite FIFO waiting queue can fill while fewer workers are available.

Zero available cores pauses new service even when `packet-time 0ns` is set.
The scalar zero-cost bypass does not allow packets through a host with no
available workers. Once capacity returns, waiting packets can start again.

See [CPU processing](/docs/language/cpu) for the base core count, processing
cost and waiting limit, and [queues](/docs/language/queues) for the separate
network queues.

## Timeline changes

An unrelated [timeline edit](/docs/language/timeline) does not restart the
current phase. Changing the availability process starts a fresh
normal-capacity phase. Packets already in service still keep their original
completion deadlines.

## Related settings

Host availability models outside CPU work. Backend reachability has a separate
[backend availability process](/docs/language/backend-availability), and drain and observed
LB health are separate controls too.

For a complete configuration, import the
[external CPU contention example](https://github.com/pawelos231/BalancerGo/blob/main/visualizer/src/scenarios/examples/sources/random-cpu-availability.lb)
into the Language editor.
