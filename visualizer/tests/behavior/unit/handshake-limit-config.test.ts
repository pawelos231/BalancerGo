import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { parseScenario, validateScenario } from '../../../src/scenarios/validation.ts';
import { projectPlannedTopology } from '../../../src/scenarios/planned-topology.ts';

const base = 'run 10s\nbalancer lb {}\nbackend api-0 {}';

// Null/omitted keeps the existing 100-slot backlog; explicit zero means no handshake cap.
test('handshake limits preserve sparse defaults and resolve zero as unlimited', () => {
  for (const value of [undefined, null, 0, 20, '4294967295']) {
    const scenario = compileScenario(base);
    scenario.states['0'].resources.backends[0].protection = { handshakeLimit: value };
    const restored = parseScenario(JSON.stringify(scenario));
    assert.equal(restored.states['0'].resources.backends[0].protection!.handshakeLimit, value);
    assert.equal(projectPlannedTopology(restored, 0n).backends[0].protection.handshakeLimit, value ?? 100);
  }
});

test('handshake limits reject negative fractional and oversized values or aliases', () => {
  for (const value of [-1, 1.5, 4_294_967_296, 'off']) {
    const scenario = compileScenario(base);
    Object.assign(scenario.states['0'].resources.backends[0], { protection: { handshakeLimit: value } });
    assert.throws(() => validateScenario(scenario), /handshakeLimit/);
  }
  const scenario = compileScenario(base);
  Object.assign(scenario.states['0'].resources.backends[0], { protection: { halfOpenLimit: 10 } });
  assert.throws(() => validateScenario(scenario), /halfOpenLimit/);
});
