import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { projectPlannedTopology } from '../../../src/scenarios/plannedTopology.ts';
import { scenarioPresets } from '../../../src/scenarios/presets.ts';

// Check the actual library source, including inherited links in every timeline state.
test('LVS/GridFTP preset separates measured backend rates from the assumed access limits', () => {
  const preset = scenarioPresets.find(entry => entry.id === 'lvs-gridftp-burst-scaleout')!;
  const scenario = compileScenario(preset.source);
  const initial = projectPlannedTopology(scenario, 0n);
  const burst = projectPlannedTopology(scenario, 20_000_000n);
  const expanded = projectPlannedTopology(scenario, 40_000_000n);

  assert.equal(preset.category, 'real-scenarios');
  assert.match(preset.description, /our extensions/);
  assert.equal(scenario.fixed.execution.durationNanoseconds, 500_000_000);
  assert.equal(scenario.fixed.execution.speed, 0.01);
  assert.equal(scenario.fixed.execution.snapshotIntervalNanoseconds, 100_000_000);
  assert.equal(initial.backends.length, 6);
  assert.equal(burst.backends.length, 6);
  assert.equal(expanded.backends.length, 12);

  for (const state of [initial, burst, expanded]) {
    assert.equal(state.loadBalancer.ingress.bandwidthBitsPerSecond, 1_000_000_000_000);
    assert.equal(state.loadBalancer.forwardingBitsPerSecond, 1_000_000_000_000);
    assert.equal(state.loadBalancer.host.packetProcessingTimeNanoseconds, 0);

    for (const backend of state.backends) {
      assert.equal(backend.network.toLoadBalancer.bandwidthBitsPerSecond, 10_000_000_000);
      assert.equal(backend.network.fromLoadBalancer.bandwidthBitsPerSecond, 10_000_000_000);
      assert.equal(backend.host.cores, 8);
      assert.equal(backend.host.packetProcessingTimeNanoseconds, 0);
    }

    for (const group of state.clientGroups) {
      assert.equal(group.network.toLoadBalancer.bandwidthBitsPerSecond, 100_000_000);
      assert.equal(group.network.fromLoadBalancer.bandwidthBitsPerSecond, 100_000_000);
      assert.equal(group.stream.bytes, 1_048_576);
    }
  }

  assert.deepEqual(burst.clientGroups.map(group => [group.id, group.count]), [
    ['baseline', 1000],
    ['burst', 1000],
    ['arrivals', 3000],
  ]);

  // Paced births cross the 40 ms scale-out; new backends must have new work to accept.
  const arrivals = expanded.clientGroups.find(group => group.id === 'arrivals')!;
  const lastArrival = BigInt(arrivals.startAtNanoseconds)
    + (BigInt(arrivals.count) - 1n) * BigInt(arrivals.clientGapNanoseconds);
  assert.equal(lastArrival, 79_980_000n);
  assert.deepEqual(expanded.backends.slice(0, 6), initial.backends);
});
