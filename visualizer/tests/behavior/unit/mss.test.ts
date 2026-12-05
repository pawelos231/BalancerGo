import assert from 'node:assert/strict';
import test from 'node:test';

import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { serializeScenario } from '../../../src/scenarios/files.ts';
import { scenarioSourceFixtures } from '../../scenario-sources.ts';
import { parseScenario, validateScenario } from '../../../src/scenarios/validation.ts';
import { scenarioFixture } from '../../scenario-fixture.ts';

test('MSS values round trip through JSON without changing workload or filling omitted MSS', () => {
  const original = scenarioFixture();
  const validated = validateScenario(original);
  assert.equal(Object.hasOwn(validated.fixed.tcp, 'mssBytes'), false);

  for (const mssBytes of [536, 1024, 1452, 1460, 8960, 1234]) {
    const scenario = structuredClone(original);
    scenario.fixed.tcp.mssBytes = mssBytes;
    const restored = parseScenario(serializeScenario(scenario));

    assert.equal(restored.fixed.tcp.mssBytes, mssBytes);
    assert.deepEqual(restored.fixed.workload, original.fixed.workload);
    assert.deepEqual(restored.states, validated.states);
  }
  assert.deepEqual(original.fixed.tcp, {});
});

test('MSS JSON rejects invalid values and accepts the supported integer boundaries', () => {
  for (const mssBytes of [0, -1, 65496, 1460.5, 'Ethernet']) {
    const scenario = scenarioFixture();
    scenario.fixed.tcp.mssBytes = mssBytes;
    assert.throws(() => parseScenario(JSON.stringify(scenario)), /mssBytes/, String(mssBytes));
  }

  for (const mssBytes of [1, 1460, 65495]) {
    const scenario = scenarioFixture();
    scenario.fixed.tcp = {
      mssBytes,
      congestionControl: { initialSlowStartThresholdBytes: 2 * mssBytes },
    };
    assert.equal(parseScenario(JSON.stringify(scenario)).fixed.tcp.mssBytes, mssBytes);
  }
});

test('MSS validates the byte threshold and congestion-window arithmetic together', () => {
  const scenario = scenarioFixture();
  scenario.fixed.tcp = { mssBytes: 65495 };

  // An omitted threshold adapts to MSS; an explicit undersized value is still rejected.
  assert.doesNotThrow(() => validateScenario(scenario));
  scenario.fixed.tcp.congestionControl = { initialSlowStartThresholdBytes: 65535 };
  assert.throws(() => validateScenario(scenario), /initialSlowStartThresholdBytes.*130990/);

  scenario.fixed.tcp.congestionControl = { initialSlowStartThresholdBytes: 130990 };
  assert.doesNotThrow(() => validateScenario(scenario));

  const maximumSegments = ((1n << 63n) - 1n) / 65495n;
  scenario.fixed.tcp.congestionControl.maximumWindowSegments = String(maximumSegments);
  assert.doesNotThrow(() => validateScenario(scenario));
  scenario.fixed.tcp.congestionControl.maximumWindowSegments = String(maximumSegments + 1n);
  assert.throws(() => validateScenario(scenario), /maximumWindowSegments/);
});

test('scenario sources explicitly pin the reference MSS for each experiment', () => {
  for (const preset of scenarioSourceFixtures) {
    const usesEthernetMSS = preset.id.includes('cpu') || preset.id.startsWith('timeline-')
      || preset.id === 'manual-weights' || preset.id.startsWith('capacity-')
      || preset.id === 'weighted-round-robin-manual' || preset.id === 'weighted-round-robin-capacity'
      || preset.id === 'least-connections-reuse' || preset.id === 'weighted-least-connections-manual'
      || preset.id === 'power-of-two-choices-pool' || preset.id === 'source-hashing-pool'
      || preset.id === 'flow-hashing-pool' || preset.id === 'consistent-hashing-membership'
      || preset.id === 'maglev-membership' || preset.id === 'shortest-expected-delay-pool'
      || preset.id === 'never-queue-pool' || preset.id === 'lvs-gridftp-burst-scaleout'
      || preset.id === 'ipvs-rolling-update' || preset.id === 'knapsacklb-noisy-neighbor'
      || preset.id === 'l4-burst-hour' || preset.id === 'l4-endurance-day' || preset.id === 'syn-only-mixed'
      || preset.id === 'rate-limit-mixed'
      || preset.id === 'handshake-limit-mixed'
      || preset.id === 'syn-cookies-mixed'
      || preset.id.startsWith('health-check-') || preset.id.startsWith('control-');
    const expected = usesEthernetMSS ? 1460 : 1024;
    assert.equal(compileScenario(preset.source).fixed.tcp.mssBytes, expected, preset.id);
  }
});
