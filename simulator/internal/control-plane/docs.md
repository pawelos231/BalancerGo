# Weight control policies

Static, threshold, and feedback policies propose backend weights from detached delivered resource reports and probe results. [control-plane.go](control-plane.go) defines the policy boundary; [simulation](../experiment/simulation/docs.md) schedules decisions and validates their application. [Measurements](measurements/docs.md) supply observations separately from policy.

Health observations remain in `Backend.Probe`; latency policies consume the
separate `Backend.LatencyProbe` and `LatencyProbeFresh` values. Dedicated latency
attempts use the controller's report interval and a fixed one-second timeout.
Health checks retain their own interval, timeout and availability thresholds.
The virtual decision interval defaults to zero, reacting to a delivered required
result; positive decision intervals schedule decisions independently of sampling.

Verification: [tests](tests/docs.md).
