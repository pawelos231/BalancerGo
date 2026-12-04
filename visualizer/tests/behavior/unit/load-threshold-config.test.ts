import assert from 'node:assert/strict';
import test from 'node:test';
import { resolveControlPlane } from '../../../src/scenarios/control-plane.ts';
import { parseScenario, validateScenario } from '../../../src/scenarios/validation.ts';
import { scenarioFixture } from '../../scenario-fixture.ts';

function loadScenario() {
  const scenario = scenarioFixture();
  scenario.fixed.controlPlane = { policy: 'load-threshold' };
  scenario.states['0'].resources.loadBalancer.algorithm = 'weightedRoundRobin';
  return scenario;
}

// Selecting load control supplies defaults without filling the editable source document.
test('load threshold resolves sparse nullable parameters only for the selected policy', () => {
  const scenario = loadScenario();
  for (const parameters of [undefined, null, {}, { high: null, reducedFactor: null }]) {
    Object.assign(scenario.fixed.controlPlane!, { loadThreshold: parameters });
    const restored = parseScenario(JSON.stringify(scenario));
    assert.deepEqual(restored.fixed.controlPlane?.loadThreshold, parameters);
    assert.deepEqual(resolveControlPlane(restored.fixed.controlPlane).loadThreshold, {
      high: 0.8, low: 0.5, highSamples: 3, lowSamples: 3, reducedFactor: 0.25,
    });
  }
  assert.equal(resolveControlPlane({ policy: 'static', loadThreshold: null }).loadThreshold, undefined);
});

// Thresholds are fractions with a gap: 0.8 means 80%, not an 0.8 ms delay.
test('load threshold rejects invalid fractions, streak counts and nonselected blocks', () => {
  for (const parameters of [
    { high: 0.5, low: 0.5 }, { low: -0.1 }, { high: 1.1 },
    { high: NaN }, { low: Infinity }, { high: '0.8' },
    { highSamples: 0 }, { lowSamples: 1_000_001 },
    { reducedFactor: -0.1 }, { reducedFactor: 1.1 }, { reducedFactor: NaN },
    { unsupported: true },
  ]) {
    const scenario = loadScenario();
    Object.assign(scenario.fixed.controlPlane!, { loadThreshold: parameters });
    assert.throws(() => validateScenario(scenario), /fixed.controlPlane.loadThreshold/);
  }
  for (const policy of ['static', 'latency-threshold'] as const) {
    const scenario = loadScenario();
    scenario.fixed.controlPlane = { policy, loadThreshold: {} };
    assert.throws(() => validateScenario(scenario), /loadThreshold: requires load-threshold/);
  }
  const scenario = loadScenario();
  scenario.fixed.controlPlane!.latencyThreshold = {};
  assert.throws(() => validateScenario(scenario), /latencyThreshold: requires latency-threshold/);

  // Boundary fractions and exact integer strings are valid native values.
  scenario.fixed.controlPlane = {
    policy: 'load-threshold',
    loadThreshold: { high: 1, low: 0, highSamples: '1000000', lowSamples: 1, reducedFactor: 0 },
  };
  assert.deepEqual(parseScenario(JSON.stringify(scenario)).fixed.controlPlane, scenario.fixed.controlPlane);
});

// A later routing change must still use positive weight magnitudes.
test('load threshold checks weight-aware routing in every timeline state', () => {
  const scenario = loadScenario();
  for (const algorithm of [
    'weightedRoundRobin', 'weightedLeastConnections', 'shortestExpectedDelay', 'neverQueue',
  ]) {
    scenario.states['0'].resources.loadBalancer.algorithm = algorithm;
    assert.doesNotThrow(() => validateScenario(scenario));
  }
  const later = structuredClone(scenario.states['0']);
  later.resources.loadBalancer.algorithm = 'roundRobin';
  scenario.states['1000000000'] = later;
  assert.throws(() => validateScenario(scenario), /states\["1000000000"\].resources.loadBalancer.algorithm: adaptive/);
});
