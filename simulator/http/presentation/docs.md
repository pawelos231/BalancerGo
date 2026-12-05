# Observation projection

Converts simulation observations into detached snapshots, topology, inspection, and final reports. [projector.go](projector.go) maintains reusable topology definitions and live samples for [interactive delivery](../live/docs.md). CLI output and [result recording](../../internal/results/recording/docs.md) reuse these projections and the same [contract](../contract/docs.md), without starting HTTP or WebSockets.

Verification: [tests](tests/docs.md).

[interfaces.go](interfaces.go) projects the selected profile's four physical
resources without adding graph nodes or duplicating the shared forwarding
limit. [interfaces_test.go](interfaces_test.go) checks live, aggregate, inspection
and native-result projections and preserved virtual queue accounting.
