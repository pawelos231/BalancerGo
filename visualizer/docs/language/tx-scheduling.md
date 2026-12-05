# TX scheduling

## Summary

The LB chooses outgoing packets with `fifo` or `drr`. Configure the selector
inside `egress`; it applies to traffic toward both clients and backends for the
whole run. Ingress keeps its existing FIFO queues.

## On this page

- [Choose a policy](#choose-a-policy)
- [Defaults](#defaults)
- [Flow queues and byte service](#flow-queues-and-byte-service)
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
effective name. Unknown names fail validation. WFQ is reserved for the next
implementation stage and is currently rejected.

These declarations preserve the existing FIFO behavior:

```lb-fragment context=balancer
egress 1GB
```

```lb-fragment context=balancer
egress { link 1GB }
```

Leaving out `egress` also selects FIFO, using the default rate. A policy-only
block, `egress { policy drr }`, uses that same default rate. Declare either the
shorthand or the block once. Timeline commands may change `egress.link`; the
policy remains fixed.

Native JSON stores the run-wide selector in
`fixed.loadBalancer.egressPolicy`. Omission and `"default"` normalize to
`"fifo"`; `"drr"` enables DRR. Each state's existing
`resources.loadBalancer.forwardingBitsPerSecond` stores the shared rate.

## Flow queues and byte service

DRR groups packets by the TCP `ClientKey` tuple and direction: toward a backend
or toward a client. Each flow keeps packet admission order. Multiple connections
to the same backend have separate flow queues. Keyless probes and callback
messages share one stable control traffic class per directed output, including
duplicates; they receive the same quantum as a TCP flow.

A visit adds 1500 bytes to the flow's deficit. Each transmitted packet consumes
its wire size from that credit. A flow can send more than one packet during a
visit, or carry unused credit to a later round when its next packet is larger.
Empty flows lose their credit. A busy output makes its flows temporarily
ineligible and freezes their credit. Other eligible outputs can use the budget.
Flow admission order breaks round-order ties deterministically.

For example, with persistent eligible backlog, 1000-byte packets in flow A and
500-byte packets in flow B produce the first DRR visits
`A B B B A A B B B`: each flow sends 3000 bytes. FIFO retains admission order,
so an earlier burst from A can precede every packet from B.

Fairness applies to byte grants across currently eligible flow heads in the
shared dispatcher. Physical output rates, periods when an output is busy, and
per-flow packet ordering still constrain service. It does not guarantee equal
end-to-end throughput across unequal physical paths. A flow whose next packet
targets a busy output keeps its FIFO order while unrelated flows proceed.

## Capacity and compatibility

| Mechanism | FIFO | DRR |
| --- | --- | --- |
| Backend selection and routing weights | Independent | Independent |
| TCP congestion control and ECN | Supported | Supported |
| Per-output waiting capacity and congestion signaling | Existing behavior | Same aggregate limits and admission |
| Shared forwarding rate and timeline changes | Supported | Supported |
| Physical output serialization, travel, loss and duplication | Existing behavior | Same physical links |
| Shared ingress FIFO and CPU queues | Unchanged | Unchanged |

All flow queues on one output share its existing waiting-packet capacity; they
do not add another buffer. A packet transmitting or traveling uses no waiting
slot. `queue 0` admits only an immediate start when the physical output and the
shared budget are available. Hard overflow drops packets even when ECN is
enabled. See [network queues](/docs/language/queues) for signaling and
[shared LB limits](/docs/language/shared-lb-limits) for rate accounting.

The egress block configures the existing shared start-rate budget. It creates
no additional physical link, serialization delay, or queue.
