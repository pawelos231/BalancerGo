import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { checkLanguageSource } from '../../../src/scenario-language/diagnostics.ts';
import { ScenarioApi } from '../../../src/scenarios/api.ts';
import { resolvedCapacityFixture } from '../../capacity-fixture.ts';

const base = 'run 30s\nbalancer lb { algo wrr }\nbackend api-0 {}';

// A reference has a time unit, while the smoothing step and lower bound are fractions.
test('latency-feedback compiles its sparse parameters with their correct units', () => {
  const source = `control_plane {
    policy latency-feedback
    latency-feedback {
        reference 10ms
        smoothing 0.2
        minimum-factor 0.1
    }
}
${base}`;
  const scenario = compileScenario(source);
  assert.deepEqual(scenario.fixed.controlPlane, {
    policy: 'latency-feedback',
    latencyFeedback: { referenceNanoseconds: 10_000_000, smoothing: 0.2, minimumFactor: 0.1 },
  });
  scenario.fixed.controlPlane!.latencyFeedback!.smoothing = 1;
  assert.equal(compileScenario(source).fixed.controlPlane!.latencyFeedback!.smoothing, 0.2);

  for (const invalid of [
    `control_plane { policy static latency-feedback {} }\n${base}`,
    `control_plane { policy latency-feedback load-threshold {} }\n${base}`,
    `control_plane { policy latency-feedback latency-feedback { reference 0s } }\n${base}`,
    `control_plane { policy latency-feedback latency-feedback { smoothing 20% } }\n${base}`,
    `control_plane { policy latency-feedback latency-feedback { smoothing 0 } }\n${base}`,
    `control_plane { policy latency-feedback }\n${base}\nat 1s { set balancer algo rr }`,
  ]) assert.ok(checkLanguageSource(invalid), invalid);
  assert.equal(checkLanguageSource(`control_plane {
    policy latency-feedback
    latency-feedback { reference null smoothing null minimum-factor null }
}\n${base}`), null);
});

// The authoritative response must match the selected block, including inherited defaults.
test('API verifies complete latency feedback settings and rejects nonselected response blocks', async () => {
  const scenario = compileScenario(`control_plane { policy latency-feedback latency-feedback null }\n${base}`);
  const resolved = resolvedCapacityFixture(scenario);
  resolved.fixed.baseWeights = { policy: 'manual' };
  const response = { scenario, resolved, summary: { totalClients: 0, backendCount: 1, clientGroupCount: 0 } };
  const api = new ScenarioApi('http://backend.test', async () => Response.json(response));
  assert.deepEqual((await api.validate(scenario)).resolved, resolved);

  for (const edit of [
    (value: typeof response) => { delete value.resolved.fixed.controlPlane.latencyFeedback; },
    (value: typeof response) => { value.resolved.fixed.controlPlane.latencyFeedback!.referenceNanoseconds = 1; },
    (value: typeof response) => { value.resolved.fixed.controlPlane.latencyFeedback!.smoothing = 0.5; },
    (value: typeof response) => { value.resolved.fixed.controlPlane.latencyFeedback!.minimumFactor = 0.5; },
    (value: typeof response) => {
      value.resolved.fixed.controlPlane.loadThreshold = {
        high: 0.8, low: 0.5, highSamples: 3, lowSamples: 3, reducedFactor: 0.25,
      };
    },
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
