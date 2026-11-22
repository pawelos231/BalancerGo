import assert from 'node:assert/strict';
import test from 'node:test';
import { hydrateSnapshot } from '../../../src/telemetry/hydrate.ts';
import { ResultsCollection } from '../../../src/results/collection.ts';
import { assembleRunResult } from '../../../src/results/assembly.ts';
import { buildResultChartSamples, chartBackends } from '../../../src/results/chartData.ts';
import { topologyDefinition, telemetryFrame, linkStats } from '../../telemetryFixture.ts';

// Fifty thousand independent endpoints remain one group in the browser graph.
test('aggregate hydration keeps client counts and directional bitrate ranges without client objects', () => {
  const definition = topologyDefinition();
  definition.nodes = definition.nodes.filter(node => node.kind !== 'client');
  definition.servers = [];
  const values = {
    clientCount: 50_000,
    toLBMinimumBitsPerSecond: 10_000_000,
    toLBMaximumBitsPerSecond: 1_000_000_000,
    fromLBMinimumBitsPerSecond: 100_000_000,
    fromLBMaximumBitsPerSecond: 100_000_000,
  };
  definition.nodes.push({
    id: 'client-group/clients', kind: 'clientGroup', label: 'Clients', groupId: 'clients',
    metrics: Object.keys(values).map(key => ({ key, label: key })),
  });
  const config = definition.links[0].config;
  definition.links = [
    { id: 'to-lb', label: 'Independent uplinks', source: 'client-group/clients', target: 'lb', config },
    { id: 'from-lb', label: 'Independent return links', source: 'lb', target: 'client-group/clients', config },
  ];

  const frame = telemetryFrame();
  frame.servers = [];
  frame.topology.nodes = definition.nodes.map(node => ({
    id: node.id, metrics: node.kind === 'clientGroup' ? values : {},
  }));
  frame.topology.links = definition.links.map(link => ({ id: link.id, stats: linkStats() }));

  const hydrated = hydrateSnapshot(frame, definition);
  assert.equal(hydrated.topology?.nodes.length, 3);
  assert.equal(hydrated.topology?.nodes.some(node => node.kind === 'client'), false);
  assert.equal(hydrated.servers.length, 0);
  assert.deepEqual(hydrated.topology?.links.map(link => ({
    count: link.memberCount, range: link.bandwidthRange,
  })), [
    { count: 50_000, range: { minimum: 10_000_000, maximum: 1_000_000_000 } },
    { count: 50_000, range: { minimum: 100_000_000, maximum: 100_000_000 } },
  ]);
});

// Results needs scalar backend/CPU measurements, not the backend's 50,000 client records.
test('aggregate-only results retain backend choices, CPU, p95 and queue charts', () => {
  const definition = topologyDefinition();
  definition.nodes = definition.nodes.filter(node => node.kind !== 'client');
  definition.nodes[1].resourceId = 'srv';
  definition.nodes.push({
    id: 'client-group/clients', kind: 'clientGroup', label: 'Clients', groupId: 'clients',
    metrics: [{ key: 'clientCount', label: 'Clients' }],
  });
  const config = definition.links[0].config;
  definition.links = [
    { id: 'group-in', label: 'Independent uplinks', source: 'client-group/clients', target: 'lb', config },
    { id: 'group-out', label: 'Independent returns', source: 'lb', target: 'client-group/clients', config },
    { id: 'backend-in', label: 'Backend uplink', source: 'backend', target: 'lb', config },
    { id: 'backend-out', label: 'Backend return', source: 'lb', target: 'backend', config },
  ];

  const frame = telemetryFrame();
  frame.simulation.status = 'finished';
  frame.servers[0] = {
    ...frame.servers[0], clients: [], latencyP95Milli: 12, cpuUsage: 0.75,
  };
  frame.topology.nodes = [
    {
      id: 'lb', metrics: {
        hostUtilization: 0.25, hostBusyTimeSeconds: 0.25, hostAvailableCoreTimeSeconds: 1,
        hostQueuedPackets: 4, hostQueueDroppedPackets: 5,
        forwardingQueuedPackets: 6, forwardingQueueDroppedPackets: 9,
      },
    },
    {
      id: 'backend', metrics: {
        hostUtilization: 0.75, hostBusyTimeSeconds: 1.5, hostAvailableCoreTimeSeconds: 2,
        hostQueuedPackets: 8, hostQueueDroppedPackets: 10,
      },
    },
    { id: 'client-group/clients', metrics: { clientCount: 50_000 } },
  ];
  frame.topology.links = definition.links.map(link => ({ id: link.id, stats: linkStats() }));
  frame.topology.ingress!.queues[0].stats.queuedPackets = 3;
  frame.topology.ingress!.queues[0].stats.queueDroppedPackets = 7;
  frame.topology.ingress!.queues[1].stats.queuedPackets = 2;
  frame.topology.ingress!.queues[1].stats.queueDroppedPackets = 1;

  // Exercise the real collection and summary assembly, then feed the saved record to charts.
  const collection = new ResultsCollection();
  collection.definition(definition, 1);
  collection.snapshot(frame, 2, true);
  const result = assembleRunResult(collection.get('run-1')!, {
    id: 'aggregate-result', completion: { reason: 'finished', receivedAt: 3 },
  });

  assert.deepEqual(chartBackends(result), [{ id: 'srv', label: 'Original backend' }]);
  const sample = buildResultChartSamples(result, 'srv')[0];
  const expected = {
    lbCPU: 25, backendCPU: 75, backendP95: 12,
    clientQueued: 3, backendQueued: 2, outputQueued: 6,
    lbCPUQueued: 4, backendCPUQueued: 8,
    clientDrops: 7, backendDrops: 1, outputDrops: 9,
    lbCPUDrops: 5, backendCPUDrops: 10,
  };
  for (const [key, value] of Object.entries(expected)) {
    assert.equal(sample.values[key], value, key);
  }

  const archived = result.collection.samples[0].snapshot;
  assert.deepEqual(archived.servers[0].clients, []);
  assert.equal(archived.topology.nodes.length, 3);
  assert.equal(result.collection.definitions[0].nodes.some(node => node.kind === 'client'), false);
  assert.equal(result.summary.resources.clients.length, 0);
  assert.equal(result.summary.resources.nodes.find(node => node.id === 'backend')?.cpu.utilizationRatio, 0.75);
});
