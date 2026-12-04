import assert from 'node:assert/strict';
import test from 'node:test';
import { resolveControlPlane } from '../../../src/scenarios/control-plane.ts';
import { parseScenario, validateScenario } from '../../../src/scenarios/validation.ts';
import { scenarioFixture } from '../../scenario-fixture.ts';

// Omission and null select defaults without inserting settings into the document.
test('control plane preserves sparse input and resolves static virtual defaults', () => {
  assert.deepEqual(resolveControlPlane(), {
    policy: 'static', reportIntervalNanoseconds: 1_000_000_000, decisionClock: 'virtual',
    decisionIntervalNanoseconds: 0, freshnessWindowNanoseconds: 5_000_000_000,
  });
  for (const settings of [undefined, null, {}, { policy: null, decisionClock: null }]) {
    const scenario = scenarioFixture();
    if (settings !== undefined) scenario.fixed.controlPlane = settings;
    const restored = parseScenario(JSON.stringify(scenario));
    assert.deepEqual(restored.fixed.controlPlane, settings);
    assert.deepEqual(resolveControlPlane(settings), resolveControlPlane());
  }
});

// Large virtual intervals stay exact; they can legitimately outlast a short experiment.
test('control plane retains exact duration strings and validates real clock cadence', () => {
  const scenario = scenarioFixture();
  scenario.fixed.controlPlane = {
    policy: 'static', decisionClock: 'real', decisionIntervalNanoseconds: 100_000_000,
    reportIntervalNanoseconds: '9007199254740993', freshnessWindowNanoseconds: 2_000_000_000,
  };
  assert.deepEqual(parseScenario(JSON.stringify(scenario)).fixed.controlPlane, scenario.fixed.controlPlane);

  for (const invalid of [
    { policy: 'rl' }, { decisionClock: 'automatic' }, { reportIntervalNanoseconds: 0 },
    { freshnessWindowNanoseconds: -1 }, { decisionIntervalNanoseconds: -1 },
    { decisionClock: 'real' }, { decisionClock: 'real', decisionIntervalNanoseconds: 0 },
  ]) {
    const input = scenarioFixture();
    Object.assign(input.fixed, { controlPlane: invalid });
    assert.throws(() => validateScenario(input), /fixed.controlPlane/);
  }
});

// Unsupported policy parameters and fields cannot silently affect a different controller.
test('control plane rejects unsupported fields and invalid integer shapes', () => {
  for (const invalid of [
    { target: 0.8 }, { reportIntervalNanoseconds: 0.5 },
    { reportIntervalNanoseconds: '9223372036854775808' },
  ]) {
    const scenario = scenarioFixture();
    Object.assign(scenario.fixed, { controlPlane: invalid });
    assert.throws(() => validateScenario(scenario), /fixed.controlPlane/);
  }
});
