# Clients and traffic

## Summary

A `clients` group schedules TCP clients or SYN-only sources. `count` is its
lifetime birth budget and `every` spaces births. TCP clients send the configured
payload; SYN-only sources send one SYN and ignore replies. A `client users-1`
block adjusts one existing slot's network or TCP workload settings.

## On this page

- [Schedule clients](#schedule-clients)
- [Lifetime client budget](#lifetime-client-budget)
- [Payload and TCP segments](#payload-and-tcp-segments)
- [Override one client](#override-one-client)
- [Change a running group](#change-a-running-group)
- [Random traffic](#random-traffic)
- [Source activity](#source-activity)
- [Hold-open and local disconnect](#hold-open-and-local-disconnect)
- [SYN-only sources](#syn-only-sources)

## Schedule clients

Put these fields inside a `clients users` block. This fragment replaces that block's contents in a scenario with a run, balancer and backend:

```lb-fragment context=clients
count 3
start 1s
every 2s
payload 10KB
segment-gap 5ms
```

This schedules `users-0`, `users-1` and `users-2` at virtual times 1s, 3s and 5s. Each sends 10,000 payload bytes. `segment-gap 5ms` spaces original TCP segment sends within each client's transfer; it does not space client births. TCP windows, ACKs, queues and loss can delay sending further.

| Field | Meaning | Default |
| --- | --- | --- |
| `mode` | `tcp` for a transfer, or `syn-only` for one SYN without a handshake | `tcp` |
| `count` | Total lifetime slots the group may create | `1` |
| `start` | Absolute virtual time of its first birth | `0ns` initially; insertion time for an added group |
| `every` | Delay between client births | `0ns`, births together |
| `payload` | Total payload bytes per client | Inherit workload defaults |
| `packets` | Number of 1024-byte payload units when payload is `-1` | Inherit workload defaults |
| `segment-gap` | Delay between original TCP segment sends | Inherit workload defaults |

`count`, `start`, `every` and `segment-gap` must be nonnegative. An existing group's `start` stays fixed. Births beyond the run's horizon remain unstarted; configured clients need not all be created or finish.

[How client lifetimes work](concept:client-lifecycle) · [How virtual time works](concept:virtual-time)

## Lifetime client budget

`count 10` means at most ten clients over this group's lifetime. It does not maintain ten active connections, replace closed clients or add ten more clients each time it is set.

If six clients have already been born, setting `count 8` permits two more. Setting `count 4` stops further births and keeps all six existing clients. A later increase to `count 8` resumes with slot 6; it does not restart at slot 0.

Slots have historical identities: `users-1` is always index 1, with runtime ID `client/users/1`. Reducing count or removing the group never frees those identities. A timeline setter may still adjust a historically reserved slot after a count reduction. See [timeline commands](/docs/language/timeline#commands-and-what-they-preserve).

The whole document may reserve at most 16,777,215 client slots. The compiler sums each group's highest count across all states, including removed groups. Two successive groups of ten million clients exceed the limit even if their births never overlap.

## Payload and TCP segments

`payload 10KB` means 10,000 application bytes **per client**, not per segment or per group. Three such clients offer 30,000 payload bytes in total; TCP headers and retransmissions add network traffic.

This complete scenario uses the packet-count fallback with a different MSS:

```lb
run 30s {
    speed 0
}
tcp {
    mss 1200B
}
balancer lb {
}
backend api-0 {
}
clients users {
    count 1
    payload -1
    packets 3
}
```

The client sends `3 × 1024 = 3072` payload bytes. MSS 1200B splits that data into 1200B, 1200B and 672B segments. `packets` is a legacy workload size unit; its multiplier stays 1024 regardless of MSS. An explicit nonnegative `payload` takes precedence over `packets`.

`payload 0B` is valid: the client still establishes TCP, completes an empty transfer and follows the closing behavior. It is useful for connection-only workloads. Omitting both stream size fields inherits `payload -1` and `packets 10000`, or the values supplied by your `defaults` block.

[How MSS works](concept:mss) · [How TCP closing works](concept:closing)

## Override one client

Add this top-level declaration alongside `clients users` with `count 3`:

```lb-fragment context=top-level
client users-1 {
    payload 0B
    link 1MB
    from-lb {
        travel 20ms
    }
}
```

There are still three clients. Slot 1 gets an empty transfer and its own link settings; slots 0 and 2 keep their group settings. This is a sparse override, not an extra client declaration.

An initial override must identify a slot inside the group's declared count and may appear before the group. Only one initial override may target each slot. It may set stream fields, network fields, directions and an existing profile. It cannot set `count`, `start`, `every`, CPU settings or identity.

Individual stream fields inherit the group's resolved stream; individual network settings apply after the group's resolved links. A nullable leaf such as `payload null` removes that individual patch and inherits the group. See [inheritance](/docs/language/defaults#inheritance-order).

## Change a running group

This complete scenario starts `users` at 0s, then changes the group between births:

```lb
run 30s {
    speed 0
}
balancer lb {
}
backend api-0 {
}
clients users {
    count 3
    every 10s
    payload 10KB
}
at 5s {
    set clients users {
        payload 20KB
        link 1MB
    }
}
at 15s {
    stop arrivals users
}
```

`users-0`, born at 0s, keeps its 10KB stream. `users-1`, born at 10s, gets 20KB. The network change at 5s also updates `users-0`'s existing links. Stopping arrivals at 15s prevents slot 2's birth at 20s and preserves both existing connections.

Streams freeze at birth: later group or individual changes to `payload`, `packets` or `segment-gap` affect future births only. Network changes also reach already created clients. Changing `every` replans the next birth from the last birth time, without scheduling it before the change timestamp.

Continue with [defaults and profiles](/docs/language/defaults) or [timeline rules](/docs/language/timeline#timeline-rules).

## Random traffic

`every`, `payload` and `segment-gap` accept named definitions with `use NAME`,
or an inline distribution with the matching unit. Time fields use nanoseconds;
payloads use bytes. This valid client fragment samples all three:

```lb-fragment context=clients
count 8
every uniform {
    min 10ms
    max 30ms
}
payload uniform {
    min 8KB
    max 128KB
}
segment-gap uniform {
    min 500us
    max 2ms
}
```

The first client still starts at `start`. Each next arrival samples one gap.
An already scheduled sampled arrival keeps its deadline across timeline edits;
the following gap uses the new settings. Stopping arrivals cancels the pending
birth without deleting clients already created.

A client's total payload is sampled once at birth. A segment gap is sampled
once for each new data segment; ACKs, retransmissions and UI refreshes do not
draw another value. The profile names remain in Results and exports. Network,
CPU and traffic use separate seeded streams.

Complete sources:
[sampled client arrivals](https://github.com/pawelos231/BalancerGo/blob/main/visualizer/src/scenarios/examples/sources/random-arrivals.lb),
[sampled transfer sizes](https://github.com/pawelos231/BalancerGo/blob/main/visualizer/src/scenarios/examples/sources/random-transfer-sizes.lb) and
[source active and idle periods](https://github.com/pawelos231/BalancerGo/blob/main/visualizer/src/scenarios/examples/sources/random-source-pauses.lb).

## Source activity

Source activity controls when new bytes are available. TCP still controls
whether those bytes can be sent through its windows and the network.

```lb-fragment context=clients
count 4
payload 128KB
activity {
    active-for 5ms
    idle-for uniform {
        min 10ms
        max 20ms
    }
}
```

The source starts active after it is opened by TCP. Each active/idle duration
is sampled once when that phase starts. Active periods exclude their end:
with 5ms active and 5ms idle, new data is available in `[0ms,5ms)` and
`[10ms,15ms)`. Retransmitting old data remains possible during source silence.
The active duration must always be positive; the idle duration can be zero.
This describes a byte source, without modeling application requests.

## Hold-open and local disconnect

`hold-open` delays the client's automatic FIN after its final payload ACK.
It does not postpone an explicit Close or disable TCP idle timeouts.

```lb-fragment context=clients
count 4
payload 8KB
hold-open uniform {
    min 100ms
    max 200ms
}
```

`disconnect-after` measures time from client creation. It models a local crash:
the endpoint stops without FIN/RST, and remote TCP/LB state expires independently.
Scalar zero disables it; a sampled duration must be positive. For long deliberate
holds, configure an appropriate fixed TCP client idle timeout, or zero to disable it.

```lb-fragment context=clients
count 4
payload 4MB
disconnect-after uniform {
    min 20ms
    max 60ms
}
```

Complete sources:
[keep TCP open after transfer](https://github.com/pawelos231/BalancerGo/blob/main/visualizer/src/scenarios/examples/sources/connection-idle-hold.lb) and
[client disappears without FIN](https://github.com/pawelos231/BalancerGo/blob/main/visualizer/src/scenarios/examples/sources/random-client-disconnect.lb).

## SYN-only sources

`mode syn-only` creates unique sources which each emit **one SYN**, then ignore
replies. They send no third-handshake ACK, payload, RST or retransmission, and
start no TCP transfer, stream or idle timers. Their packets still share the
normal links, queues and CPU with legitimate TCP traffic and health probes.
Backend half-open state can remain until the backend's own timeout expires.

```lb
run 15s
balancer lb {}
backend api-0 {}
clients users {
    count 20
    every 500ms
    payload 64KB
}
at 2s {
    add clients attackers {
        mode syn-only
        count 4000
        every 1ms
        link 100MB
    }
}
at 3s {
    stop arrivals attackers
}
```

`every 0s` emits the group's initial SYNs together; a positive `every` spreads
source births over time. `stop arrivals attackers` cancels future births, not
packets already in flight, born sources or backend half-open connections.
This example reserves 4,000 attacker slots but stops arrivals after the first
1,000 births. Arrival distributions and per-source network overrides remain
available.

The native field is `sourceMode` on each client group. Omission or `null` means
`tcp`; individual `client` overrides cannot change the mode. A source keeps its
mode from birth. Timeline mode edits affect future births, so a group may contain
both already-born TCP clients and SYN-only sources. Planned topology labels the
mode for **future births**, not the state of every existing source.

Inherited global payload and timing defaults are ignored by SYN-only sources.
Explicit group or individual stream settings are rejected, even zero payload or
zero segment delay. This includes payload/packets, segment gap, hold-open,
disconnect-after, activity periods and their distribution references. An empty
stream or `null` field is allowed.

```lb-invalid context=clients error="not supported for syn-only"
mode syn-only
payload 0B
```

When source code switches a TCP group to SYN-only, the compiler clears its old
group and slot stream settings **before** applying that command. Thus a simple
mode switch works, while a new explicit payload in the same command still fails:

```lb
run 10s
balancer lb {}
backend api-0 {}
clients users {
    count 10
    every 1s
    payload 64KB
}
at 2s {
    set clients users mode syn-only
}
at 4s {
    set clients users mode tcp payload 16KB
}
```

Returning to `tcp` uses fixed defaults or new explicit settings; it does not
restore discarded stream settings. Native JSON states must already omit those
incompatible fields: admission does not silently repair a full state.

Results separates **Sources created**, which includes both modes, from
**Successful TCP transfers**. SYN-only sources and their unborn quota are
excluded from transfer success, failure, in-progress and not-started counts.
An active source label does not mean an established TCP connection.

Load **SYN-only: mixed traffic burst** in the **Attacks and protection** category
for a runnable version with two backends and shared CPU/link costs. The
[canonical source](https://github.com/pawelos231/BalancerGo/blob/main/examples/syn-flood/syn-only-mixed.lb)
and [native JSON](https://github.com/pawelos231/BalancerGo/blob/main/examples/syn-flood/syn-only-mixed.json)
match the library source. Compare it with [rate limits](/docs/language/rate-limits),
[handshake caps](/docs/language/handshake-limits) and [SYN cookies](/docs/language/syn-cookies)
to study different backend protections under the same traffic model.

The verified 15-second run creates exactly **1,020 sources**: 20 TCP clients and
1,000 SYN-only births before Stop cancels the remaining attack quota. At 2.5 s,
both backends hold 100 half-open entries and only five legitimate transfers have
finished. By the end, all 20 TCP transfers complete and both half-open counts
return to zero. The 1,000 attack sources each offered exactly one SYN, with no
retries, completed handshake or acknowledged payload. Legitimate received
payload totals 1,280,000 bytes.
