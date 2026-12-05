# Links

Directed links, shared ingress inputs and forwarding outputs share one package
because their queues, transmission state and arrival slots cooperate directly.
They model serialization, travel, loss, duplication and congestion marking.

`NewAccessEgress` reuses ordinary output queues and physical serializers while
disabling the abstract LB forwarding grant. Direct-return access statistics are
owned by that separate dispatcher and never added to LB forwarding counters.
It adds no second serializer, waiting queue or forwarding timer.

Typed deliveries retain the canonical packet pointer and original endpoint owner.
Callback adapters remain convenience APIs. Randomness and timers keep their
existing virtual-time order.

- [link.go](link.go), [ingress.go](ingress.go) and [egress.go](egress.go) own the
  standalone, shared-input and forwarding-output queues.
- [queue-policy.go](queue-policy.go) validates congestion settings and selects
  admission or dequeue signals. [sojourn-threshold_test.go](sojourn-threshold_test.go)
  checks the same behavior across all three queue owners.
- [packet-delivery.go](packet-delivery.go) retains immutable packets, endpoint
  owners and each physical copy's ECN metadata.

Configuration, timing and counter semantics are documented in
[Network queues](../../../../visualizer/docs/language/queues.md).

`egress.go` owns admission, output waiting capacities and the shared forwarding
budget. `tx-policy.go` retains the historical FIFO selector; DRR and WFQ use
the FIFO storage and flow identity in `tx-flow.go`. `tx-drr.go` chooses byte
deficits; `tx-wfq.go` orders virtual finishes against a GPS reference clock.
`tx-wfq-ready.go` keeps flow-head heaps per output and one heap of ready outputs.
Physical links serialize the selected packet without a second waiting queue.

The optional separate-NIC profile adds [tx-interface.go](tx-interface.go)'s shared
physical serializer before each selected endpoint access link. The existing
flow queues supply its aggregate buffer; branch capacities are quotas on those
same packets. [tx-interface-scheduler.go](tx-interface-scheduler.go) gates two
independent qdiscs and alternates their global-grant opportunities. Opening a NIC
does not rebuild output heaps; [tx-drr-ready.go](tx-drr-ready.go) caches blocked
head counts by output while preserving DRR visits and credits.
[tx-interface-admission.go](tx-interface-admission.go) owns aggregate admission,
AQM and its canonical drop ledger. Branch/global counters mirror that ledger.

[tx-interface_test.go](tx-interface_test.go) checks actual NIC-to-access timing,
parallel interfaces, blocked branches, 50,000-flow readiness, AQM and rate edits.
