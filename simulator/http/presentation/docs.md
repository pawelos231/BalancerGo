# Observation projection

Converts simulation observations into detached snapshots, topology, inspection, and final reports. [projector.go](projector.go) maintains reusable topology definitions and live samples for [interactive delivery](../live/docs.md). CLI output and [result recording](../../internal/results/recording/docs.md) reuse these projections and the same [contract](../contract/docs.md), without starting HTTP or WebSockets.

Verification: [tests](tests/docs.md).
