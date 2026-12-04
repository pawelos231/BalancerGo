import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { parseScenario, validateScenario } from '../../../src/scenarios/validation.ts';
import { projectPlannedTopology } from '../../../src/scenarios/planned-topology.ts';
import { resolveBackendProtection } from '../../../src/scenarios/protection.ts';

const base = 'run 10s\nbalancer lb {}\nbackend api-0 {}';

// Each null/omitted container disables scopes without filling the editable native document.
test('backend rate limits preserve nullable input and resolve disabled scopes explicitly', () => {
  for (const protection of [undefined, null, {}, { rateLimits: null }, { rateLimits: { ip: null, global: null } }]) {
    const scenario = compileScenario(base);
    scenario.states['0'].resources.backends[0].protection = protection;
    const restored = parseScenario(JSON.stringify(scenario));
    assert.deepEqual(restored.states['0'].resources.backends[0].protection, protection);
    assert.deepEqual(projectPlannedTopology(restored, 0n).backends[0].protection,
      { handshakeLimit: 100, synCookies: 'off', rateLimits: { ip: null, global: null } });
  }
  const source = { rateLimits: { ip: { packetsPerSecond: 1, burstPackets: 1 } } };
  const resolved = resolveBackendProtection(source);
  resolved.rateLimits.ip!.burstPackets = 2;
  assert.equal(source.rateLimits.ip.burstPackets, 1);
});

// Enabled scopes require both positive uint32 settings; aliases and future controls are not admitted.
test('backend rate limits reject incomplete, nonpositive, oversized or unknown native fields', () => {
  for (const limit of [
    {}, { packetsPerSecond: 100 }, { burstPackets: 10 },
    { packetsPerSecond: 0, burstPackets: 10 }, { packetsPerSecond: 100, burstPackets: 0 },
    { packetsPerSecond: -1, burstPackets: 10 }, { packetsPerSecond: 4_294_967_296, burstPackets: 10 },
    { packetsPerSecond: 1.5, burstPackets: 10 }, { pps: 100, burst: 10 },
  ]) {
    const scenario = compileScenario(base);
    Object.assign(scenario.states['0'].resources.backends[0], { protection: { rateLimits: { global: limit } } });
    assert.throws(() => validateScenario(scenario), /protection/);
  }
  const scenario = compileScenario(base);
  scenario.states['0'].resources.backends[0].protection = {
    rateLimits: { global: { packetsPerSecond: '4294967295', burstPackets: '4294967295' } },
  };
  assert.doesNotThrow(() => validateScenario(scenario));
  Object.assign(scenario.states['0'].resources.backends[0].protection!, { synCookies: true });
  assert.throws(() => validateScenario(scenario), /synCookies/);
});
