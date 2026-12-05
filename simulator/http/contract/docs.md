# External value contracts

Detached JSON values define commands, snapshots, inspection, CLI reports, lifecycle, and stored-result responses. CLI, [live delivery](../live/docs.md), [presentation](../presentation/docs.md), and [storage](../../internal/results/storage/docs.md) share these formats without exposing mutable simulation objects.

Verification: [tests](tests/docs.md).

[interfaces.go](interfaces.go) nests client/backend RX/TX resources consistently
across definitions, samples, expanded topology, inspection and native results.
The shared profile omits these optional fields; the separate profile omits the
shared physical ingress view. Interface queue integrals are packet-nanoseconds.
