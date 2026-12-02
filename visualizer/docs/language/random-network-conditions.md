# Random network conditions

## Summary

Sample travel time, available bandwidth, correlated loss or duplication on
[endpoint links](/docs/language/endpoint-links), directional overrides and the
[shared LB ingress](/docs/language/shared-lb-limits). Each bound profile must have
the right unit and valid outcomes before Start. Planned topology shows
definitions; live topology shows realized counters and rates.

A scenario may use up to **255 distinct random profiles on network links**.
This covers all timeline states and all possible initial endpoint classes;
reusing the same profile counts once. Unused definitions and profiles used
only for CPU or workload settings do not count toward this limit.

## On this page

- [Travel time](#travel-time)
- [Available bandwidth](#available-bandwidth)
- [Correlated loss](#correlated-loss)
- [Duplication](#duplication)

## Travel time

`travel` accepts a named or inline time profile. This replaces the scalar travel
time and is sampled once when transmission begins. Packets already traveling
retain their sampled deadline; variable travel can reorder arrivals.

This valid fragment goes inside a `clients users` block:

```lb-fragment context=clients
count 4
payload 128KB
travel uniform {
    min 100us
    max 2ms
}
```

See [uniform distributions](/docs/language/uniform) for named definitions.
Import the [sampled packet travel time example](https://github.com/pawelos231/BalancerGo/blob/main/visualizer/src/scenarios/examples/sources/random-travel-time.lb)
for a complete configuration.

## Available bandwidth

Sample one available rate per period. Bitrate profiles use explicit `bps`,
`Kbps`, `Mbps`, `Gbps`, `Tbps`, `Pbps` or `Ebps` units. Ordinary scalar
`link 1MB` still means bytes per second. Every sampled available rate must be
positive and at most the physical scalar link rate. An active transmission
keeps its rate when the next period begins.

This valid client fragment varies the rate toward the LB:

```lb-fragment context=clients
link 100MB
to-lb {
    bandwidth-process {
        value uniform {
            min 10Mbps
            max 50Mbps
        }
        every 20ms
    }
}
```

The [changing available bandwidth example](https://github.com/pawelos231/BalancerGo/blob/main/visualizer/src/scenarios/examples/sources/random-bandwidth.lb)
provides a complete configuration.

## Correlated loss

Good and bad periods alternate, starting in good. Each phase has its own loss
rate and positive scalar or sampled duration. This process replaces the scalar
`loss` setting while enabled. Queue overflows still cause separate drops.
Periods keep advancing even while the link is idle.

This valid client fragment creates repeated good and bad periods toward the LB:

```lb-fragment context=clients
to-lb {
    loss-process {
        good-loss 0%
        bad-loss 25%
        good-duration 100ms
        bad-duration 20ms
    }
}
```

The [correlated packet loss example](https://github.com/pawelos231/BalancerGo/blob/main/visualizer/src/scenarios/examples/sources/bursty-packet-loss.lb)
provides a complete configuration.

## Duplication

A selected original creates at most one copy on the same hop. After its extra
delay the copy enters the same FIFO, so it consumes physical bandwidth, queue
slots and any shared LB forwarding budget. It cannot create another copy
recursively on that hop. TCP still counts unique payload once.

This valid client fragment duplicates some packets toward the LB:

```lb-fragment context=clients
to-lb {
    duplication {
        probability 20%
        delay uniform {
            min 100us
            max 1ms
        }
    }
}
```

See the [physical packet duplication example](https://github.com/pawelos231/BalancerGo/blob/main/visualizer/src/scenarios/examples/sources/packet-duplication.lb). To
disable an inherited network process, see
[null and zero](/docs/language/defaults#null-and-zero).
