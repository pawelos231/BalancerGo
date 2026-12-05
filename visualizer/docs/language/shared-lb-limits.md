# Shared LB limits

## Summary

By default, the load balancer has one shared ingress receiver and one shared
forwarding budget. The separate interface profile adds independent client and
backend RX/TX resources. Configured rates are ceilings across endpoints, not
guaranteed throughput or per-client allocations.

Live and Planned Topology show client-side and backend-side aggregation junctions.
These are illustrative: they add no simulated hop, queue, delay or capacity.
The dashed paths explain the selected LB resources and direct TCP return. Limits
are shown once on the LB card. Selecting an endpoint arrow inspects its real link;
selecting a junction opens the existing LB inspector.

## On this page

- [Configure shared limits](#configure-shared-limits)
- [Shared ingress](#shared-ingress)
- [Shared forwarding](#shared-forwarding)
- [Forwarding modes](#forwarding-modes)
- [Interface profiles](#interface-profiles)
- [Rate and ingress defaults](#rate-and-ingress-defaults)

## Configure shared limits

Put this valid fragment inside `balancer lb`. The ingress block accepts all
[network fields](/docs/language/endpoint-links#network-fields); the shorter
`ingress 100MB` changes just its rate.

```lb-fragment context=balancer
ingress {
    link 100MB
    travel 0ns
    queue 256
    queue-policy threshold
    ecn-threshold 80%
    signal-probability 100%
}
egress 50MB
```

Rates use decimal bytes per second: `100MB` means 100,000,000 bytes/s.
[Topology and capacity](/docs/language/topology) describes the balancer declaration
and its other settings.

## Shared ingress

`ingress` is one shared physical receiver for arrivals from clients **and**
backends. Its queue, travel time and loss settings apply to that shared link.
Network waiting slots and threshold signaling follow the
[network queue rules](/docs/language/queues).
[How ingress works](concept:ingress).

## Shared forwarding

`egress` is the shared forwarding budget across separate output links and queues.
It is not a per-client or per-group allocation. The output links retain their own
[endpoint settings](/docs/language/endpoint-links), so an endpoint rate and the
shared forwarding budget can both constrain a transfer.
Use an egress block to select DRR flow scheduling:

```lb-fragment context=balancer
egress {
    link 50MB
    policy drr
}
```

The shorthand keeps FIFO. See [TX scheduling](/docs/language/tx-scheduling) for
flow identity, defaults and the fairness scope.
[How forwarding works](concept:egress).

## Forwarding modes

Choose the packet path once in the `balancer` declaration:

```lb-fragment context=balancer
forwarding-mode dsr
```

Native JSON stores it in `fixed.loadBalancer.forwardingMode`. Set that field to
`"tunnel"` for IPIP, keeping the existing load-balancer ID.

Omission selects `nat` and preserves the existing resource path. Explicit `nat`
has the same behavior. The mode cannot change in an `at` block.

The table describes the default `shared` interface profile. Under `separate`,
each LB arrival uses the receiver for its side, and each LB transmission crosses
that side's physical TX serializer before the endpoint access link. Direct TCP
returns bypass both LB profiles' return resources.

| Mode | Client request | Backend TCP reply |
| --- | --- | --- |
| `nat` | Client access → shared LB RX → LB CPU → forwarding grant → backend access | Backend access → shared LB RX → LB CPU → forwarding grant → client access |
| `dsr` | Same request resources as NAT, preserving the VIP destination | Backend outgoing access → client incoming access |
| `tunnel` | Same request resources, with an additional 20-byte IPIP header on LB-to-backend TCP packets | Same direct return as DSR |

Direct replies include SYN-ACK, ACK, FIN and retransmissions. They consume the
configured backend outgoing and client incoming bandwidth, queues, travel, loss,
duplication and congestion signaling. They bypass LB RX, CPU, TX and the abstract
forwarding grant. Each client still has one incoming physical access link and one
waiting queue. A separate access dispatcher introduces no forwarding pacer,
extra serialization or CPU job; its counters are excluded from LB forwarding.

Health probes and resource reports continue through the LB in every mode. They
share each backend's existing access links with TCP, still consume their ordinary
LB resources, and do not receive TCP's tunnel header.

The immutable TCP key remains client-address/port → VIP/port in every mode.
Computed wire headers distinguish it from the directional network tuple: NAT
changes the request destination to the selected backend and the reply source
back to the VIP, preserving the client's source on backend requests. DSR keeps
the inner VIP tuple in both directions. Tunnel adds an outer IPv4 protocol-4
header from modeled LB address `198.18.0.2` to the backend's IPv4 address and
removes it before backend CPU/TCP. The original TCP packet and SACK storage stay
unchanged. An outer CE mark reaches the inner packet through the existing ECN
copy-on-mark handoff.

Tunnel backend addresses must be dotted IPv4 literals. This profile models a
fixed 20-byte outer header without IP options; fragmentation, MTU discovery,
TTL and IP checksums are outside this TCP metadata model. The envelope follows
the outer/inner distinction in [RFC 2003](https://www.rfc-editor.org/rfc/rfc2003.html).
One outer IPv4 datagram must still fit in 65,535 bytes: tunnel mode limits MSS to
65,475 bytes, reserving 40 bytes for inner IPv4/TCP and 20 for the outer header.
NAT and DSR retain the 65,495-byte bound. Both JSON and language validation reject
an oversized tunnel configuration before Start; the runtime adapter also rejects it.
Encapsulation and decapsulation have no additional CPU cost in this profile.

Reports record the effective mode and current direct-route wire tuples; tunnel
paths also record the outer endpoints and header size. The native scenario and
manifest retain the fixed setting, with an omitted mode remaining omitted.
Live and planned graphs expose optional `forwardingMode` metadata and label
direct access explicitly. Existing `toLoadBalancer` / `fromLoadBalancer` field
names and link IDs remain stable: in direct modes, backend `toLoadBalancer`
also carries direct TCP returns, and client `fromLoadBalancer` is its incoming
direct access. Counters describe those physical access resources once.

Direct delivery retains the original endpoint lifetime independently of LB
mapping cleanup. Retiring a backend cancels its own unfinished access work;
packets that already reached a client's access queue retain that client target.

## Interface profiles

`interface-profile shared` is the default. It keeps the existing shared RX
receiver and one TX scheduling domain across all LB outputs. Omitted profile
and interface fields stay omitted in native files and their manifest hashes.

`interface-profile separate` selects two physical full-duplex NICs: one facing
clients and one facing backends. Each has an independent receiver and transmitter.
The abstract `egress` grant remains shared across both transmitters and is charged
once when a packet starts NIC TX. The selected queue policy chooses a packet
before NIC serialization; its completion starts the selected endpoint access
serializer. These are two physical stages with no extra CPU job.

```lb-fragment context=balancer
interface-profile separate
interfaces {
    client {
        rx {
            rate 100MB
            queue 256
        }
        tx {
            rate 80MB
            queue 128
        }
    }
    backend {
        rx {
            rate 200MB
            queue 512
        }
        tx {
            rate 160MB
            queue 256
        }
    }
}
```

The profile is fixed for the run. Only `rate` and `queue` belong in interface
blocks; both can change atomically in `set balancer` commands. A transmitting
packet keeps its captured rate, and shrinking a queue affects future admissions.
`null` on a rate or queue restores its inherited value in the resulting state.

| Resource | Inherited settings |
| --- | --- |
| Client RX and backend RX | Each state's `ingress`, including its travel, loss and AQM settings, applied once on the selected receiver |
| Client TX and backend TX | `defaults` rate, waiting capacity, queue policy, ECN threshold, sojourn threshold and signaling probability |

TX interfaces add no propagation, loss, duplication or bandwidth process. The
existing endpoint access links retain those settings. `queue 0` allows a packet
that can begin NIC TX immediately; an active NIC packet uses no waiting slot.
All flow queues feeding one NIC share its aggregate waiting capacity. The
endpoint's existing output capacity remains a branch quota on those same waiting
packets, with its own configured AQM policy; it does not add another physical
waiting buffer. Aggregate interface congestion uses aggregate occupancy or
virtual waiting time, independently of branch congestion.

Admission checks both hard waiting limits before sampling congestion. Aggregate
TX AQM is evaluated first, then branch AQM if the aggregate selected no signal.
A copy that already carries CE needs no new signal. At NIC dequeue, sojourn AQM
uses the original enqueue time and the same aggregate-then-branch order. The wait
includes grant, NIC and access-branch readiness; it ends when NIC TX starts and
excludes both serializations. A selected Not-ECT copy is dropped before spending
a grant, DRR credit or actual WFQ service. Each drop has one canonical interface
ledger; branch and forwarding counters are scoped views of that same drop.
Whole-network totals add the interface ledger and physical access-hop admissions
and losses once, without adding the branch queue-drop views again.

For `separate`, FIFO, DRR or WFQ runs independently on each physical TX interface.
The dispatcher alternates opportunities between the at most two eligible
interfaces while both share the abstract forwarding grant. DRR/WFQ fairness
therefore applies within each interface; those alternating opportunities do not
promise byte fairness between interfaces. The `shared` profile keeps its original
single scheduling domain. Direct TCP returns in DSR/tunnel bypass both LB NICs;
health and reports continue through the backend NIC and ordinary LB resources.

Each separate WFQ reference server advances at its own physical TX bitrate.
The global grant is an external eligibility constraint. TX-rate edits integrate
reference service at the old rate before installing the new one; global-rate
edits preserve that independent NIC reference rate. A reserved access branch
cannot admit a different active transmission during NIC serialization. Retiring
that endpoint rejects its pending handoff while the NIC completes its already
started work; other branches and interfaces continue independently.

Native JSON stores the fixed choice in `fixed.loadBalancer.interfaceProfile`.
Mutable overrides live under each full state's
`resources.loadBalancer.interfaces.client.rx`, `.client.tx`, `.backend.rx`, and
`.backend.tx`, with optional `bandwidthBitsPerSecond` and `queueCapacity` fields.
Omitted overrides resolve from that state's inherited settings, independently of
the preceding state. Nonempty interface overrides require `separate`.

Live, Planned and Results inspectors show the four resources separately. Interface
statistics include completed serialization bytes and the aggregate virtual queue
waiting integral in packet·ns; an overflow flag identifies a saturated integral.
Results retain exact counter digits and count NIC queue drops once, even when
the corresponding branch view also reports that queue event. Aggregate TX and
branch waiting integrals describe the same storage at different scopes; adding
them would count that buffer twice. The separate profile omits a shared-ingress
physical view.

These are serialized resource models with packet buffers. They do not model NIC
drivers, RSS/NAPI, interrupts or hardware offloads. A second interface changes
the available physical resources and scheduling scope; it does not guarantee
better throughput or a different ranking of backend selection algorithms.
Comparison with ns-3 or a measured Linux/IPVS system remains deferred.

## Rate and ingress defaults

Global [network defaults](/docs/language/defaults) supply the initial LB ingress
and forwarding **rates**, and the waiting capacity of each ingress FIFO.
For example, `defaults queue 256` gives both input FIFOs 256 waiting slots;
an explicit `queue 0` inside `ingress` overrides this and permits no waiting packets.
Omitting both queue settings selects 1024. Other ingress properties have separate defaults,
including zero ingress travel. For example, `defaults travel 2ms` does not change
ingress travel from `0ns`. The
[built-in defaults table](/docs/language/defaults#built-in-defaults) lists the
initial values.
