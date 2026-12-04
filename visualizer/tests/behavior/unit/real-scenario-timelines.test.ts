import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { projectPlannedTopology } from '../../../src/scenarios/planned-topology.ts';
import { scenarioSourceFixture } from '../../scenario-sources.ts';

// Drain leaves the old backend online for its existing transfers, then powers it down.
test('IPVS replacement preview separates admission from physical availability', () => {
  const scenario = compileScenario(scenarioSourceFixture('ipvs-rolling-update').source);
  const initial = projectPlannedTopology(scenario, 0n);
  const draining = projectPlannedTopology(scenario, 4_000_000_000n);
  const stopped = projectPlannedTopology(scenario, 8_000_000_000n);
  const oldDuringDrain = draining.backends.find(backend => backend.id === 'api-0')!;
  const oldAfterShutdown = stopped.backends.find(backend => backend.id === 'api-0')!;

  assert.equal(initial.backends.length, 2);
  assert.equal(draining.backends.length, 3);
  assert.equal(oldDuringDrain.administrativeState, 'drain');
  assert.equal(oldDuringDrain.physicalAvailable, true);
  assert.equal(oldAfterShutdown.physicalAvailable, false);
  assert.equal(draining.backends.find(backend => backend.id === 'api-2')?.physicalAvailable, true);

  // These long transfers start before drain and need more than two seconds on their access links.
  const longTransfers = initial.clientGroups.find(group => group.id === 'long-lived')!;
  const minimumTransferTime = BigInt(longTransfers.stream.bytes) * 8n * 1_000_000_000n
    / BigInt(longTransfers.network.toLoadBalancer.bandwidthBitsPerSecond);
  assert.equal(longTransfers.startAtNanoseconds, 2_000_000_000);
  assert.ok(minimumTransferTime > 2_000_000_000n);
  assert.ok(minimumTransferTime < 6_000_000_000n);
  assert.deepEqual(draining.clientGroups.find(group => group.id === 'long-lived'), longTransfers);
  assert.equal(draining.clientGroups.find(group => group.id === 'burst')?.startAtNanoseconds, 4_000_000_000);
});

// Only one CPU changes; links and routing stay fixed so they cannot explain the capacity dip.
test('noisy-neighbor preview reduces one CPU and keeps arrivals running after recovery', () => {
  const scenario = compileScenario(scenarioSourceFixture('knapsacklb-noisy-neighbor').source);
  const initial = projectPlannedTopology(scenario, 0n);
  const reduced = projectPlannedTopology(scenario, 300_000_000n);
  const restored = projectPlannedTopology(scenario, 700_000_000n);

  assert.equal(initial.backends.length, 4);
  assert.deepEqual(initial.backends.map(backend => backend.host.cores), [2, 2, 2, 2]);
  assert.deepEqual(reduced.backends.map(backend => backend.host.cores), [1, 2, 2, 2]);
  assert.deepEqual(restored.backends.map(backend => backend.host.cores), [2, 2, 2, 2]);
  assert.deepEqual(reduced.loadBalancer, initial.loadBalancer);
  assert.deepEqual(restored.loadBalancer, initial.loadBalancer);

  for (const backend of reduced.backends) {
    assert.equal(backend.host.packetProcessingTimeNanoseconds, 10_000);
    assert.equal(backend.host.queueCapacity, 128);
    assert.equal(backend.network.fromLoadBalancer.bandwidthBitsPerSecond, 10_000_000_000);
  }

  const arrivals = restored.clientGroups.find(group => group.id === 'arrivals')!;
  const lastArrival = BigInt(arrivals.startAtNanoseconds)
    + (BigInt(arrivals.count) - 1n) * BigInt(arrivals.clientGapNanoseconds);
  assert.equal(lastArrival, 830_000_000n);
});
