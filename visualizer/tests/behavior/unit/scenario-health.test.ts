import assert from 'node:assert/strict';
import test from 'node:test';
import { decodeScenario } from '../../../src/scenarios/document.ts';
import { resolveHealthChecks } from '../../../src/scenarios/health.ts';
import type { ScenarioHealthCheckConfig } from '../../../src/scenarios/types.ts';
import { parseScenario, validateScenario } from '../../../src/scenarios/validation.ts';
import { scenarioFixture } from '../../scenario-fixture.ts';

// Defaults are effective settings; admission keeps the original pointer-shaped declarations.
test('health checks preserve omitted, null and partial declarations without inserting defaults', () => {
  const input = scenarioFixture();
  const omitted = parseScenario(JSON.stringify(input));
  assert.equal(Object.hasOwn(omitted.fixed, 'healthChecks'), false);
  assert.deepEqual(resolveHealthChecks(omitted.fixed.healthChecks), {
    intervalNanoseconds: 2_000_000_000, timeoutNanoseconds: 1_000_000_000,
    failureThreshold: 3, successThreshold: 2,
  });

  const declarations: (ScenarioHealthCheckConfig | null)[] = [
    null, {}, { intervalNanoseconds: null }, { timeoutNanoseconds: 500_000_000, successThreshold: null },
  ];
  for (const healthChecks of declarations) {
    input.fixed.healthChecks = healthChecks;
    assert.deepEqual(parseScenario(JSON.stringify(input)).fixed.healthChecks, healthChecks);
  }
  input.fixed.healthChecks = { failureThreshold: 0 };
  assert.equal(decodeScenario(input).fixed.healthChecks?.failureThreshold, 0);
  assert.throws(() => validateScenario(input), /healthChecks.failureThreshold: must be positive/);
});

// The policy checks effective values, including defaults for missing or null fields.
test('health checks reject nonpositive values and timeouts that overlap the next attempt', () => {
  const invalid: ScenarioHealthCheckConfig[] = [
    { intervalNanoseconds: 0 },
    { timeoutNanoseconds: -1 },
    { failureThreshold: 0 },
    { successThreshold: -1 },
    { intervalNanoseconds: 500_000_000 },
    { timeoutNanoseconds: 2_000_000_001 },
  ];
  for (const healthChecks of invalid) {
    const input = scenarioFixture();
    input.fixed.healthChecks = healthChecks;
    assert.throws(() => validateScenario(input), /fixed.healthChecks/);
  }
  const equal = scenarioFixture();
  equal.fixed.healthChecks = { intervalNanoseconds: 1_000_000_000 };
  assert.doesNotThrow(() => validateScenario(equal));
});

// Exact strings avoid browser rounding; wrong integer syntax and unknown switches fail early.
test('health check JSON uses strict exact integers and rejects unknown settings', () => {
  const input = scenarioFixture();
  input.fixed.healthChecks = {
    intervalNanoseconds: '9007199254740993', timeoutNanoseconds: '9007199254740992',
    failureThreshold: 3, successThreshold: 2,
  };
  const document = JSON.stringify(input);
  assert.deepEqual(parseScenario(document).fixed.healthChecks, input.fixed.healthChecks);
  for (const invalid of [
    document.replace('"9007199254740993"', '9007199254740993'),
    document.replace('"failureThreshold":3', '"failureThreshold":3.0'),
    document.replace('"failureThreshold":3', '"failureThreshold":3e0'),
    document.replace('"failureThreshold":3', '"failureThreshold":true'),
    document.replace('"failureThreshold":3', '"failureThreshold":3,"failureThreshold":4'),
    document.replace('"failureThreshold":3', '"enabled":true'),
  ]) {
    assert.throws(() => parseScenario(invalid), /healthChecks/);
  }
});
