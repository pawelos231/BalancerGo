# HTTP and WebSockets

[server.go](server.go) mounts scenario, topology, inspection, metrics, and stored-result routes; the hub exchanges commands and published snapshots over WebSockets. Service interfaces connect these I/O boundaries to [live coordination](../live/docs.md), using [contract values](../contract/docs.md).

Verification: [tests](tests/docs.md).
