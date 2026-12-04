# Weight control policies

Static, threshold, and feedback policies propose backend weights from detached delivered resource reports and probe results. [control-plane.go](control-plane.go) defines the policy boundary; [simulation](../experiment/simulation/docs.md) schedules decisions and validates their application. [Measurements](measurements/docs.md) supply observations separately from policy.

Verification: [tests](tests/docs.md).
