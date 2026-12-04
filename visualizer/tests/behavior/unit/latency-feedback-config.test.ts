import assert from 'node:assert/strict';
import test from 'node:test';
import { resolveControlPlane } from '../../../src/scenarios/control-plane.ts';
import { parseScenario, validateScenario } from '../../../src/scenarios/validation.ts';
import { scenarioFixture } from '../../scenario-fixture.ts';

function feedbackScenario() {
  const scenario = scenarioFixture();
  scenario.fixed.controlPlane = { policy: 'latency-feedback' };
  scenario.states['0'].resources.loadBalancer.algorithm = 'weightedRoundRobin';
  return scenario;
}

// Null and omission retain defaults, without filling in the editable source.
test('latency feedback resolves selected defaults and keeps nested configurations independent', () => {
  const scenario = feedbackScenario();
  for (const parameters of [undefined, null, {}, { referenceNanoseconds: null, smoothing: null }]) {
    Object.assign(scenario.fixed.controlPlane!, { latencyFeedback: parameters });
    const restored = parseScenario(JSON.stringify(scenario));
    assert.deepEqual(restored.fixed.controlPlane?.latencyFeedback, parameters);
    assert.deepEqual(resolveControlPlane(restored.fixed.controlPlane).latencyFeedback, {
      referenceNanoseconds: 20_000_000, smoothing: 0.2, minimumFactor: 0.1,
    });
  }

  const first = resolveControlPlane(scenario.fixed.controlPlane);
  first.latencyFeedback!.smoothing = 1;
  assert.equal(resolveControlPlane(scenario.fixed.controlPlane).latencyFeedback!.smoothing, 0.2);
  assert.equal(resolveControlPlane({ policy: 'static', latencyFeedback: null }).latencyFeedback, undefined);
});

// A zero smoothing factor would never respond, while a reference RTT must be positive.
test('latency feedback validates its reference, smoothing and minimum fraction', () => {
  for (const parameters of [
    { referenceNanoseconds: 0 }, { referenceNanoseconds: -1 },
    { smoothing: 0 }, { smoothing: -0.1 }, { smoothing: 1.1 }, { smoothing: NaN },
    { minimumFactor: -0.1 }, { minimumFactor: 1.1 }, { minimumFactor: Infinity },
    { smoothing: '0.2' }, { targetNanoseconds: 20_000_000 },
  ]) {
    const scenario = feedbackScenario();
    Object.assign(scenario.fixed.controlPlane!, { latencyFeedback: parameters });
    assert.throws(() => validateScenario(scenario), /fixed.controlPlane.latencyFeedback/);
  }
  for (const policy of ['static', 'latency-threshold', 'load-threshold'] as const) {
    const scenario = feedbackScenario();
    scenario.fixed.controlPlane = { policy, latencyFeedback: {} };
    assert.throws(() => validateScenario(scenario), /latencyFeedback: requires latency-feedback/);
  }
  const scenario = feedbackScenario();
  scenario.fixed.controlPlane!.loadThreshold = {};
  assert.throws(() => validateScenario(scenario), /loadThreshold: requires load-threshold/);

  scenario.fixed.controlPlane = {
    policy: 'latency-feedback',
    latencyFeedback: { referenceNanoseconds: '9007199254740993', smoothing: 1, minimumFactor: 0 },
  };
  assert.deepEqual(parseScenario(JSON.stringify(scenario)).fixed.controlPlane, scenario.fixed.controlPlane);
});

// Even a later routing change must keep using the controller's positive weight magnitudes.
test('latency feedback checks weight-aware routing in every timeline state', () => {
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
