# Client workloads

[client.go](client.go) schedules finite or ongoing streams and SYN probes; workload files define payload sizes and timing. The client delegates connection state, packet windows, and retransmission to the [TCP sender](../../internal/network/protocols/tcp/sender/docs.md), while [simulation](../../internal/experiment/simulation/docs.md) creates and observes clients.

Verification: [tests](tests/docs.md).
