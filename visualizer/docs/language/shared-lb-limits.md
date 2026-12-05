# Shared LB limits

## Summary

The load balancer has one shared ingress receiver and one shared forwarding
budget. They constrain traffic across endpoints; configured rates are ceilings,
not guaranteed throughput or per-client allocations.

Live and Planned Topology show client-side and backend-side aggregation junctions.
These are illustrative: they add no simulated hop, queue, delay or capacity.
The dashed RX/TX paths meet at the existing LB resources; shared limits are shown
once on the LB card. Selecting an endpoint arrow still inspects its real link.

## On this page

- [Configure shared limits](#configure-shared-limits)
- [Shared ingress](#shared-ingress)
- [Shared forwarding](#shared-forwarding)
- [Forwarding modes](#forwarding-modes)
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
Use `egress { link 50MB policy drr }` to select DRR flow scheduling. The
shorthand keeps FIFO. See [TX scheduling](/docs/language/tx-scheduling) for
flow identity, defaults and the fairness scope.
[How forwarding works](concept:egress).

## Forwarding modes

Choose the packet path once in the `balancer` declaration:

```lb-fragment context=balancer
forwarding-mode dsr
```

Native JSON stores it in `fixed.loadBalancer.forwardingMode`; for example,
`"loadBalancer": { "id": "lb", "forwardingMode": "tunnel" }` inside `fixed`.

Omission selects `nat` and preserves the existing resource path. Explicit `nat`
has the same behavior. The mode cannot change in an `at` block.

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

## Rate and ingress defaults

Global [network defaults](/docs/language/defaults) supply the initial LB ingress
and forwarding **rates**, and the waiting capacity of each ingress FIFO.
For example, `defaults queue 256` gives both input FIFOs 256 waiting slots;
`ingress { queue 0 }` overrides this and permits no waiting packets.
Omitting both queue settings selects 1024. Other ingress properties have separate defaults,
including zero ingress travel. For example, `defaults travel 2ms` does not change
ingress travel from `0ns`. The
[built-in defaults table](/docs/language/defaults#built-in-defaults) lists the
initial values.
