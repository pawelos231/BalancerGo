# SYN-only sources

Client groups select `sourceMode: "tcp"` or `sourceMode: "syn-only"` in native
JSON. Omission and null select `tcp`, the ordinary complete TCP stream. The
language spelling is `mode tcp` or `mode syn-only` inside a `clients` block.
SYN-only traffic still uses TCP packets.

Each SYN-only birth creates a unique source endpoint and client key, registers
its normal LB return path, and emits one SYN. The SYN crosses the ordinary
access link, shared ingress, LB CPU and forwarding path, then backend link and
CPU. The backend can reserve a half-open connection and send its normal reply.
That reply consumes the ordinary return path and physical resources. The source
ignores SYN-ACK, ACK, FIN and RST replies. It sends no ACK, data, RST or retries,
and creates no handshake, stream, idle or disconnect timers. Configured SACK and
ECN offers use the same SYN packet builder as ordinary connections.

Arrival and network settings remain available, including random arrival gaps,
per-source network overrides and `every 0s` for an immediate finite burst.
Payload, segment-gap, hold-open, disconnect and activity declarations are
invalid on a SYN-only group or its individual overrides. Explicit zero and an
empty activity block are declarations too. Valid inherited workload defaults
are ignored and their workload profiles are neither bound nor sampled for a
SYN-only-only workload. An omitted or empty stream patch is allowed; native
`stream: null` retains the existing invalid-block rule.

Source mode and stream settings freeze at birth. A timeline mode change affects
future births without moving an already pending arrival or drawing another gap.
In language source, switching an ordinary group to SYN-only clears its prior
stream and override stream settings; new incompatible properties in the same
command still fail validation. Switching back to TCP uses defaults and any new
stream properties. Native full-state JSON must clear incompatible stream
declarations itself. Existing born sources retain their original mode and
stream throughout either change.

`stop arrivals` and group removal cancel future births. They preserve existing
source endpoints, in-flight packets and backend connection state. The world
shutdown cancels the remaining work. Source endpoints stay registered while
their packet delivery guards need them; birth is not followed by an immediate
source shutdown.

## Counts and observations

Existing created and scheduled client counters count all source endpoints.
Physical packet, byte, queue, CPU and backend connection counters include attack
work. Individual source definitions, inspection and routed-client rows carry
`sourceMode`; older data without the annotation means ordinary TCP.

Transfer summaries, completed payload, interruption counts, CLI incomplete
streams and per-transfer RTT/congestion/connection/ECN lists include only
ordinary TCP sources. This also excludes unborn SYN-only slots from
`notStarted`. The internal scheduled transfer count is the number of ordinary
births already created plus the remaining birth budget of each currently
present ordinary group. A mode flip therefore reclassifies future slots while
preserving the meaning of already born transfers. Stop, removal and budget
reduction keep all historical ordinary births.

The [mixed example](../examples/syn-flood/README.md) verifies these distinctions
through the real network. It uses the default receiver half-open limit and
configures no additional admission controls. The
[handshake-limit setting](HANDSHAKE_LIMITS.md) exposes that same receiver budget.
