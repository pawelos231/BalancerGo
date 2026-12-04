# Interactive sessions

[service.go](service.go) starts HTTP, recording, and the interactive run controller. Session code admits commands, owns run lifecycle, executes the [world](../../internal/experiment/simulation/docs.md), and publishes [projected values](../presentation/docs.md) through [HTTP/WebSockets](../server/docs.md).
