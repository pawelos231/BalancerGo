# Network queues

## Summary

Network queues count packets waiting to transmit. Configure their packet limits
and early signaling policy on endpoint links or shared LB ingress. CPU queues
are configured separately in [CPU](/docs/language/cpu).

## On this page

- [Waiting packet slots](#waiting-packet-slots)
- [Tail drop and threshold signaling](#tail-drop-and-threshold-signaling)
- [Disable early signaling](#disable-early-signaling)

## Waiting packet slots

A packet currently being transmitted or traveling does not occupy a waiting slot.
A full queue drops an arrival; `queue 0` leaves no waiting slots. An idle link can
still begin transmission immediately when capacity is free.

`defaults queue 1024` applies to endpoint links and each LB ingress FIFO.
A local directional queue or `ingress.queue` overrides that default, including
an explicit zero. CPU waiting slots remain configured separately with `host.queue`.

This valid fragment configures the shared ingress queue inside `balancer lb`:

```lb-fragment context=balancer
ingress {
    queue 256
    queue-policy threshold
    ecn-threshold 80%
    signal-probability 100%
}
```

The same fields work on [endpoint links](/docs/language/endpoint-links) and their
directional overrides. See [shared LB limits](/docs/language/shared-lb-limits) for
the receiver shared by clients and backends.

## Tail drop and threshold signaling

`tail-drop` waits until the queue is full to drop. `threshold` can signal earlier
once waiting occupancy, including the incoming packet, reaches `ecn-threshold`.
With `signal-probability 100%`, every eligible arrival at that threshold is
signaled: ECN-capable packets can be marked, and other packets can be dropped.
Full queues still drop arrivals.

Marking also depends on [TCP ECN settings](/docs/language/tcp).
[How queues work](concept:queues).

## Disable early signaling

`ecn-threshold 0%` is a valid threshold, not an off switch. Use `tail-drop` or
`signal-probability 0%` to turn off early signaling. `default` selects the model's
default FIFO tail-drop policy.
