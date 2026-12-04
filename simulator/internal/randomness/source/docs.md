# Random source contracts

Small RNG and sampler interfaces connect prepared distributions to caller-owned random state. [rng.go](rng.go) requires uniform words; the [stream registry](../docs.md) supplies repeatable generators when the simulation draws.
