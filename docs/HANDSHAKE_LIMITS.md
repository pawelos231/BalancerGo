# Pending-handshake limits

Native backend `protection.handshakeLimit` selects the receiver's existing
pending-handshake capacity. Omission and null preserve the default of 100.
Explicit zero means unlimited; other values are exact integers through
`4294967295`. The normalized configuration always contains the concrete value.
The language uses `handshake-limit N` inside the backend's protection block.

```lb
backend api-0 {
    protection {
        handshake-limit 20
    }
}
at 4s {
    set backend api-0 protection {
        handshake-limit 10
    }
}
```

The setting updates `Server.MaxHalfOpen`; the existing TCP receiver still owns
each reservation and the `HalfOpenConnections` count. There is no second
backlog. A valid new SYN can reserve a slot when the positive limit has spare
capacity and the backend's other admission checks pass. A repeated SYN for an
existing flow reuses its reservation and repeats its ordinary SYN-ACK. It does
not reserve a second slot or count as a new-SYN limit rejection.

Changing the limit affects future reservations. Shrinking below current
occupancy keeps all current reservations and their original timers. Their third
ACKs, including data that completes the handshake, can still establish them.
With cookies off, new SYNs are rejected until occupancy falls below the limit
or the budget increases. [Cookie overflow](SYN_COOKIES.md) can instead challenge
a new SYN without reserving a slot. Existing streams and LB mappings stay in place. Handshake-only edits
preserve every rate bucket and cumulative rejection counter.

## Cost and observations

The backlog check runs in TCP after backend CPU service. A rejected SYN has
already paid all upstream packet and CPU costs. This bounds pending connection
state; it does not protect shared bandwidth, packet-processing capacity or the
LB mapping table. Native probes and resource reports do not reserve TCP slots
and keep their existing shared CPU and network costs.

`HandshakeLimitDroppedPackets` increments only for a valid new SYN actually dropped by
the full backlog when physical availability and active-connection admission
otherwise allow it. The same rejection increments total classified admission
`DroppedPackets` once. Malformed packets, duplicate SYNs, physical failure and
the separate active-connection cap do not receive this cause. Rate rejection
happens earlier and receives only its own rate cause. A cookie challenge is an
admission event, not a handshake-limit drop.

The receiver's existing count callback updates cumulative
`PeakHalfOpenConnections`. Releasing connections, physical failure and limit
changes do not reset that peak. The current occupancy can exceed a newly
reduced positive limit, and the historical peak can exceed a later limit.
New backend lifetimes begin with a new peak and new counters.

Detached backend observations, CLI results, periodic server summaries and
inspection expose current, maximum and peak half-open counts. The maximum is
configuration metadata; peak and rejection counters are dynamic values and do
not force topology definitions to be resent. The public admission object adds
the exact decimal-string `handshakeLimitDroppedPackets` cause. Older rate-only
archives may omit it; their recorded counters retain their original scope.

The [bounded/unlimited example](../examples/syn-flood/README.md#handshake-limit-example)
verifies the state bound, preservation during shrink, ordinary completion and
the difference between bounded state and CPU/network protection.
