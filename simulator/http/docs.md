# HTTP and frontend communication

[Server](server/docs.md) exposes HTTP routes and WebSockets. [Live](live/docs.md) coordinates interactive sessions, and [presentation](presentation/docs.md) turns observations into snapshots, topology, inspection, and reports. [Contract](contract/docs.md) defines the detached values exchanged at these boundaries.

CLI output and stored-result recording reuse presentation and contract values. Placing them here groups external formats with frontend communication; it does not make CLI execution depend on a running HTTP service. Application startup remains in [internal/app](../internal/app/docs.md), and persistence remains in [internal/results](../internal/results/docs.md).
