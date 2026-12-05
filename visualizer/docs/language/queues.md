# Network queues

## Summary

Network queues count packets waiting to transmit. Configure their packet limits
and early signaling policy on endpoint links or shared LB ingress. CPU queues
are configured separately in [CPU](/docs/language/cpu).

## On this page

- [Waiting packet slots](#waiting-packet-slots)
- [Tail drop and threshold signaling](#tail-drop-and-threshold-signaling)
- [Signal from actual waiting time](#signal-from-actual-waiting-time)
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
The packet threshold is `ceil(capacity * ecn-threshold / 100)`.
With `signal-probability 100%`, every eligible arrival at that threshold is
signaled: ECN-capable packets can be marked, and other packets can be dropped.
Full queues still drop arrivals.

Marking also depends on [TCP ECN settings](/docs/language/tcp).
[How queues work](concept:queues).

## Signal from actual waiting time

`sojourn-threshold` checks a packet's actual virtual waiting duration when it is
selected to leave its queue. Configure a positive duration with
`ecn-sojourn-threshold`; signaling applies when the wait reaches that duration.

```lb-fragment context=balancer
ingress {
    queue 256
    queue-policy sojourn-threshold
    ecn-sojourn-threshold 5ms
    signal-probability 100%
}
```

The wait includes time behind other shared ingress inputs, or time waiting for a
shared forwarding grant on an LB output. Serialization and travel do not count.
Immediate starts have zero wait and never signal. A full queue still drops an
arrival immediately, even when it supports ECN.
Rejected arrivals do not consume a signal-probability draw. A selected dequeue
drop consumes neither serialization time nor a shared forwarding grant; several
old heads can drop at the same virtual instant before the next packet starts.

An eligible ECN-capable packet is marked CE. A selected packet without ECN is
dropped at dequeue; it was admitted earlier and remains included in accepted
packet totals. Dequeue drops count in both queue drops and congestion drops. Marks
and drops are counted once on the input or output and its shared aggregate.
Packets already marked CE keep that mark without another mark count. The signal
probability uses a seeded congestion stream separate from loss and duplication.
`0%` disables selection, `100%` selects without a random draw, and existing CE
packets consume no new draw. Queue-wait totals include packets later dropped.
Because a dequeue drop is also an accepted packet, `AcceptedPackets +
QueueDroppedPackets` can exceed `OfferedPackets`; the same applies to byte totals.

This is a fixed per-packet threshold. CoDel also observes persistent delay across
an interval and adapts its drop schedule, as described in
[RFC 8289](https://www.rfc-editor.org/rfc/rfc8289.html). This simpler policy can
signal transient bursts. A timeline edit changes the policy used when an existing
waiting packet dequeues, while preserving its original enqueue time and any CE
mark. Packets that never dequeue before the run ends receive no sojourn signal.
The policy uses virtual engine time and adds no threshold timer or polling event.

In JSON, use `"queuePolicy": "sojournThreshold"` and
`"congestionSojournThresholdNanoseconds": 5000000` for a 5 ms threshold. The
occupancy field `ecn-threshold` applies only to `threshold`.
Negative sojourn thresholds are invalid for every policy. CLI equivalents are
`-queue-policy sojournThreshold -queue-sojourn-threshold 5ms`, or
`-lb-ingress-queue-policy sojournThreshold -lb-ingress-queue-sojourn-threshold 5ms`
for shared ingress, using the existing signal-probability flags.

## Disable early signaling

`ecn-threshold 0%` is a valid threshold, not an off switch. Use `tail-drop` or
`signal-probability 0%` to turn off early signaling. `default` selects the model's
default FIFO tail-drop policy.
