import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { checkLanguageSource } from '../../../src/scenario-language/diagnostics.ts';
import { ScenarioApi } from '../../../src/scenarios/api.ts';
import { resolvedCapacityFixture } from '../../capacity-fixture.ts';

const base = 'run 30s\nbalancer lb { algo wrr }\nbackend api-0 {}';

// All pressure settings are unitless; the report interval keeps its time unit.
test('load-threshold compiles the selected sparse block and validates its units', () => {
  const scenario = compileScenario(`control_plane {
    policy load-threshold
    report-interval 500ms
    load-threshold {
        high 0.8
        low 0.5
        high-samples 2
        low-samples 3
        reduced-factor 0.25
    }
}
${base}`);
  assert.deepEqual(scenario.fixed.controlPlane, {
    policy: 'load-threshold', reportIntervalNanoseconds: 500_000_000,
    loadThreshold: { high: 0.8, low: 0.5, highSamples: 2, lowSamples: 3, reducedFactor: 0.25 },
  });
  for (const source of [
    `control_plane { policy static load-threshold {} }\n${base}`,
    `control_plane { policy load-threshold latency-threshold {} }\n${base}`,
    `control_plane { policy load-threshold load-threshold { high 80% } }\n${base}`,
    `control_plane { policy load-threshold load-threshold { low 0.9 } }\n${base}`,
    `control_plane { policy load-threshold }\n${base}\nat 1s { set balancer algo rr }`,
  ]) assert.ok(checkLanguageSource(source), source);
  assert.equal(checkLanguageSource(`control_plane {
    policy load-threshold
    load-threshold { high null low null }
}\n${base}`), null);
});

// The response must include every selected setting, without leaking another policy's block.
test('API validates selected load settings and rejects incomplete or mismatched responses', async () => {
  const scenario = compileScenario(`control_plane { policy load-threshold }\n${base}`);
  const resolved = resolvedCapacityFixture(scenario);
  resolved.fixed.baseWeights = { policy: 'manual' };
  const response = { scenario, resolved, summary: { totalClients: 0, backendCount: 1, clientGroupCount: 0 } };
  const api = new ScenarioApi('http://backend.test', async () => Response.json(response));
  assert.deepEqual((await api.validate(scenario)).resolved, resolved);

  for (const edit of [
    (value: typeof response) => { delete value.resolved.fixed.controlPlane.loadThreshold; },
    (value: typeof response) => { value.resolved.fixed.controlPlane.loadThreshold!.high = 0.9; },
    (value: typeof response) => { value.resolved.fixed.controlPlane.loadThreshold!.lowSamples = 1; },
    (value: typeof response) => { value.resolved.fixed.controlPlane.loadThreshold!.reducedFactor = 0.5; },
    (value: typeof response) => {
      value.resolved.fixed.controlPlane.latencyThreshold = {
        highNanoseconds: 50_000_000, lowNanoseconds: 20_000_000,
        highSamples: 3, lowSamples: 3, reducedFactor: 0.25,
      };
    },
  ]) {
    const malformed = structuredClone(response);
    edit(malformed);
    const invalidApi = new ScenarioApi('http://backend.test', async () => Response.json(malformed));
    await assert.rejects(invalidApi.validate(scenario), /unexpected response/);
  }

  // Explicit nulls are sparse request input; the resolved response still needs concrete fields.
  const sparse = compileScenario(`control_plane { policy load-threshold load-threshold null }\n${base}`);
  const sparseResponse = { ...response, scenario: sparse, resolved: resolvedCapacityFixture(sparse) };
  sparseResponse.resolved.fixed.baseWeights = { policy: 'manual' };
  const sparseApi = new ScenarioApi('http://backend.test', async () => Response.json(sparseResponse));
  assert.deepEqual((await sparseApi.validate(sparse)).scenario.fixed.controlPlane, sparse.fixed.controlPlane);
});
