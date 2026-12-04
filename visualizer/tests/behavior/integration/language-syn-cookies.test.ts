import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { ScenarioApi } from '../../../src/scenarios/api.ts';
import { isAdmissionStats } from '../../../src/telemetry/admission.ts';
import { resolvedCapacityFixture } from '../../capacity-fixture.ts';
import { scenarioSourceFixture } from '../../scenario-sources.ts';

// Cookie mode is one scalar beside existing protection settings; each timeline edit changes one leaf.
test('SYN-cookie source settings work for bulk add and timeline edits while preserving limits', async () => {
  const scenario = compileScenario(`run 10s
balancer lb {}
backends api {
    count 2
    protection {
        handshake-limit 20
        syn-cookies on-overflow
        rate-limit scope global { packets-per-second 100 burst-packets 10 }
    }
}
at 1s {
    add backend api-2 { protection { handshake-limit 20 syn-cookies on-overflow } }
}
at 2s {
    set backend api-0 protection { syn-cookies off }
}
at 3s {
    set backend api-0 protection { handshake-limit 10 }
}
at 4s {
    set backend api-0 protection { syn-cookies null }
}`);
  const disabled = scenario.states['2000000000'].resources.backends[0].protection!;
  assert.equal(disabled.synCookies, 'off');
  assert.equal(disabled.handshakeLimit, 20);
  assert.deepEqual(disabled.rateLimits!.global, { packetsPerSecond: 100, burstPackets: 10 });
  assert.equal(scenario.states['3000000000'].resources.backends[0].protection!.synCookies, 'off');
  assert.equal(scenario.states['4000000000'].resources.backends[0].protection!.synCookies, null);
  assert.equal(scenario.states['1000000000'].resources.backends[2].protection!.synCookies, 'on-overflow');

  const resolved = resolvedCapacityFixture(scenario);
  resolved.fixed.baseWeights = { policy: 'manual' };
  const response = { scenario, resolved, summary: { totalClients: 0, backendCount: 2, clientGroupCount: 0 } };
  const api = new ScenarioApi('http://backend.test', async () => Response.json(response));
  assert.ok(await api.validate(scenario));
  delete (resolved.states[0].backends[0].protection as { synCookies?: unknown }).synCookies;
  await assert.rejects(api.validate(scenario), /unexpected response/);
});

// A challenge and an accepted connection are events; only failed validation is a packet-drop cause.
test('SYN-cookie counters preserve older admission scope and reject double-counted challenge events', () => {
  const old = {
    droppedPackets: '3', globalRateLimitDroppedPackets: '1', ipRateLimitDroppedPackets: '0',
    ipStateLimitDroppedPackets: '0', handshakeLimitDroppedPackets: '2', trackedIPCount: 0,
  };
  assert.equal(isAdmissionStats(old), true);
  const current = {
    ...old, droppedPackets: '8', synCookieChallengesSent: '9007199254740993',
    synCookieAcceptedConnections: '7', synCookieValidationDroppedPackets: '5',
  };
  assert.equal(isAdmissionStats(current), true);
  assert.equal(isAdmissionStats({ ...current, droppedPackets: '15' }), false);
  assert.equal(isAdmissionStats({ ...current, synCookieChallengesSent: 3 }), false);
});

// Equal caps isolate the overflow behavior; SACK/ECN and ordinary traffic remain enabled on both paths.
test('cookie library example compares equal finite backlogs without changing the shared traffic', () => {
  const scenario = compileScenario(scenarioSourceFixture('syn-cookies-mixed').source);
  const backends = scenario.states['0'].resources.backends;
  assert.deepEqual(backends.map(backend => backend.protection), [
    { handshakeLimit: 20, synCookies: 'off' },
    { handshakeLimit: 20, synCookies: 'on-overflow' },
  ]);
  assert.equal(scenario.fixed.tcp.ECNenabled, true);
  assert.equal(scenario.fixed.tcp.sackEnabled, true);
  assert.equal(scenario.states['2000000000'].workload.clientGroups[1].sourceMode, 'syn-only');
  assert.equal(scenario.states['3000000000'].workload.clientGroups[1].count, 0);
});
