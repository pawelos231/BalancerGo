import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { projectPlannedTopology } from '../../../src/scenarios/planned-topology.ts';
import { scenarioPresets } from '../../../src/scenarios/presets.ts';

const preset = scenarioPresets.find(entry => entry.id === 'l4-burst-hour')!;
const scenario = compileScenario(preset.source);
const minute = 60_000_000_000n;

// The pool stays fixed so CPU overload, rather than failures or topology changes, explains losses.
test('hourly stress preset isolates unequal backend CPU capacity from fast network links', () => {
  assert.equal(preset.category, 'real-scenarios');
  assert.equal(preset.documentationPath, '/docs/real-scenarios/l4-burst-hour');
  assert.match(preset.description, /Synthetic stress test/);
  assert.equal(scenario.fixed.execution.durationNanoseconds, 3_600_000_000_000);
  assert.equal(scenario.fixed.execution.speed, 0);
  assert.equal(scenario.fixed.tcp.congestionControl?.mode, 'newReno');
  assert.equal(scenario.fixed.tcp.sackEnabled, true);

  for (const timestamp of Object.keys(scenario.states)) {
    const topology = projectPlannedTopology(scenario, BigInt(timestamp));
    assert.equal(topology.loadBalancer.algorithm, 'roundRobin');
    assert.equal(topology.loadBalancer.host.packetProcessingTimeNanoseconds, 0);
    assert.equal(topology.loadBalancer.forwardingBitsPerSecond, 1_000_000_000_000);
    assert.equal(topology.loadBalancer.ingress.bandwidthBitsPerSecond, 1_000_000_000_000);
    assert.deepEqual(topology.backends.map(backend => backend.host.cores), [1, 1, 2, 4]);

    for (const backend of topology.backends) {
      assert.equal(backend.host.packetProcessingTimeNanoseconds, 1_000_000);
      assert.equal(backend.host.queueCapacity, 64);
      assert.equal(backend.physicalAvailable, true);
      for (const link of [backend.network.toLoadBalancer, backend.network.fromLoadBalancer]) {
        assert.equal(link.bandwidthBitsPerSecond, 10_000_000_000);
        assert.equal(link.queueCapacity, 4096);
        assert.equal(link.lossRate, 0);
      }
    }
  }
});

// Every wave adds 256 finite transfers at once; the final two minutes have no new arrivals.
test('hourly traffic alternates six bounded bursts with sparse background arrivals', () => {
  const topology = projectPlannedTopology(scenario, 60n * minute);
  const bursts = topology.clientGroups.filter(group => group.id.startsWith('burst-'));
  assert.deepEqual(bursts.map(group => BigInt(group.startAtNanoseconds) / minute), [5n, 15n, 25n, 35n, 45n, 55n]);
  for (const group of bursts) {
    assert.equal(group.count, 256);
    assert.equal(group.clientGapNanoseconds, 0);
    assert.equal(group.stream.bytes, 524_288);
  }

  const baseline = topology.clientGroups.find(group => group.id === 'baseline')!;
  assert.equal(baseline.count, 696);
  assert.equal(baseline.stream.bytes, 65_536);
  const lastArrival = BigInt(baseline.startAtNanoseconds)
    + (BigInt(baseline.count) - 1n) * BigInt(baseline.clientGapNanoseconds);
  assert.equal(lastArrival, 3_475_000_000_000n);

  const clients = topology.clientGroups.reduce((total, group) => total + Number(group.count), 0);
  const bytes = topology.clientGroups.reduce((total, group) => total + BigInt(group.count) * BigInt(group.stream.bytes), 0n);
  assert.equal(clients, 2232);
  assert.equal(bytes, 850_919_424n);

  assert.equal(projectPlannedTopology(scenario, 5n * minute - 1n).clientGroups.length, 1);
  assert.equal(projectPlannedTopology(scenario, 5n * minute).clientGroups.length, 2);
});
