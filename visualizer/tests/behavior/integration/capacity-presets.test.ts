import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { confirmCapacityWeights, type CapacityWeightConfirmation } from '../../../src/scenarios/apply.ts';
import { scenarioSourceFixture } from '../../scenario-sources.ts';
import { parseScenario } from '../../../src/scenarios/validation.ts';

const names = ['capacity-cpu-bottleneck', 'capacity-asymmetric-links', 'capacity-sampled-timeline'];

for (const name of names) {
  test(`${name}: canonical source and native JSON stay equivalent`, () => {
    const preset = scenarioSourceFixture(name);
    const source = readFileSync(new URL(`../../../../examples/capacity/${name}.lb`, import.meta.url), 'utf8');
    const document = readFileSync(new URL(`../../../../examples/capacity/${name}.json`, import.meta.url), 'utf8');
    assert.equal(preset.source, source);
    const scenario = compileScenario(source);
    assert.deepEqual(scenario, parseScenario(document));
    assert.equal(scenario.fixed.execution.durationNanoseconds, 180_000_000_000);
    assert.equal(scenario.fixed.execution.speed, 0);
    assert.equal(scenario.fixed.baseWeights?.policy, 'auto');
    assert.ok(Number(scenario.states['0'].workload.clientGroups[0].count) <= 12);

  });
}

test('capacity timeline preserves declarations while changing resources, membership and drain separately', async () => {
  const preset = scenarioSourceFixture('capacity-sampled-timeline');
  const scenario = compileScenario(preset.source);
  const states = Object.values(scenario.states);
  assert.deepEqual(states.map(state => state.resources.backends.length), [2, 3, 3]);
  assert.deepEqual(states.map(state => state.resources.backends[0].weight), [0, 0, 0]);
  assert.deepEqual(states.map(state => state.resources.backends[1].weight), [1, 1, 1]);
  assert.equal(states[0].resources.backends[0].host?.packetProcessingTimeProfile, 'cpu-cost');
  assert.equal(states[1].resources.backends[0].host?.cores, 3);
  assert.equal(states[2].resources.backends[0].host?.packetProcessingTimeNanoseconds, 50_000);
  assert.equal(states[2].resources.backends[0].host?.packetProcessingTimeProfile == null, true);
  assert.equal(states[2].resources.backends[1].administrativeState, 'drain');

  let confirmation: CapacityWeightConfirmation | null = null;
  const decision = confirmCapacityWeights({
    scenario, summary: { totalClients: 12, backendCount: 2, clientGroupCount: 1 },
  }, new AbortController().signal, prompt => { confirmation = prompt; });
  assert.equal(confirmation!.warnings.length, 6);
  assert.deepEqual(confirmation!.warnings.map(warning => warning.stateAtNanoseconds),
    ['0', '0', '60000000000', '60000000000', '120000000000', '120000000000']);
  confirmation!.respond(false);
  assert.equal(await decision, false);
});

test('CPU example offers sustained traffic above the slow backend CPU capacity', () => {
  const preset = scenarioSourceFixture('capacity-cpu-bottleneck');
  const scenario = compileScenario(preset.source);
  const clients = scenario.states['0'].workload.clientGroups[0];
  assert.equal(clients.count, 8);
  assert.equal(clients.network.toLoadBalancer.bandwidthBitsPerSecond, 80_000_000);
  assert.equal(clients.stream.bytes, 1_000_000_000);
  assert.deepEqual(scenario.states['0'].resources.backends.map(backend => backend.host?.cores), [1, 4]);
});
