import assert from 'node:assert/strict';
import test from 'node:test';
import { parseScenario, validateScenario } from '../../../src/scenarios/validation.ts';
import { fixtureBackends, scenarioFixture } from '../../scenario-fixture.ts';

// Omission, explicit one and zero stay different in the admitted JSON document.
test('manual weights preserve declarations without inserting defaults', () => {
  const scenario = scenarioFixture();
  scenario.states['0'].resources.backends = fixtureBackends(4);
  const backends = scenario.states['0'].resources.backends;
  backends[1].weight = 0;
  backends[2].weight = 1;
  backends[3].weight = null;

  const absentPolicy = parseScenario(JSON.stringify(scenario));
  assert.equal(Object.hasOwn(absentPolicy.fixed, 'baseWeights'), false);
  assert.equal(Object.hasOwn(absentPolicy.states['0'].resources.backends[0], 'weight'), false);
  assert.deepEqual(absentPolicy.states['0'].resources.backends.map(backend => backend.weight), [
    undefined, 0, 1, null,
  ]);

  // A null policy block also selects defaults; manual can be stated explicitly.
  for (const weights of [null, { policy: 'manual' as const }]) {
    scenario.fixed.baseWeights = weights;
    const parsed = parseScenario(JSON.stringify(scenario));
    assert.deepEqual(parsed.fixed.baseWeights, weights);
  }
});

// Future states receive the same checks as the initial state, before Start is allowed.
test('manual weights reject invalid values in a late state', () => {
  for (const weight of [-0.01, 1.01, NaN, Infinity, -Infinity, '0.5', true]) {
    const scenario = scenarioFixture();
    const later = structuredClone(scenario.states['0']);
    later.resources.backends = fixtureBackends(1);
    Object.assign(later.resources.backends[0], { weight });
    scenario.states['1000000000'] = later;

    assert.throws(() => validateScenario(scenario), /states\["1000000000"\].*weight/);
  }
});

// An empty or unknown policy must never silently select a supported policy.
test('manual weights reject unsupported or missing policies', () => {
  for (const weights of [{}, { policy: '' }, { policy: 'unknown' }, { policy: 'capacity' }]) {
    const scenario = scenarioFixture();
    Object.assign(scenario.fixed, { baseWeights: weights });
    assert.throws(() => validateScenario(scenario), /fixed.baseWeights.policy: must be manual/);
  }
});
