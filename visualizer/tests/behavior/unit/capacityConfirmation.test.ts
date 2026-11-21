import assert from 'node:assert/strict';
import { getEventListeners } from 'node:events';
import test from 'node:test';
import { confirmCapacityWeights, type CapacityWeightConfirmation } from '../../../src/scenarios/apply.ts';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import type { ValidatedScenario } from '../../../src/scenarios/types.ts';
import { fixtureBackends, scenarioFixture } from '../../scenarioFixture.ts';

function candidate(): ValidatedScenario {
  const scenario = scenarioFixture();
  scenario.fixed.weights = { policy: 'capacity' };
  scenario.states['0'].resources.backends = fixtureBackends(2);
  scenario.states['0'].resources.backends[0].weight = 1;
  scenario.states['9007199254740993'] = structuredClone(scenario.states['0']);
  scenario.states['9007199254740993'].resources.backends[1].weight = 0;
  return { scenario, summary: { totalClients: 0, backendCount: 2, clientGroupCount: 0 } };
}

function presenter() {
  let current: CapacityWeightConfirmation | null = null;
  return {
    present: (confirmation: CapacityWeightConfirmation | null) => { current = confirmation; },
    get current() { return current; },
  };
}

test('confirmation waits for a decision and includes every explicit weight with server metadata preferred', async () => {
  const result = candidate();
  const reported = {
    code: 'manual_weight_ignored' as const,
    backendId: 'backend-1', stateAtNanoseconds: '0',
    path: 'states["0"].resources.backends[0].weight', declaredWeight: 1,
  };
  result.warnings = [reported];
  const dialog = presenter();
  const controller = new AbortController();
  const decision = confirmCapacityWeights(result, controller.signal, dialog.present);
  const prompt = dialog.current!;
  assert.equal(prompt.warnings[0], reported);
  assert.deepEqual(prompt.warnings.map(warning => [warning.stateAtNanoseconds, warning.backendId, warning.declaredWeight]), [
    ['0', 'backend-1', 1],
    ['9007199254740993', 'backend-1', 1],
    ['9007199254740993', 'backend-2', 0],
  ]);
  let settled = false;
  void decision.then(() => { settled = true; });
  await Promise.resolve();
  assert.equal(settled, false);
  assert.equal(getEventListeners(controller.signal, 'abort').length, 1);

  prompt.respond(true);
  assert.equal(await decision, true);
  assert.equal(dialog.current, null);
  assert.equal(getEventListeners(controller.signal, 'abort').length, 0);
});

test('missing, empty or mismatched warning metadata cannot bypass a future explicit zero', async () => {
  for (const warnings of [undefined, [], [{
    code: 'manual_weight_ignored' as const, backendId: 'wrong', stateAtNanoseconds: '0',
    path: 'states["0"].resources.backends[0].weight', declaredWeight: 0.5,
  }]]) {
    const result = candidate();
    delete result.scenario.states['0'].resources.backends[0].weight;
    delete result.scenario.states['9007199254740993'].resources.backends[0].weight;
    result.warnings = warnings;
    const dialog = presenter();
    const decision = confirmCapacityWeights(result, new AbortController().signal, dialog.present);
    assert.equal(dialog.current?.warnings.length, 1);
    assert.equal(dialog.current?.warnings[0].declaredWeight, 0);
    dialog.current!.respond(false);
    assert.equal(await decision, false);
  }
});

test('manual policy and omitted or null weights proceed without opening a dialog', async () => {
  const manual = candidate();
  manual.scenario.fixed.weights = { policy: 'manual' };
  const implicit = candidate();
  for (const state of Object.values(implicit.scenario.states)) {
    delete state.resources.backends[0].weight;
    state.resources.backends[1].weight = null;
  }
  for (const result of [manual, implicit]) {
    const dialog = presenter();
    assert.equal(await confirmCapacityWeights(result, new AbortController().signal, dialog.present), true);
    assert.equal(dialog.current, null);
  }
});

test('cancel and unmount abort settle false, remove listeners and ignore stale dialog callbacks', async () => {
  const dialog = presenter();
  const cancelledController = new AbortController();
  const cancelled = confirmCapacityWeights(candidate(), cancelledController.signal, dialog.present);
  const oldPrompt = dialog.current!;
  oldPrompt.respond(false);
  assert.equal(await cancelled, false);
  assert.equal(getEventListeners(cancelledController.signal, 'abort').length, 0);

  const unmountedController = new AbortController();
  const unmounted = confirmCapacityWeights(candidate(), unmountedController.signal, dialog.present);
  const newPrompt = dialog.current;
  oldPrompt.respond(true);
  assert.equal(dialog.current, newPrompt);
  unmountedController.abort();
  assert.equal(await unmounted, false);
  assert.equal(dialog.current, null);
  assert.equal(getEventListeners(unmountedController.signal, 'abort').length, 0);
  assert.equal(await confirmCapacityWeights(candidate(), unmountedController.signal, dialog.present), false);
  assert.equal(dialog.current, null);
});

test('a confirmed but superseded or aborted operation cannot publish the candidate', async () => {
  for (const invalidate of ['abort', 'supersede']) {
    const controller = new AbortController();
    let current = controller;
    let applied = false;
    const dialog = presenter();
    const operation = (async () => {
      if (!await confirmCapacityWeights(candidate(), controller.signal, dialog.present)) return;
      if (controller.signal.aborted || current !== controller) return;
      applied = true;
    })();
    dialog.current!.respond(true);
    if (invalidate === 'abort') controller.abort();
    else current = new AbortController();
    await operation;
    assert.equal(applied, false);
  }
});

test('compiled candidates pass through the same confirmation boundary without modifying native JSON', async () => {
  const source = 'weights manual\nrun 1s\nbalancer lb {}\nbackend api-0 { weight 0 }';
  const scenario = compileScenario(source);
  // Capacity syntax arrives separately; the Apply boundary accepts native compiler output.
  scenario.fixed.weights = { policy: 'capacity' };
  const before = JSON.stringify(scenario);
  const dialog = presenter();
  const decision = confirmCapacityWeights({ scenario, summary: candidate().summary }, new AbortController().signal, dialog.present);
  assert.equal(dialog.current?.warnings[0].backendId, 'api-0');
  assert.equal(dialog.current?.warnings[0].declaredWeight, 0);
  dialog.current!.respond(true);
  assert.equal(await decision, true);
  assert.equal(JSON.stringify(scenario), before);
});
