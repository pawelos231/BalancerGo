import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { checkLanguageSource } from '../../../src/scenario-language/diagnostics.ts';
import { ScenarioApi } from '../../../src/scenarios/api.ts';
import { resolvedCapacityFixture } from '../../capacity-fixture.ts';

const base = 'run 30s\nbalancer lb { algo wrr }\nbackend api-0 {}';

// The DSL keeps factors unitless and maps every policy parameter to the native contract.
test('latency-threshold compiles its sparse nullable parameters and rejects incompatible routing', () => {
  const scenario = compileScenario(`control_plane {
    policy latency-threshold
    latency-threshold {
        high 20ms
        low 10ms
        high-samples 2
        low-samples 3
        reduced-factor 0.25
    }
}
${base}`);
  assert.deepEqual(scenario.fixed.controlPlane, {
    policy: 'latency-threshold', latencyThreshold: {
      highNanoseconds: 20_000_000, lowNanoseconds: 10_000_000,
      highSamples: 2, lowSamples: 3, reducedFactor: 0.25,
    },
  });
  for (const source of [
    `control_plane { policy static latency-threshold {} }\n${base}`,
    `control_plane { policy latency-threshold }\n${base}\nat 1s { set balancer algo rr }`,
    `control_plane { policy latency-threshold latency-threshold { reduced-factor 25% } }\n${base}`,
  ]) assert.ok(checkLanguageSource(source), source);
  assert.equal(checkLanguageSource(`control_plane { policy latency-threshold latency-threshold null }\n${base}`), null);
});

// The selected resolved block must be complete and match the request; static must not return it.
test('API verifies selected latency threshold settings rather than accepting unsupported response parameters', async () => {
  const scenario = compileScenario(`control_plane { policy latency-threshold }\n${base}`);
  const resolved = resolvedCapacityFixture(scenario);
  resolved.fixed.baseWeights = { policy: 'manual' };
  const response = { scenario, resolved, summary: { totalClients: 0, backendCount: 1, clientGroupCount: 0 } };
  const api = new ScenarioApi('http://backend.test', async () => Response.json(response));
  assert.deepEqual((await api.validate(scenario)).resolved, resolved);

  for (const edit of [
    (value: typeof response) => { delete value.resolved.fixed.controlPlane.latencyThreshold; },
    (value: typeof response) => { value.resolved.fixed.controlPlane.latencyThreshold!.highSamples = 1; },
    (value: typeof response) => { value.resolved.fixed.controlPlane.latencyThreshold!.reducedFactor = 0.5; },
  ]) {
    const malformed = structuredClone(response);
    edit(malformed);
    const invalidApi = new ScenarioApi('http://backend.test', async () => Response.json(malformed));
    await assert.rejects(invalidApi.validate(scenario), /unexpected response/);
  }
  const staticResponse = structuredClone(response);
  staticResponse.scenario.fixed.controlPlane = { policy: 'static' };
  staticResponse.resolved.fixed.controlPlane.policy = 'static';
  const invalidStatic = new ScenarioApi('http://backend.test', async () => Response.json(staticResponse));
  await assert.rejects(invalidStatic.validate(staticResponse.scenario), /unexpected response/);
});
