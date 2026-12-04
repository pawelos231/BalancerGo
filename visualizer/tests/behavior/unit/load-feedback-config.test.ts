import assert from 'node:assert/strict';
import test from 'node:test';
import { resolveControlPlane } from '../../../src/scenarios/control-plane.ts';
import { parseScenario, validateScenario } from '../../../src/scenarios/validation.ts';
import { scenarioFixture } from '../../scenario-fixture.ts';

function feedbackScenario() {
  const scenario = scenarioFixture();
  scenario.fixed.controlPlane = { policy: 'load-feedback' };
  scenario.states['0'].resources.loadBalancer.algorithm = 'weightedRoundRobin';
  return scenario;
}

// Defaults resolve into a separate object; the editable request keeps omissions and nulls.
test('load feedback resolves only selected defaults and isolates nested configurations', () => {
  const scenario = feedbackScenario();
  for (const parameters of [undefined, null, {}, { targetPressure: null, smoothing: null }]) {
    Object.assign(scenario.fixed.controlPlane!, { loadFeedback: parameters });
    const restored = parseScenario(JSON.stringify(scenario));
    assert.deepEqual(restored.fixed.controlPlane?.loadFeedback, parameters);
    assert.deepEqual(resolveControlPlane(restored.fixed.controlPlane).loadFeedback, {
      targetPressure: 0.7, smoothing: 0.2, minimumFactor: 0.1,
    });
  }
  const first = resolveControlPlane(scenario.fixed.controlPlane);
  first.loadFeedback!.smoothing = 1;
  assert.equal(resolveControlPlane(scenario.fixed.controlPlane).loadFeedback!.smoothing, 0.2);
  assert.equal(resolveControlPlane({ policy: 'static', loadFeedback: null }).loadFeedback, undefined);
});

// Target pressure and smoothing must be positive fractions; the minimum fraction may be zero.
test('load feedback validates its pressure, smoothing and minimum fraction', () => {
  for (const parameters of [
    { targetPressure: 0 }, { targetPressure: -0.1 }, { targetPressure: 1.1 }, { targetPressure: NaN },
    { smoothing: 0 }, { smoothing: 1.1 }, { smoothing: Infinity },
    { minimumFactor: -0.1 }, { minimumFactor: 1.1 }, { minimumFactor: NaN },
    { targetPressure: '0.7' }, { target: 0.7 },
  ]) {
    const scenario = feedbackScenario();
    Object.assign(scenario.fixed.controlPlane!, { loadFeedback: parameters });
    assert.throws(() => validateScenario(scenario), /fixed.controlPlane.loadFeedback/);
  }
  for (const policy of ['static', 'latency-threshold', 'load-threshold', 'latency-feedback'] as const) {
    const scenario = feedbackScenario();
    scenario.fixed.controlPlane = { policy, loadFeedback: {} };
    assert.throws(() => validateScenario(scenario), /loadFeedback: requires load-feedback/);
  }
  const scenario = feedbackScenario();
  scenario.fixed.controlPlane!.latencyFeedback = {};
  assert.throws(() => validateScenario(scenario), /latencyFeedback: requires latency-feedback/);

  scenario.fixed.controlPlane = {
    policy: 'load-feedback', loadFeedback: { targetPressure: 1, smoothing: 1, minimumFactor: 0 },
  };
  assert.deepEqual(parseScenario(JSON.stringify(scenario)).fixed.controlPlane, scenario.fixed.controlPlane);
});

// The controller needs algorithms that use positive weight magnitudes, including after a timeline edit.
test('load feedback checks compatible routing in every state', () => {
  const scenario = feedbackScenario();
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
