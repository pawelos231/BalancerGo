# Backend selection

Routing strategies choose a backend from the load balancer's eligible candidates. Round robin, connection counts, weighted selection, and hashing share the contracts in [algorithms.go](algorithms.go); [capacity](capacity/docs.md) calculates nominal weights from configured resources.

Verification: [tests](tests/docs.md).
