import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { checkLanguageSource } from '../../../src/scenario-language/diagnostics.ts';
import { ScenarioApi } from '../../../src/scenarios/api.ts';
import { resolvedCapacityFixture } from '../../capacity-fixture.ts';

const base = 'run 30s\nbalancer lb { algo wrr }\nbackend api-0 {}';

// Pressure, smoothing and the lower bound use fractions; report timing still has a time unit.
test('load-feedback compiles its sparse parameters and rejects invalid units or policy combinations', () => {
  const source = `control_plane {
    policy load-feedback
    report-interval 500ms
    load-feedback {
        target-pressure 0.7
        smoothing 0.2
        minimum-factor 0.1
    }
}
${base}`;
  const scenario = compileScenario(source);
  assert.deepEqual(scenario.fixed.controlPlane, {
    policy: 'load-feedback', reportIntervalNanoseconds: 500_000_000,
    loadFeedback: { targetPressure: 0.7, smoothing: 0.2, minimumFactor: 0.1 },
  });
  scenario.fixed.controlPlane!.loadFeedback!.smoothing = 1;
  assert.equal(compileScenario(source).fixed.controlPlane!.loadFeedback!.smoothing, 0.2);

  for (const invalid of [
    `control_plane { policy static load-feedback {} }\n${base}`,
    `control_plane { policy load-feedback load-threshold {} }\n${base}`,
    `control_plane { policy load-feedback load-feedback { target-pressure 70% } }\n${base}`,
    `control_plane { policy load-feedback load-feedback { target-pressure 0 } }\n${base}`,
    `control_plane { policy load-feedback load-feedback { smoothing 0 } }\n${base}`,
    `control_plane { policy load-feedback }\n${base}\nat 1s { set balancer algo rr }`,
  ]) assert.ok(checkLanguageSource(invalid), invalid);
  assert.equal(checkLanguageSource(`control_plane {
    policy load-feedback
    load-feedback { target-pressure null smoothing null minimum-factor null }
}\n${base}`), null);
});

// The backend response must fill all selected defaults and omit another policy's parameters.
test('API validates complete load feedback parameters and selected-only response blocks', async () => {
  const scenario = compileScenario(`control_plane { policy load-feedback load-feedback null }\n${base}`);
  const resolved = resolvedCapacityFixture(scenario);
  resolved.fixed.baseWeights = { policy: 'manual' };
  const response = { scenario, resolved, summary: { totalClients: 0, backendCount: 1, clientGroupCount: 0 } };
  const api = new ScenarioApi('http://backend.test', async () => Response.json(response));
  assert.deepEqual((await api.validate(scenario)).resolved, resolved);

  for (const edit of [
    (value: typeof response) => { delete value.resolved.fixed.controlPlane.loadFeedback; },
    (value: typeof response) => { value.resolved.fixed.controlPlane.loadFeedback!.targetPressure = 0.8; },
    (value: typeof response) => { value.resolved.fixed.controlPlane.loadFeedback!.smoothing = 0.5; },
    (value: typeof response) => { value.resolved.fixed.controlPlane.loadFeedback!.minimumFactor = 0.5; },
    (value: typeof response) => {
      value.resolved.fixed.controlPlane.latencyFeedback = {
        referenceNanoseconds: 20_000_000, smoothing: 0.2, minimumFactor: 0.1,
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
