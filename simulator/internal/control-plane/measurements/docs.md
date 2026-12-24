# Resource and probe measurements

Builds backend-local CPU and link counter deltas, time-weighted queue observations, and delivered probe/report values. [collector.go](collector.go) owns sampling baselines; [simulation](../../experiment/simulation/docs.md) models report collection and delivery using virtual resources. [Policies](../docs.md) consume these observations.

Health and dedicated latency probes use the same observation value type but keep
separate attempts, reply/timeout counters, caches and freshness. A latency timeout
does not update observed health. Both streams pay the existing CPU and physical
network costs; packets still in flight after a deadline retain those costs.

[health.go](health.go) defines probe messages and health-check settings shared by the LB and responding backends, independently of weight policies.

Verification: [tests](tests/docs.md).
