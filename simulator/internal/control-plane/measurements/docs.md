# Resource and probe measurements

Builds backend-local CPU and link counter deltas, time-weighted queue observations, and delivered probe/report values. [collector.go](collector.go) owns sampling baselines; [simulation](../../experiment/simulation/docs.md) models report collection and delivery using virtual resources. [Policies](../docs.md) consume these observations.

[health.go](health.go) defines probe messages and health-check settings shared by the LB and responding backends, independently of weight policies.

Verification: [tests](tests/docs.md).
