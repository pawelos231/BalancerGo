import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { ScenarioApi } from '../../../src/scenarios/api.ts';
import { parseFinalSample, parseTopologyDefinition } from '../../../src/telemetry/lifecycle-parse.ts';
import { parseInspection } from '../../../src/telemetry/inspection.ts';
import { resolvedCapacityFixture } from '../../capacity-fixture.ts';
import { telemetryFrame, topologyDefinition } from '../../telemetry-fixture.ts';

// The request stays sparse; authoritative resolved groups declare the concrete source mode.
test('source mode compiles and the API checks resolved mode values without accepting aliases', async () => {
  const scenario = compileScenario('run 10s\nbalancer lb {}\nbackend api-0 {}\nclients flood { mode syn-only }');
  const resolved = resolvedCapacityFixture(scenario);
  resolved.fixed.baseWeights = { policy: 'manual' };
  resolved.states[0].clientGroups = [{ id: 'flood', sourceMode: 'syn-only' }];
  const response = { scenario, resolved, summary: { totalClients: 1, backendCount: 1, clientGroupCount: 1 } };
  const api = new ScenarioApi('http://backend.test', async () => Response.json(response));
  assert.deepEqual((await api.validate(scenario)).scenario.states['0'].workload.clientGroups,
    scenario.states['0'].workload.clientGroups);
  resolved.states[0].clientGroups = [{ id: 'flood', sourceMode: 'synOnly' }];
  await assert.rejects(api.validate(scenario), /unexpected response/);
  resolved.states[0].clientGroups = [{ id: 'flood', sourceMode: 'tcp' }];
  await assert.rejects(api.validate(scenario), /unexpected response/);
});

// Source identity travels without inventing a handshake or established TCP state; old snapshots still parse.
test('source-mode annotations survive topology hydration and selected client inspection', () => {
  const definition = topologyDefinition();
  const client = definition.nodes.find(node => node.kind === 'client')!;
  client.sourceMode = 'syn-only';
  const frame = telemetryFrame();
  frame.servers[0].clients[0].sourceMode = 'syn-only';
  const sample = parseFinalSample('run-1', frame, definition)!;
  assert.equal(sample.data.servers[0].clients[0].sourceMode, 'syn-only');
  assert.equal(sample.data.topology!.nodes.find(node => node.id === client.id)!.sourceMode, 'syn-only');

  const inspection = {
    type: 'inspectionSnapshot', runId: 'run-1', requestId: 'inspect-1', sampleSequence: '1',
    virtualTimeSeconds: 1, target: { kind: 'backend', id: 'srv' }, status: 'ready',
    data: { totalClients: 1, offset: 0, limit: 1, hasMore: false, clients: [{
      id: client.id, groupId: 'flood', sourceMode: 'syn-only', key: client.clientKey, active: true,
    }] },
  };
  assert.ok(parseInspection(inspection));
  inspection.data.clients[0].sourceMode = 'synOnly';
  assert.throws(() => parseInspection(inspection), /invalid inspection/);
  (client as { sourceMode: string }).sourceMode = 'synOnly';
  assert.throws(() => parseTopologyDefinition(definition), /incomplete/);
  assert.ok(parseFinalSample('run-1', telemetryFrame(), topologyDefinition()));
});
