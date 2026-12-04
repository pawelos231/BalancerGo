import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { parseScenario, validateScenario } from '../../../src/scenarios/validation.ts';
import { projectPlannedTopology } from '../../../src/scenarios/planned-topology.ts';

const base = 'run 10s\nbalancer lb {}\nbackend api-0 {}';

// A missing selector stays absent in editable JSON and resolves to off; zero backlog makes overflow inactive.
test('SYN-cookie mode preserves nullable defaults and accepts an explicit overflow selector', () => {
  for (const mode of [undefined, null, 'off', 'on-overflow'] as const) {
    const scenario = compileScenario(base);
    scenario.states['0'].resources.backends[0].protection = { synCookies: mode, handshakeLimit: 0 };
    const restored = parseScenario(JSON.stringify(scenario));
    assert.equal(restored.states['0'].resources.backends[0].protection!.synCookies, mode);
    assert.equal(projectPlannedTopology(restored, 0n).backends[0].protection.synCookies, mode ?? 'off');
  }
});

test('SYN-cookie mode rejects unsupported values and extra cookie tuning fields', () => {
  for (const value of ['always', true, 1, 'overflow']) {
    const scenario = compileScenario(base);
    Object.assign(scenario.states['0'].resources.backends[0], { protection: { synCookies: value } });
    assert.throws(() => validateScenario(scenario), /synCookies/);
  }
  const scenario = compileScenario(base);
  Object.assign(scenario.states['0'].resources.backends[0], { protection: { cookieLifetimeNanoseconds: 30_000_000_000 } });
  assert.throws(() => validateScenario(scenario), /cookieLifetime/);
});
