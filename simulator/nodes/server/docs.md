# Backend servers

[server.go](server.go) owns availability, admission limits, CPU processing, probes, and resource reports. Its [TCP receiver](../../internal/network/protocols/tcp/receiver/docs.md) owns connection and payload state; the [balancer](../balancer/docs.md) delivers traffic and receives modeled replies.

[state.go](state.go) defines the detached `State` snapshot; [rate-limit-config.go](rate-limit-config.go) holds admission settings and counters.

Verification: [tests](tests/docs.md).
