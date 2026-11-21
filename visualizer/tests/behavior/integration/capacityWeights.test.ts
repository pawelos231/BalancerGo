import assert from 'node:assert/strict';
import test from 'node:test';
import { ScenarioApi } from '../../../src/scenarios/api.ts';
import { requireCapacityWeightConfirmation } from '../../../src/scenarios/apply.ts';
import { validateEditorDocument } from '../../../src/scenarios/editor.ts';
import { parseScenario, validateScenario } from '../../../src/scenarios/validation.ts';
import { resolvedCapacityFixture } from '../../capacityFixture.ts';
import { fixtureBackends, fixtureClientGroup, scenarioFixture } from '../../scenarioFixture.ts';

function capacityScenario() {
  const scenario = scenarioFixture();
  scenario.fixed.weights = { policy: 'capacity' };
  scenario.states['0'].resources.backends = fixtureBackends(2);
  scenario.states['9007199254740993'] = structuredClone(scenario.states['0']);
  return scenario;
}

test('native capacity policy preserves omitted, null, zero and one declarations across states', () => {
  const scenario = capacityScenario();
  scenario.states['0'].resources.backends[1].weight = null;
  const later = scenario.states['9007199254740993'].resources.backends;
  later[0].weight = 0;
  later[1].weight = 1;
  const parsed = parseScenario(JSON.stringify(scenario));
  assert.equal(parsed.fixed.weights?.policy, 'capacity');
  assert.deepEqual(Object.values(parsed.states).flatMap(state => state.resources.backends.map(backend => backend.weight)),
    [undefined, null, 0, 1]);

  const unknown = JSON.parse(JSON.stringify(scenario));
  unknown.fixed.weights.formula = 'client-side';
  assert.throws(() => validateScenario(unknown), /fixed.weights.formula: unknown field/);
});

test('capacity rejects backend initial selection in every state while client selection stays supported', () => {
  const scenario = capacityScenario();
  scenario.fixed.randomProfiles = {
    choice: { kind: 'constant', unit: 'number', value: '0' },
  };
  const selection = { distribution: 'choice', profiles: ['old-profile'] };
  const client = fixtureClientGroup('clients', 1);
  client.network.initialProfileSelection = selection;
  scenario.states['0'].workload.clientGroups = [client];
  assert.doesNotThrow(() => validateScenario(scenario));

  for (const at of ['0', '9007199254740993']) {
    const edited = structuredClone(scenario);
    edited.states[at].resources.backends[1].network.initialProfileSelection = selection;
    assert.throws(() => validateScenario(edited), error => (
      error instanceof Error && error.message.includes(`states["${at}"].resources.backends[1].network.initialProfileSelection`)
    ));
    edited.fixed.weights = { policy: 'manual' };
    assert.doesNotThrow(() => validateScenario(edited));
  }
});

test('validation retains authoritative capacity settings and structured all-state warnings', async () => {
  const scenario = capacityScenario();
  scenario.states['0'].resources.backends[0].weight = 0;
  scenario.states['9007199254740993'].resources.backends[1].weight = 1;
  const resolved = resolvedCapacityFixture(scenario);
  const warnings = [
    { code: 'manual_weight_ignored', backendId: 'backend-1', stateAtNanoseconds: '0',
      path: 'states["0"].resources.backends[0].weight', declaredWeight: 0 },
    { code: 'manual_weight_ignored', backendId: 'backend-2', stateAtNanoseconds: '9007199254740993',
      path: 'states["9007199254740993"].resources.backends[1].weight', declaredWeight: 1 },
  ];
  const summary = { totalClients: 0, backendCount: 2, clientGroupCount: 0 };
  const response = { scenario, resolved, warnings, summary };
  const api = new ScenarioApi('http://backend.test', async () => Response.json(response));
  const result = await api.validate(scenario);
  assert.deepEqual(result, response);
  assert.equal(result.resolved?.states[0].backends[0].weight, 0);
  assert.equal(result.resolved?.states[0].backends[0].effectiveWeight, 0.37);

  for (const warning of [
    { ...warnings[0], code: 'unknown' },
    { ...warnings[0], stateAtNanoseconds: 0 },
    { ...warnings[0], stateAtNanoseconds: '01' },
    { ...warnings[0], declaredWeight: 2 },
    { ...warnings[0], path: null },
  ]) {
    const invalid = new ScenarioApi('http://backend.test', async () => Response.json({ ...response, warnings: [warning] }));
    await assert.rejects(invalid.validate(scenario), /unexpected response/);
  }
  const malformed = structuredClone(response);
  delete malformed.resolved.states[0].backends[0].effectiveWeight;
  const invalid = new ScenarioApi('http://backend.test', async () => Response.json(malformed));
  await assert.rejects(invalid.validate(scenario), /unexpected response/);
});

test('Apply requires confirmation for any explicit capacity weight even when warnings are absent', async () => {
  const previous = scenarioFixture();
  const previousJSON = JSON.stringify(previous);
  const sourceDraft = '# source comments and unfinished edits';
  const scenario = capacityScenario();
  scenario.states['9007199254740993'].resources.backends[0].weight = 0;
  const jsonDraft = JSON.stringify(scenario, null, 2);
  const state = { applied: previous, jsonDraft, sourceDraft, started: false };
  const before = structuredClone(state);
  const api = new ScenarioApi('http://backend.test', async () => Response.json({
    scenario, resolved: resolvedCapacityFixture(scenario),
    summary: { totalClients: 0, backendCount: 2, clientGroupCount: 0 },
  }));

  await assert.rejects(async () => {
    const result = await validateEditorDocument(state.jsonDraft, api, new AbortController().signal);
    requireCapacityWeightConfirmation(result.scenario);
    state.applied = result.scenario;
    state.jsonDraft = '';
    state.sourceDraft = '';
  }, /requires confirmation/);
  assert.deepEqual(state, before);
  assert.equal(JSON.stringify(previous), previousJSON);

  for (const weight of [0, 1, 0.5]) {
    scenario.states['9007199254740993'].resources.backends[0].weight = weight;
    assert.throws(() => requireCapacityWeightConfirmation(scenario), /requires confirmation/);
  }
  scenario.states['9007199254740993'].resources.backends[0].weight = null;
  assert.doesNotThrow(() => requireCapacityWeightConfirmation(scenario));
  scenario.fixed.weights = { policy: 'manual' };
  scenario.states['9007199254740993'].resources.backends[0].weight = 0;
  assert.doesNotThrow(() => requireCapacityWeightConfirmation(scenario));
});
