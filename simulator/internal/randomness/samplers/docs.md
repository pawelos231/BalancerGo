# Sampler selection

[samplers.go](samplers.go) prepares floating or whole-unit samplers for a validated profile family. It selects the implementation without choosing or consuming a random stream; [source](../source/docs.md) defines the caller-owned RNG boundary.

Verification: [tests](tests/docs.md).
