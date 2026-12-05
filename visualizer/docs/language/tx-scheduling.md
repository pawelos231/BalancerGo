# TX scheduling

## Summary

The LB chooses outgoing packets with `fifo`, `drr` or `wfq`. Configure the selector
inside `egress`; it applies for the whole run. The default shared interface profile
uses one scheduling domain for traffic toward clients and backends. The
[separate interface profile](/docs/language/shared-lb-limits#interface-profiles)
uses one domain per physical TX interface. Ingress keeps FIFO queues.

## On this page

- [Choose a policy](#choose-a-policy)
- [Defaults](#defaults)
- [Flow queues and byte service](#flow-queues-and-byte-service)
- [WFQ reference service](#wfq-reference-service)
- [Compare the policies](#compare-the-policies)
- [Capacity and compatibility](#capacity-and-compatibility)

## Choose a policy

```lb-fragment context=balancer
egress {
    link 1GB
    policy drr
}
```

## Defaults

| Setting | Default | Meaning |
| --- | --- | --- |
| `egress.policy` | `fifo` | FIFO per output; choose the oldest eligible output head |
| `egress.link` | `defaults.link` | One start-rate budget shared across all LB outputs |
| DRR byte quantum | 1500 bytes | Equal credit per eligible flow visit; fixed in this version |
| TX flow weight | 1 | Independent of backend routing weights |

`default` is an alias for `fifo`. The report and topology inspector show the
effective name. Unknown names fail validation. All WFQ flow weights are fixed at 1 in this
version; unequal TX weights have no declaration yet. Backend routing weights
remain independent.

These declarations preserve the existing FIFO behavior:

```lb-fragment context=balancer
egress 1GB
```

```lb-fragment context=balancer
egress {
    link 1GB
}
```

Leaving out `egress` also selects FIFO, using the default rate. A policy-only
block uses that same default rate:

```lb-fragment context=balancer
egress {
    policy drr
}
```

Declare either the shorthand or the block once. Timeline commands may change
`egress.link`; the policy remains fixed.

Native JSON stores the run-wide selector in
`fixed.loadBalancer.egressPolicy`. Omission and `"default"` normalize to
`"fifo"`; `"drr"` or `"wfq"` enables its corresponding selector. Each state's existing
`resources.loadBalancer.forwardingBitsPerSecond` stores the shared rate.

## Flow queues and byte service

DRR and WFQ group packets by the TCP `ClientKey` tuple and direction: toward a backend
or toward a client. Each flow keeps packet admission order. Multiple connections
to the same backend have separate flow queues. Keyless probes and callback
messages share one stable control traffic class per directed output, including
duplicates; they receive the same TX weight as a TCP flow.

For DRR, a visit adds 1500 bytes to the flow's deficit. Each transmitted packet consumes
its wire size from that credit. A flow can send more than one packet during a
visit, or carry unused credit to a later round when its next packet is larger.
Empty flows lose their credit. A busy output makes its flows temporarily
ineligible and freezes their credit. Other eligible outputs can use the budget.
Flow admission order breaks round-order ties deterministically.

For example, with persistent eligible backlog, 1000-byte packets in flow A and
500-byte packets in flow B produce the first DRR visits
`A B B B A A B B B`: each flow sends 3000 bytes. FIFO retains admission order,
so an earlier burst from A can precede every packet from B.

Fairness applies to byte service across currently eligible flow heads in the
selected scheduling domain. The shared profile has one global domain; the
separate profile has one per physical TX interface and alternates global-grant
opportunities between eligible interfaces. It does not promise byte fairness
between those two interfaces. Physical output rates, busy NICs or outputs, and
per-flow packet ordering still constrain service. It does not guarantee equal
end-to-end throughput across unequal physical paths. A flow whose next packet
targets a busy output keeps its FIFO order while unrelated flows proceed.

## WFQ reference service

Select WFQ with the same egress block:

```lb-fragment context=balancer
egress {
    link 1GB
    policy wfq
}
```

This is nonpreemptive finish-number scheduling with no extra latency bias,
following [Demers, Keshav and Shenker, section 2.2](https://people.eecs.berkeley.edu/~sylvia/cs268-2016/papers/FQ1989.pdf).
For packet length L, its finish label is
`F = max(previous flow finish, V(arrival)) + L / w`, with every TX weight
`w = 1`. In the shared profile, the reference clock V advances at the global
grant byte rate divided by the number of reference-active flows. In the separate
profile, each reference server instead uses its physical TX interface's byte
rate; the global grant constrains actual starts independently. Each reference
clock stops while its reference server is idle.

Reference backlog is separate from the physical packet FIFO: a packet sent by
the dispatcher can still await its reference finish. Reentry before that finish
retains the prior label; reentry after the reference drained starts from current
V. Clock updates split at reference flow completions and rate edits, using the
old rate up to the edit. Labels retain exact whole-byte quantities plus 64
fractional bits; each clock division rounds down by less than 2^-64 byte rounds.

The dispatcher chooses the smallest finish among physically ready flow heads.
Admission sequence breaks equal-label ties. Busy outputs retain their tags;
the reference clock progresses independently of physical eligibility. Returning
traffic can therefore catch up after an output becomes free. Assigned labels on
surviving packets are retained after a queue drop or output retirement; neither
a dequeue drop nor retirement spends a forwarding grant. Retiring a waiting tail
preserves reference service still owed by earlier forwarded packets.

The usual single-server GPS packetization bound does not apply to this
adaptation across independently blocked physical outputs. Its guarantee is
finish-label order among currently eligible heads, with FIFO inside each flow.
Labels add no transmission delay or extra physical resource.

## Compare the policies

With persistent eligible backlog, enqueue flow A's burst first (1000 bytes per
packet), then flow B's burst (500 bytes per packet). At 1 MB/s of shared grants,
using the default shared profile, the first 6000 bytes after a one-byte setup
grant are:

| Policy | First packet order | A bytes | B bytes |
| --- | --- | --- | --- |
| FIFO | A A A A A A | 6000 | 0 |
| DRR | A B B B A A B B B | 3000 | 3000 |
| WFQ, weights 1:1 | B A B B A B B A B | 3000 | 3000 |

The deterministic link tests check these service orders with both flows sharing
one output and using separate unconstrained outputs. The example compares
packet selection under backlog; TCP windows and unequal physical paths also
influence complete-transfer measurements.

## Capacity and compatibility

| Mechanism | FIFO | DRR / WFQ |
| --- | --- | --- |
| Backend selection and routing weights | Independent | Independent |
| TCP congestion control and ECN | Supported | Supported |
| Per-output waiting capacity and congestion signaling | Existing behavior | Same aggregate limits and admission |
| Shared forwarding rate and timeline changes | Supported | Supported |
| Physical output serialization, travel, loss and duplication | Existing behavior | Same physical links |
| Shared ingress FIFO and CPU queues | Unchanged | Unchanged |

All flow queues on one output share its existing waiting-packet capacity; they
do not add another buffer. Under `separate`, those queues also share their NIC's
aggregate capacity, with output capacity acting as a branch quota on the same
storage. A packet transmitting or traveling uses no waiting slot. `queue 0`
admits only an immediate start when the physical output, selected NIC if present,
and shared budget are available. Hard overflow drops packets even when ECN is
enabled. See [network queues](/docs/language/queues) for signaling and
[shared LB limits](/docs/language/shared-lb-limits) for rate accounting.

The egress policy block configures the existing shared start-rate budget. It
adds no physical resource. The separate interface profile explicitly adds its
NIC serializers and aggregate buffer limits before endpoint access links.
Equal weights, a fixed DRR quantum and eligible-head finish order are the
implemented guarantees. Unequal TX weights, client-level priorities and full
FQ-CoDel remain outside this profile; external validation is deferred.
