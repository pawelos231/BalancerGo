# Balancer CPU work

[processor.go](processor.go) owns the shared virtual CPU and reusable packet, probe, report, and controller work stores. The parent [balancer](../../docs.md) dispatches completed work; the shared [host model](../../../../internal/host/docs.md) supplies scheduling and queue behavior.
