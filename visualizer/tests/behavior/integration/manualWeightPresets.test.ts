import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { scenarioPresets } from '../../../src/scenarios/presets.ts';
import { parseScenario } from '../../../src/scenarios/validation.ts';

const names = ['manual-weights', 'timeline-manual-weights'];

// Every new library source is the published example and compiles to its native file exactly.
for (const name of names) {
  test(`${name}: library source and canonical JSON stay in sync`, () => {
    const preset = scenarioPresets.find(preset => preset.id === name)!;
    const source = readFileSync(new URL(`../../../../examples/weights/${name}.lb`, import.meta.url), 'utf8');
    const document = readFileSync(new URL(`../../../../examples/weights/${name}.json`, import.meta.url), 'utf8');
    assert.equal(preset.source, source);

    const compiled = compileScenario(source);
    assert.deepEqual(compiled, parseScenario(document));
    assert.equal(compiled.fixed.execution.durationNanoseconds, 180_000_000_000);
    assert.equal(compiled.fixed.execution.speed, 1);
    assert.deepEqual(compiled.fixed.weights, { policy: 'manual' });
  });
}

// Defaults and explicit 1 are different declarations, even though their values match.
test('manual weight preset keeps zero and fractional declarations', () => {
  const preset = scenarioPresets.find(preset => preset.id === 'manual-weights')!;
  const backends = compileScenario(preset.source).states['0'].resources.backends;
  assert.equal(Object.hasOwn(backends[0], 'weight'), false);
  assert.deepEqual(backends.map(backend => backend.weight), [undefined, 1, 0.25, 0]);
});

// Changing admission weights leaves both backend identities and future arrivals intact.
test('timeline weight preset swaps admission and then restores the default', () => {
  const preset = scenarioPresets.find(preset => preset.id === 'timeline-manual-weights')!;
  const scenario = compileScenario(preset.source);
  const states = Object.values(scenario.states);
  assert.deepEqual(states.map(state => state.resources.backends.map(backend => backend.weight)), [
    [1, 0], [0, 1], [null, 0.25],
  ]);
  for (const state of states) {
    assert.deepEqual(state.resources.backends.map(backend => backend.id), ['api-0', 'api-1']);
    assert.equal(state.workload.clientGroups[0].count, 12);
    assert.equal(state.workload.clientGroups[0].clientGapNanoseconds, 10_000_000_000);
  }
});
