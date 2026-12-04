# Event engine

Source: [BenchmarkReceiverEventReuse](../../simulator/engine/tests/performance/event-reuse_test.go).

This isolates the recurring lifecycle of an event:

```text
RunUntil -> remove the earliest heap entry -> release its event slot
         -> dispatch to a reused receiver -> schedule one replacement
```

Two sub-benchmarks keep a fixed window of **1** or **128** future events.
The receiver, queue setup and initial warmup happen before the timer. Each
operation executes one event and schedules one replacement. Final assertions
check the receiver count and that the event window remains full.

From `simulator`, on any supported Go platform:

```powershell
go test ./engine/tests/performance '-run=^$' `
  '-bench=^BenchmarkReceiverEventReuse$' '-benchmem' '-count=3'
```

Read `ns/op`, `B/op` and `allocs/op` as cost per **execute + reschedule** pair.
This includes heap maintenance, event storage, receiver dispatch and `RunUntil`;
it is not a measurement of `moveRootDown` alone. It does not create TCP clients,
links, hosts, a browser or database work.

Use this to check a scheduler optimization locally, then confirm its effect in
[packet flow](../packet-flow/README.md). One queued event and 128 queued events
exercise different amounts of heap work; neither represents every topology.
Comparisons require the same Go version and runtime settings.
