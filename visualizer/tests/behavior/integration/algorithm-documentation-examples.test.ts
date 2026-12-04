import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import verified from '../../../docs/examples/algorithms/verified-results.json' with { type: 'json' };
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { filterLibraryEntries } from '../../../src/scenarios/library.ts';
import { parseScenario } from '../../../src/scenarios/validation.ts';

const directory = new URL('../../../docs/examples/algorithms/', import.meta.url);
const source = (name: string) => readFileSync(new URL(`${name}.lb`, directory), 'utf8');
const expected = [
  ['round-robin', 'roundRobin', [6, 6]],
  ['weighted-round-robin', 'weightedRoundRobin', [3, 9]],
  ['random-routing', 'random', [4, 8]],
  ['least-connections', 'leastConnections', [6, 6]],
  ['weighted-least-connections', 'weightedLeastConnections', [3, 9]],
  ['power-of-two-choices', 'powerOfTwoChoices', [6, 6]],
  ['source-hashing', 'sourceHashing', [6, 6]],
  ['flow-hashing', 'flowHashing', [6, 6]],
  ['consistent-hashing', 'consistentHashing', [5, 7]],
  ['maglev', 'maglev', [8, 4]],
  ['shortest-expected-delay', 'shortestExpectedDelay', [3, 9]],
  ['never-queue', 'neverQueue', [3, 9]],
] as const;

// Normal tests protect the frozen evidence; the explicit native verifier reruns Go twice per fixture.
test('algorithm documentation freezes one complete, comparable measurement for each supported algorithm', () => {
  assert.equal(verified.schemaVersion, 1);
  assert.deepEqual(verified.fixtures.map(fixture => fixture.name), expected.map(([name]) => name));
  assert.match(verified.measurement.wireLoadDefinition, /one virtual second/);
  assert.match(verified.measurement.wireBytesInclude, /IPv4\/TCP headers/);
  const controls = expected.map(([name]) => {
    const compiled = compileScenario(source(name));
    compiled.states['0'].resources.loadBalancer.algorithm = 'roundRobin';
    return compiled;
  });
  for (const control of controls) assert.deepEqual(control, controls[0]);
});

for (const [name, algorithm, counts] of expected) {
  test(`${name}: docs-only source compiles to its exact native simulator input and measured controls`, () => {
    const scenario = compileScenario(source(name));
    assert.deepEqual(scenario, parseScenario(readFileSync(new URL(`${name}.json`, directory), 'utf8')));
    const initial = scenario.states['0'];
    const fixture = verified.fixtures.find(candidate => candidate.name === name)!;
    assert.equal(initial.resources.loadBalancer.algorithm, algorithm);
    assert.equal(fixture.algorithm, algorithm);
    assert.equal(fixture.sourceFile, `${name}.lb`);
    assert.equal(fixture.seed, scenario.fixed.execution.seed);
    assert.equal(fixture.windowSeconds, scenario.fixed.execution.durationNanoseconds / 1e9);
    assert.equal(fixture.clientCount, initial.workload.clientGroups[0].count);
    assert.equal(fixture.payloadBytesPerClient, initial.workload.clientGroups[0].stream.bytes);
    assert.equal(scenario.fixed.baseWeights?.policy, 'manual');
    assert.equal(scenario.fixed.execution.speed, 0);
    assert.equal(verified.measurement.windowSeconds, fixture.windowSeconds);
    assert.equal(verified.measurement.network.endpointBandwidthBitsPerSecond, scenario.fixed.network.defaults.bandwidthBitsPerSecond);
    assert.equal(verified.measurement.network.sharedBandwidthBitsPerSecond, initial.resources.loadBalancer.ingress.bandwidthBitsPerSecond);
    assert.equal(verified.measurement.network.sharedBandwidthBitsPerSecond, initial.resources.loadBalancer.forwardingBitsPerSecond);
    assert.equal(verified.measurement.network.packetTravelTimeNanoseconds, scenario.fixed.network.defaults.packetTravelTimeNanoseconds);
    assert.equal(verified.measurement.network.queueCapacity, scenario.fixed.network.defaults.queueCapacity);
    assert.equal(verified.measurement.mssBytes, scenario.fixed.tcp.mssBytes);
    assert.equal(verified.measurement.clientGapNanoseconds, initial.workload.clientGroups[0].clientGapNanoseconds);
    assert.equal(verified.measurement.delayedAckEnabled, scenario.fixed.tcp.delayedAck?.enabled);
    assert.ok([initial.resources.loadBalancer, ...initial.resources.backends].every(endpoint =>
      endpoint.host?.packetProcessingTimeNanoseconds === verified.measurement.cpuPacketTimeNanoseconds));
    assert.deepEqual(fixture.backends.map(backend => backend.assignedClients), counts);
    assert.deepEqual(fixture.backends.map(backend => backend.weight), [0.25, 0.75]);
    assert.match(fixture.scenarioSha256, /^[0-9a-f]{64}$/);
  });

  test(`${name}: measured link loads conserve both traffic directions and distinguish payload from wire bytes`, () => {
    const fixture = verified.fixtures.find(candidate => candidate.name === name)!;
    const payload = fixture.clientCount * fixture.payloadBytesPerClient;
    const sum = (values: number[]) => values.reduce((total, value) => total + value, 0);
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
      assert.ok(backend.lbToBackendWireBytes > backend.uniqueReceivedPayloadBytes);
      assert.ok(backend.backendToLbWireBytes > 0);
    }
    assert.equal(sum(fixture.backends.map(backend => backend.uniqueReceivedPayloadBytes)), payload);
    assert.equal(sum(fixture.backends.map(backend => backend.lbToBackendWireBytes)), fixture.wireBytes.lbToBackends);
    assert.equal(sum(fixture.backends.map(backend => backend.backendToLbWireBytes)), fixture.wireBytes.backendsToLb);
    assert.equal(fixture.wireBytes.clientsToLb, fixture.wireBytes.lbToBackends);
    assert.equal(fixture.wireBytes.lbToClients, fixture.wireBytes.backendsToLb);
    assert.equal(fixture.wireBytes.sharedIngressTotal, fixture.wireBytes.clientsToLb + fixture.wireBytes.backendsToLb);
    assert.equal(fixture.wireBytes.sharedEgressTotal, fixture.wireBytes.lbToBackends + fixture.wireBytes.lbToClients);
  });
}

test('verified algorithm documentation fixtures do not appear in the scenario library', () => {
  const entries = [...filterLibraryEntries('all', ''), ...filterLibraryEntries('diagnostics', '')];
  for (const [name] of expected) {
    assert.ok(entries.every(entry => entry.id !== name && entry.source !== source(name)));
  }
});
