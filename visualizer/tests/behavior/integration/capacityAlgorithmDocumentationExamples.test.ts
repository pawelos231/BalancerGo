import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import evidence from '../../../docs/examples/algorithms/capacity/verified-results.json' with { type: 'json' };
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { filterLibraryEntries } from '../../../src/scenarios/library.ts';
import { parseScenario } from '../../../src/scenarios/validation.ts';

const directory = new URL('../../../docs/examples/algorithms/capacity/', import.meta.url);
const source = (name: string) => readFileSync(new URL(`${name}.lb`, directory), 'utf8');
const expected = [
  ['weighted-round-robin', 'weightedRoundRobin'],
  ['weighted-least-connections', 'weightedLeastConnections'],
  ['shortest-expected-delay', 'shortestExpectedDelay'],
  ['never-queue', 'neverQueue'],
] as const;
const cores = [1, 2, 3, 4, 6];
const counts = [4, 8, 12, 16, 24];
const sum = (values: number[]) => values.reduce((total, value) => total + value, 0);

// Same CPUs, links and senders: only the four weight-aware selection rules change.
test('capacity documentation examples share one five-backend experiment without manual weights', () => {
  assert.equal(evidence.schemaVersion, 1);
  assert.deepEqual(evidence.fixtures.map(fixture => fixture.name), expected.map(([name]) => name));
  assert.match(evidence.measurement.weightDefinition, /not measured throughput/);
  const comparable = expected.map(([name]) => {
    const scenario = compileScenario(source(name));
    assert.equal(scenario.fixed.baseWeights?.policy, 'auto');
    assert.ok(scenario.states['0'].resources.backends.every(backend => backend.weight === undefined));
    assert.deepEqual(scenario.states['0'].resources.backends.map(backend => backend.host?.cores), cores);
    scenario.states['0'].resources.loadBalancer.algorithm = 'weightedRoundRobin';
    return scenario;
  });
  for (const scenario of comparable) assert.deepEqual(scenario, comparable[0]);
});

for (const [name, algorithm] of expected) {
  // The frozen JSON is the exact native input produced by the authored example.
  test(`${name}: capacity source, native configuration and recorded controls agree`, () => {
    const scenario = compileScenario(source(name));
    const nativeInput = parseScenario(readFileSync(new URL(`${name}.json`, directory), 'utf8'));
    const fixture = evidence.fixtures.find(candidate => candidate.name === name)!;
    const initial = scenario.states['0'];
    assert.deepEqual(scenario, nativeInput);
    assert.equal(initial.resources.loadBalancer.algorithm, algorithm);
    assert.equal(fixture.algorithm, algorithm);
    // The recorded experiment keeps its original policy spelling; only input syntax changed.
    assert.equal(fixture.weightPolicy, 'capacity');
    assert.equal(fixture.sourceFile, `${name}.lb`);
    assert.equal(fixture.seed, scenario.fixed.execution.seed);
    assert.equal(fixture.windowSeconds, scenario.fixed.execution.durationNanoseconds / 1e9);
    assert.equal(fixture.clientCount, initial.workload.clientGroups[0].count);
    assert.equal(fixture.payloadBytesPerClient, initial.workload.clientGroups[0].stream.bytes);
    assert.equal(fixture.windowSeconds, evidence.measurement.windowSeconds);
    assert.equal(scenario.fixed.execution.speed, 0);
    assert.equal(scenario.fixed.tcp.mssBytes, evidence.measurement.mssBytes);
    assert.equal(scenario.fixed.tcp.delayedAck?.enabled, evidence.measurement.delayedAckEnabled);
    assert.equal(initial.workload.clientGroups[0].clientGapNanoseconds, evidence.measurement.clientGapNanoseconds);
    assert.equal(scenario.fixed.network.defaults.bandwidthBitsPerSecond,
      evidence.measurement.network.endpointBandwidthBitsPerSecond);
    assert.equal(initial.resources.loadBalancer.ingress.bandwidthBitsPerSecond,
      evidence.measurement.network.sharedBandwidthBitsPerSecond);
    assert.equal(initial.resources.loadBalancer.host?.packetProcessingTimeNanoseconds,
      evidence.measurement.loadBalancerCpuPacketTimeNanoseconds);
    assert.ok(initial.resources.backends.every(backend => backend.host?.packetProcessingTimeNanoseconds
      === evidence.measurement.backendCpuPacketTimeNanoseconds));
    assert.match(fixture.scenarioSha256, /^[0-9a-f]{64}$/);
  });

  // Native CPU limits 10k..60k segments/s normalize to 1/6..1, producing 4/8/12/16/24 mappings.
  test(`${name}: measured default-to-capacity weights and both traffic directions are conserved`, () => {
    const fixture = evidence.fixtures.find(candidate => candidate.name === name)!;
    const payload = fixture.clientCount * fixture.payloadBytesPerClient;
    assert.deepEqual(fixture.backends.map(backend => backend.assignedClients), counts);
    assert.deepEqual(fixture.backends.map(backend => backend.cpuCores), cores);
    assert.deepEqual(fixture.backends.map(backend => backend.weight), cores.map(() => 1));
    assert.deepEqual(fixture.backends.map(backend => backend.weightExplicit), cores.map(() => false));
    assert.deepEqual(fixture.backends.map(backend => backend.effectiveWeight), cores.map(count => count / 6));
    assert.deepEqual(fixture.backends.map(backend => backend.estimatedSegmentsPerSecond), cores.map(count => count * 10_000));
    assert.deepEqual(fixture.delivery, {
      successfulClients: fixture.clientCount,
      uniqueReceivedPayloadBytes: payload,
      ackConfirmedPayloadBytes: payload,
      retransmissions: 0,
      packetLoss: 0,
      queueDrops: 0,
    });
    for (const backend of fixture.backends) {
      assert.equal(backend.uniqueReceivedPayloadBytes, backend.assignedClients * fixture.payloadBytesPerClient);
      assert.equal(backend.ackConfirmedPayloadBytes, backend.uniqueReceivedPayloadBytes);
      assert.equal(backend.cpuPacketTimeNanoseconds, evidence.measurement.backendCpuPacketTimeNanoseconds);
      assert.ok(backend.lbToBackendWireBytes > backend.uniqueReceivedPayloadBytes);
      assert.ok(backend.backendToLbWireBytes > 0);
    }
    assert.equal(sum(fixture.backends.map(backend => backend.uniqueReceivedPayloadBytes)), payload);
    assert.equal(sum(fixture.backends.map(backend => backend.lbToBackendWireBytes)), fixture.wireBytes.lbToBackends);
    assert.equal(sum(fixture.backends.map(backend => backend.backendToLbWireBytes)), fixture.wireBytes.backendsToLb);
    assert.equal(fixture.wireBytes.clientsToLb, fixture.wireBytes.lbToBackends);
    assert.equal(fixture.wireBytes.lbToClients, fixture.wireBytes.backendsToLb);
    assert.equal(fixture.wireBytes.sharedIngressTotal, fixture.wireBytes.clientsToLb + fixture.wireBytes.backendsToLb);
    assert.equal(fixture.wireBytes.sharedEgressTotal, fixture.wireBytes.lbToClients + fixture.wireBytes.lbToBackends);
  });
}

// These are explanatory evidence, separate from runnable presets in the library.
test('capacity documentation examples stay outside the scenario library', () => {
  const entries = [...filterLibraryEntries('all', ''), ...filterLibraryEntries('diagnostics', '')];
  for (const [name] of expected) assert.ok(entries.every(entry => entry.source !== source(name)));
});
