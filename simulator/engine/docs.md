# Virtual event engine

Owns virtual time and the future-event queue. [engine.go](engine.go) schedules, cancels, and executes typed events with deterministic phase ordering; [hosts](../internal/host/docs.md), [network resources](../internal/network/docs.md), and [nodes](../nodes/docs.md) use it to model work.

Verification: [tests](tests/docs.md).
