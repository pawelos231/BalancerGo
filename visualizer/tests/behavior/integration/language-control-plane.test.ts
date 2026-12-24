import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { checkLanguageSource } from '../../../src/scenario-language/diagnostics.ts';
import { ScenarioApi } from '../../../src/scenarios/api.ts';
import { resolveControlPlane } from '../../../src/scenarios/control-plane.ts';
import { parseScenario } from '../../../src/scenarios/validation.ts';
import { resolvedCapacityFixture } from '../../capacity-fixture.ts';

const base = 'run 30s\nbalancer lb {}\nbackend api-0 {}';

// Compiling settings changes only the fixed block; source omissions stay absent.
test('control_plane compiles to equivalent sparse native settings', () => {
  const scenario = compileScenario(`control_plane {
    policy static
    report-interval 500ms
    decision-clock real
    decision-interval 100ms
    freshness-window 2s
}
${base}`);
  assert.deepEqual(scenario.fixed.controlPlane, {
    policy: 'static', reportIntervalNanoseconds: 500_000_000, decisionClock: 'real',
    decisionIntervalNanoseconds: 100_000_000, freshnessWindowNanoseconds: 2_000_000_000,
  });
  assert.deepEqual(parseScenario(JSON.stringify(scenario)), scenario);
  assert.deepEqual(compileScenario(`control_plane { policy null }\n${base}`).fixed.controlPlane, { policy: null });
  assert.equal(compileScenario(base).fixed.controlPlane, undefined);
});

test('latency sampling, health timing and decision clocks retain independent settings', () => {
  for (const policy of ['latency-threshold', 'latency-feedback']) {
    const scenario = compileScenario(`control_plane {
      policy ${policy}
      report-interval 250ms
      decision-interval 100ms
    }
    health_checks { interval 3s timeout 2s failures 4 successes 2 }
    run 30s
    balancer lb { algo wrr }
    backend api-0 {}`);
    const control = resolveControlPlane(scenario.fixed.controlPlane);
    assert.equal(control.reportIntervalNanoseconds, 250_000_000);
    assert.equal(control.decisionIntervalNanoseconds, 100_000_000);
    assert.equal(control.decisionClock, 'virtual');
    assert.deepEqual(scenario.fixed.healthChecks, {
      intervalNanoseconds: 3_000_000_000, timeoutNanoseconds: 2_000_000_000,
      failureThreshold: 4, successThreshold: 2,
    });
    assert.equal(resolveControlPlane({ policy: policy as 'latency-threshold' | 'latency-feedback' })
      .decisionIntervalNanoseconds, 0);
    assert.deepEqual(parseScenario(JSON.stringify(scenario)), scenario);
  }
});

// The diagnostic points at the invalid clock combination rather than accepting a zero real cadence.
test('control_plane rejects duplicates, unknown policies and timeline edits', () => {
  for (const source of [
    `control_plane {}\ncontrol_plane {}\n${base}`,
    `control_plane { policy rl }\n${base}`,
    `control_plane { decision-clock real }\n${base}`,
    `${base}\nat 1s { control_plane { policy static } }`,
  ]) {
    assert.ok(checkLanguageSource(source), source);
  }
});

// Effective API settings must match the admitted request, including inherited defaults.
test('scenario API verifies all resolved controller fields and current base weights', async () => {
  const scenario = compileScenario(`control_plane { decision-clock real decision-interval 100ms }\n${base}`);
  const resolved = resolvedCapacityFixture(scenario);
  resolved.fixed.baseWeights = { policy: 'manual' };
  const response = { scenario, resolved, summary: { totalClients: 0, backendCount: 1, clientGroupCount: 0 } };
  const api = new ScenarioApi('http://backend.test', async () => Response.json(response));
  assert.deepEqual((await api.validate(scenario)).resolved?.fixed.controlPlane,
    resolveControlPlane(scenario.fixed.controlPlane));

  for (const edit of [
    (value: typeof response) => { delete (value.resolved.fixed as Partial<typeof resolved.fixed>).controlPlane; },
    (value: typeof response) => { value.resolved.fixed.controlPlane.decisionIntervalNanoseconds = 1; },
    (value: typeof response) => { value.resolved.fixed.controlPlane.reportIntervalNanoseconds = 2; },
    (value: typeof response) => { delete (value.resolved.states[0].backends[0] as { baseWeight?: number }).baseWeight; },
  ]) {
    const malformed = structuredClone(response);
    edit(malformed);
    const invalidApi = new ScenarioApi('http://backend.test', async () => Response.json(malformed));
    await assert.rejects(invalidApi.validate(scenario), /unexpected response/);
  }
});
