# Performance verification

Benchmark entry points measure event execution, packet flow, full-model throughput,
and application boundaries. The [benchmark catalog on `every`](https://github.com/pawelos231/BalancerGo/tree/every/benchmarks)
explains the maintained runners. Root `scripts/` and `benchmarks/` are tracked
only on `every`; Go benchmark sources inside `simulator/` remain shared.
Model-specific measurements stay beside [simulation](../../internal/experiment/simulation/docs.md)
and [engine](../../engine/docs.md).
