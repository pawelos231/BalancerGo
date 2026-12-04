import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { ScenarioApi } from '../../../src/scenarios/api.ts';
import { isAdmissionStats } from '../../../src/telemetry/admission.ts';
import { parseFinalSample } from '../../../src/telemetry/lifecycle-parse.ts';
import { formatMetric } from '../../../src/topology/format.ts';
import { resolvedCapacityFixture } from '../../capacity-fixture.ts';
import { telemetryFrame, topologyDefinition } from '../../telemetry-fixture.ts';

// Scalar handshake settings and scoped rate settings merge into the same retained protection object.
test('handshake-limit works in bulk add and timeline settings while preserving rate-limit scopes', async () => {
  const scenario = compileScenario(`run 10s
balancer lb {}
backends api {
    count 2
    protection {
        handshake-limit 20
        rate-limit scope global { packets-per-second 100 burst-packets 10 }
    }
}
at 1s {
    add backend api-2 { protection { handshake-limit 0 } }
}
at 2s {
    set backend api-0 protection { handshake-limit 10 }
}
at 3s {
    set backend api-0 protection { rate-limit scope global off }
}
at 4s {
    set backend api-0 protection { handshake-limit null }
}`);
  const changed = scenario.states['2000000000'].resources.backends[0].protection!;
  assert.equal(changed.handshakeLimit, 10);
  assert.deepEqual(changed.rateLimits!.global, { packetsPerSecond: 100, burstPackets: 10 });
  assert.equal(scenario.states['1000000000'].resources.backends[2].protection!.handshakeLimit, 0);
  assert.equal(scenario.states['3000000000'].resources.backends[0].protection!.handshakeLimit, 10);
  assert.equal(scenario.states['3000000000'].resources.backends[0].protection!.rateLimits!.global, null);
  assert.equal(scenario.states['4000000000'].resources.backends[0].protection!.handshakeLimit, null);

  const resolved = resolvedCapacityFixture(scenario);
  resolved.fixed.baseWeights = { policy: 'manual' };
  const response = { scenario, resolved, summary: { totalClients: 0, backendCount: 2, clientGroupCount: 0 } };
  const api = new ScenarioApi('http://backend.test', async () => Response.json(response));
  assert.ok(await api.validate(scenario));
  delete (resolved.states[0].backends[0].protection as { handshakeLimit?: unknown }).handshakeLimit;
  await assert.rejects(api.validate(scenario), /unexpected response/);
});

// Old rate-only objects keep their three-cause scope; current objects add backlog drops once.
test('handshake drop causes and current/peak backlog gauges hydrate without rewriting old admission data', () => {
  const old = {
    droppedPackets: '3', globalRateLimitDroppedPackets: '3', ipRateLimitDroppedPackets: '0',
    ipStateLimitDroppedPackets: '0', trackedIPCount: 0,
  };
  assert.equal(isAdmissionStats(old), true);
  const current = { ...old, droppedPackets: '8', handshakeLimitDroppedPackets: '5' };
  assert.equal(isAdmissionStats(current), true);
  assert.equal(isAdmissionStats({ ...current, droppedPackets: '13' }), false);
  const frame = telemetryFrame();
  frame.servers[0].maxHalfOpen = 10;
  frame.servers[0].peakHalfOpenConnections = 20;
  frame.servers[0].admission = current;
  const sample = parseFinalSample('run-1', frame, topologyDefinition())!;
  assert.equal(sample.data.servers[0].server.MaxHalfOpen, 10);
  assert.equal(sample.data.servers[0].server.PeakHalfOpenConnections, 20);
  assert.equal(sample.data.servers[0].server.Admission!.handshakeLimitDroppedPackets, '5');
  assert.equal(formatMetric({ key: 'maxHalfOpen', label: 'Handshake limit', value: 0 }), 'Unlimited');
});
