import assert from 'node:assert/strict';
import { resolveControlPlane } from '../../../src/scenarios/control-plane.ts';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { serializeLanguageSource } from '../../../src/scenario-language/editor.ts';
import { LanguageError } from '../../../src/scenario-language/source.ts';
import { ScenarioApi } from '../../../src/scenarios/api.ts';
import { parseScenario } from '../../../src/scenarios/validation.ts';
import { scenarioFixture } from '../../scenario-fixture.ts';

const base = 'run 30s\nbalancer lb {}\nbackend api-0 {}\n';

// A supplied block retains exactly its own fields, including explicit inheritance.
test('health check blocks compile to equivalent native JSON without synthetic defaults', () => {
  const native = compileScenario(base);
  assert.equal(Object.hasOwn(native.fixed, 'healthChecks'), false);
  for (const [properties, healthChecks] of [
    ['', {}],
    ['timeout 500ms\nfailures null', { timeoutNanoseconds: 500_000_000, failureThreshold: null }],
    ['interval 2s\ntimeout 1s\nfailures 3\nsuccesses 2', {
      intervalNanoseconds: 2_000_000_000, timeoutNanoseconds: 1_000_000_000,
      failureThreshold: 3, successThreshold: 2,
    }],
    ['interval 9007199254740993ns\ntimeout 9007199254740992ns', {
      intervalNanoseconds: '9007199254740993', timeoutNanoseconds: '9007199254740992',
    }],
  ] as const) {
    const expected = structuredClone(native);
    expected.fixed.healthChecks = healthChecks;
    const source = `# keep my probe settings\n${base}health_checks {\n${properties}\n}\n`;
    const exported = serializeLanguageSource(source);
    assert.equal(exported, source);
    assert.deepEqual(compileScenario(exported), parseScenario(JSON.stringify(expected)));
  }
});

// Relationship errors point to the timeout token rather than the entire source.
test('health check diagnostics locate invalid values and reject unsupported syntax', () => {
  const source = `${base}health_checks {\n    interval 2s\n    timeout 3s\n}`;
  assert.throws(() => compileScenario(source), error => {
    assert.ok(error instanceof LanguageError);
    assert.match(error.message, /healthChecks.timeoutNanoseconds: must not exceed intervalNanoseconds/);
    assert.equal(source.slice(error.range.start.offset, error.range.end.offset), '3s');
    return true;
  });
  for (const declaration of [
    'health_checks { failures 0 }',
    'health_checks { successes 1.5 }',
    'health_checks { interval 0s }',
    'health_checks { timeout 1 }',
    'health_checks { enabled true }',
    'health_checks { failures 1\nfailures 2 }',
    'health_checks extra {}',
    'health_checks {}\nhealth_checks {}',
    'at 1s { health_checks {} }',
  ]) {
    assert.throws(() => compileScenario(`${base}${declaration}`), LanguageError);
  }
});

// Native declarations and the concrete backend preview remain separate across the API.
test('scenario API validates resolved health settings while retaining partial native configuration', async () => {
  const scenario = scenarioFixture();
  scenario.fixed.healthChecks = { timeoutNanoseconds: 500_000_000, successThreshold: null };
  const healthChecks = {
    intervalNanoseconds: 2_000_000_000, timeoutNanoseconds: 500_000_000,
    failureThreshold: 3, successThreshold: 2,
  };
  const response = {
    scenario,
    summary: { totalClients: 0, backendCount: 0, clientGroupCount: 0 },
    resolved: {
      scenarioVersion: 2,
      fixed: {
        execution: scenario.fixed.execution, tcp: {}, loadBalancer: scenario.fixed.loadBalancer,
        healthChecks, networkDefaults: scenario.fixed.network.defaults,
        controlPlane: resolveControlPlane(scenario.fixed.controlPlane),
        defaultStream: scenario.fixed.workload.defaults,
      },
      states: [{
        atNanoseconds: 0, loadBalancer: scenario.states['0'].resources.loadBalancer,
        backends: [], clientGroups: [], totalClients: 0,
      }],
      totalClients: 0,
    },
  };
  const api = new ScenarioApi('http://backend.test', async () => Response.json(response));
  const validated = await api.validate(scenario);
  assert.deepEqual(validated.scenario.fixed.healthChecks, scenario.fixed.healthChecks);
  assert.deepEqual(validated.resolved?.fixed.healthChecks, healthChecks);

  for (const invalid of [null, {}, { ...healthChecks, timeoutNanoseconds: 1_000_000_000 }]) {
    const malformed = structuredClone(response);
    Object.assign(malformed.resolved.fixed, { healthChecks: invalid });
    const badApi = new ScenarioApi('http://backend.test', async () => Response.json(malformed));
    await assert.rejects(badApi.validate(scenario), /unexpected response/);
  }
});
