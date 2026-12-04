# Virtual CPU hosts

Models CPU cores, queued work, processing costs, and changing availability. [host.go](host.go) admits packet and control work on the same virtual resource, while typed work stores keep each [node](../../nodes/docs.md) responsible for its pending state.

Verification: [tests](tests/docs.md).
