# Observation recording

Samples the world at execution observation boundaries, copies selected metric values, and buffers bounded batches for a background writer. [manager.go](manager.go) coordinates run progress and finalization; [storage](../storage/docs.md) performs persistence outside virtual model execution.

Verification: [tests](tests/docs.md).
