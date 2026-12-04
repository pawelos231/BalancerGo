import assert from 'node:assert/strict';
import test from 'node:test';
import { resolveControlPlane } from '../../../src/scenarios/control-plane.ts';
import { parseScenario, validateScenario } from '../../../src/scenarios/validation.ts';
import { scenarioFixture } from '../../scenario-fixture.ts';

function latencyScenario() {
  const scenario = scenarioFixture();
  scenario.fixed.controlPlane = { policy: 'latency-threshold' };
  scenario.states['0'].resources.loadBalancer.algorithm = 'weightedRoundRobin';
  return scenario;
}

// Selecting the policy resolves its parameters, while omitted/null input stays unchanged.
test('latency threshold resolves selected defaults and preserves sparse input', () => {
  const scenario = latencyScenario();
  for (const parameters of [undefined, null, {}, { highNanoseconds: null, reducedFactor: null }]) {
    Object.assign(scenario.fixed.controlPlane!, { latencyThreshold: parameters });
    const restored = parseScenario(JSON.stringify(scenario));
    assert.deepEqual(restored.fixed.controlPlane?.latencyThreshold, parameters);
    assert.deepEqual(resolveControlPlane(restored.fixed.controlPlane).latencyThreshold, {
      highNanoseconds: 50_000_000, lowNanoseconds: 20_000_000,
      highSamples: 3, lowSamples: 3, reducedFactor: 0.25,
    });
  }
  assert.equal(resolveControlPlane({ policy: 'static', latencyThreshold: null }).latencyThreshold, undefined);
});

// A hysteresis gap, bounded streaks and a unitless factor reject ambiguous or invalid rules.
test('latency threshold validates bounds and rejects parameters for the wrong policy', () => {
  for (const parameters of [
    { highNanoseconds: 20_000_000, lowNanoseconds: 20_000_000 },
    { lowNanoseconds: -1 }, { highSamples: 0 }, { lowSamples: 1_000_001 },
    { reducedFactor: -0.1 }, { reducedFactor: 1.1 }, { reducedFactor: NaN },
    { reducedFactor: '0.25' }, { unsupported: true },
  ]) {
    const scenario = latencyScenario();
    Object.assign(scenario.fixed.controlPlane!, { latencyThreshold: parameters });
    assert.throws(() => validateScenario(scenario), /fixed.controlPlane.latencyThreshold/);
  }
  const staticScenario = scenarioFixture();
  Object.assign(staticScenario.fixed, { controlPlane: { policy: 'static', latencyThreshold: {} } });
  assert.throws(() => validateScenario(staticScenario), /requires latency-threshold/);

  const exact = latencyScenario();
  exact.fixed.controlPlane!.latencyThreshold = {
    highNanoseconds: '9007199254740993', lowNanoseconds: 0,
    highSamples: 1, lowSamples: 1, reducedFactor: 0,
  };
  assert.deepEqual(parseScenario(JSON.stringify(exact)).fixed.controlPlane, exact.fixed.controlPlane);
});

// A later algorithm switch must still respect the controller's nonzero weight magnitudes.
test('adaptive weight control checks routing compatibility in every state while static stays unrestricted', () => {
  for (const algorithm of [
    'weightedRoundRobin', 'weightedLeastConnections', 'shortestExpectedDelay', 'neverQueue',
  ]) {
    const scenario = latencyScenario();
    scenario.states['0'].resources.loadBalancer.algorithm = algorithm;
    assert.doesNotThrow(() => validateScenario(scenario));
  }
  const scenario = latencyScenario();
  const later = structuredClone(scenario.states['0']);
  later.resources.loadBalancer.algorithm = 'roundRobin';
  scenario.states['1000000000'] = later;
  assert.throws(() => validateScenario(scenario), /states\["1000000000"\].resources.loadBalancer.algorithm: adaptive/);
  scenario.fixed.controlPlane = { policy: 'static' };
  assert.doesNotThrow(() => validateScenario(scenario));
});
