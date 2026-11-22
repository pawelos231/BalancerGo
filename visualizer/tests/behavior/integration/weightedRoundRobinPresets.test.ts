import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { scenarioPresets } from '../../../src/scenarios/presets.ts';
import { parseScenario } from '../../../src/scenarios/validation.ts';

const names = ['weighted-round-robin-manual', 'weighted-round-robin-capacity'];

for (const name of names) {
  test(`${name}: canonical source, library entry and native JSON stay equivalent`, () => {
    const preset = scenarioPresets.find(entry => entry.id === name)!;
    const source = readFileSync(new URL(`../../../../examples/weights/${name}.lb`, import.meta.url), 'utf8');
    const document = readFileSync(new URL(`../../../../examples/weights/${name}.json`, import.meta.url), 'utf8');
    assert.equal(preset.source, source);
    const scenario = compileScenario(source);
    assert.deepEqual(scenario, parseScenario(document));
    assert.equal(scenario.fixed.execution.durationNanoseconds, 180_000_000_000);
    assert.equal(scenario.fixed.execution.speed, 1);
    assert.equal(scenario.states['0'].resources.loadBalancer.algorithm, 'weightedRoundRobin');
    assert.equal(scenario.states['0'].workload.clientGroups[0].count, 12);
    assert.equal(scenario.states['0'].workload.clientGroups[0].clientGapNanoseconds, 2_000_000_000);
  });
}

test('manual WRR preset supplies fractional 1:3 weights and a zero-weight backend', () => {
  const preset = scenarioPresets.find(entry => entry.id === 'weighted-round-robin-manual')!;
  const scenario = compileScenario(preset.source);
  assert.equal(scenario.fixed.weights?.policy, 'manual');
  assert.deepEqual(scenario.states['0'].resources.backends.map(backend => backend.weight), [0.25, 0.75, 0]);
});

test('capacity WRR preset derives relative CPU weights without explicit declarations', () => {
  const preset = scenarioPresets.find(entry => entry.id === 'weighted-round-robin-capacity')!;
  const scenario = compileScenario(preset.source);
  assert.equal(scenario.fixed.weights?.policy, 'capacity');
  const backends = scenario.states['0'].resources.backends;
  assert.deepEqual(backends.map(backend => backend.host?.cores), [1, 3]);
  assert.ok(backends.every(backend => backend.host?.packetProcessingTimeNanoseconds === 100_000));
  assert.ok(backends.every(backend => !Object.hasOwn(backend, 'weight')));
  assert.equal(scenario.fixed.network.defaults.bandwidthBitsPerSecond, 800_000_000);
});
