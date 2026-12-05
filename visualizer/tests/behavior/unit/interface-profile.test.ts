import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { resolveInterfaces } from '../../../src/scenarios/interfaces.ts';
import { parseScenario } from '../../../src/scenarios/validation.ts';
import { serializeScenario } from '../../../src/scenarios/files.ts';
import { projectPlannedTopology } from '../../../src/scenarios/planned-topology.ts';
import { projectPlannedTopologyGraph } from '../../../src/scenarios/planned-topology-graph.ts';
import { mapInterfaces } from '../../../src/topology/interfaces.ts';
import { parseTopologyDefinition } from '../../../src/telemetry/lifecycle-parse.ts';
import { parseSnapshot } from '../../../src/telemetry/parse.ts';
import { hydrateSnapshot } from '../../../src/telemetry/hydrate.ts';
import { parseInspection } from '../../../src/telemetry/inspection.ts';
import { assembleRunResult } from '../../../src/results/assembly.ts';
import { parseRunResultJSON } from '../../../src/results/validation.ts';
import { buildResultOverview } from '../../../src/results/overview-data.ts';
import { resultXlsxRows, resolveXlsxLimits } from '../../../src/results/xlsx-rows.ts';
import { resultFixture } from '../../result-fixture.ts';
import { linkStats, telemetryFrame, topologyDefinition } from '../../telemetry-fixture.ts';

const source = (settings: string) => `run 1s
defaults { link 1GB queue 17 travel 1ms loss 10% }
balancer lb { ingress { link 2GB queue 23 travel 2ms loss 20% } ${settings} }
backend api-0 { address "10.0.0.1" }
clients users { count 1 payload 1KB }`;

test('shared profile stays absent and separate settings compile and survive native JSON', () => {
  const baseline = compileScenario(source(''));
  const document = serializeScenario(baseline);
  assert.ok(!document.includes('interfaceProfile'));
  assert.ok(!document.includes('interfaces'));
  assert.equal(resolveInterfaces(baseline.fixed, baseline.states['0'].resources.loadBalancer), undefined);

  const scenario = parseScenario(serializeScenario(compileScenario(source(`interface-profile separate
    interfaces {
      client { rx { rate 100MB queue 0 } tx { rate 200MB } }
      backend { tx { queue 7 } }
    }`))));
  assert.equal(scenario.fixed.loadBalancer.interfaceProfile, 'separate');
  const lb = scenario.states['0'].resources.loadBalancer;
  const interfaces = resolveInterfaces(scenario.fixed, lb)!;
  assert.equal(interfaces.client.rx.bandwidthBitsPerSecond, 800_000_000);
  assert.equal(interfaces.client.rx.queueCapacity, 0);
  assert.equal(interfaces.client.tx.bandwidthBitsPerSecond, 1_600_000_000);
  assert.equal(interfaces.client.tx.queueCapacity, 17);
  assert.equal(interfaces.backend.tx.queueCapacity, 7);
  assert.deepEqual(interfaces.backend.rx, lb.ingress);
});

test('interface RX inherits ingress and TX inherits only network queue policy and rate', () => {
  const scenario = compileScenario(source('interface-profile separate'));
  const defaults = scenario.fixed.network.defaults;
  defaults.queuePolicy = 'sojournThreshold';
  defaults.congestionSojournThresholdNanoseconds = 3_000_000;
  defaults.congestionThresholdPercent = 75;
  defaults.congestionSignalProbability = 0.6;
  defaults.duplication = { probability: 0.5, delayNanoseconds: 1_000 };
  const lb = scenario.states['0'].resources.loadBalancer;
  const interfaces = resolveInterfaces(scenario.fixed, lb)!;
  assert.deepEqual(interfaces.client.rx, lb.ingress);
  assert.deepEqual(interfaces.client.tx, interfaces.backend.tx);
  assert.deepEqual(interfaces.client.tx, {
    bandwidthBitsPerSecond: defaults.bandwidthBitsPerSecond,
    queueCapacity: defaults.queueCapacity,
    queuePolicy: defaults.queuePolicy,
    congestionSojournThresholdNanoseconds: 3_000_000,
    congestionThresholdPercent: 75,
    congestionSignalProbability: 0.6,
    packetTravelTimeNanoseconds: 0,
    lossRate: 0,
  });
});

test('RX overrides cannot lower physical capacity below inherited sampler support', () => {
  for (const side of ['client', 'backend'] as const) {
    const scenario = compileScenario(source('interface-profile separate'));
    scenario.fixed.randomProfiles = { rate: { kind: 'constant', unit: 'bitsPerSecond', value: '8000' } };
    const lb = scenario.states['0'].resources.loadBalancer;
    lb.ingress.bandwidthProcess = { valueProfile: 'rate', intervalNanoseconds: 1_000 };
    lb.interfaces = { [side]: { rx: { bandwidthBitsPerSecond: 4_000 } } };
    assert.throws(() => parseScenario(serializeScenario(scenario)), new RegExp(
      `interfaces\\.${side}\\.rx\\.bandwidthProcess\\.valueProfile: sampled values must be in 1\\.\\.4000`,
    ));
  }
});

test('interface rate and queue are mutable but profile and extra physical settings are rejected', () => {
  const scenario = compileScenario(`${source('interface-profile separate')}
at 500ms { set balancer { interfaces { client { tx { rate 20MB queue 0 } } } } }`);
  const later = resolveInterfaces(scenario.fixed, scenario.states['500000000'].resources.loadBalancer)!;
  assert.equal(later.client.tx.bandwidthBitsPerSecond, 160_000_000);
  assert.equal(later.client.tx.queueCapacity, 0);
  assert.equal(later.backend.tx.queueCapacity, 17);
  assert.throws(() => compileScenario(source('interface-profile invalid')), /shared, separate/);
  assert.throws(() => compileScenario(`${source('interface-profile separate')}
at 500ms { set balancer { interface-profile shared } }`), /interface-profile/);
  assert.throws(() => compileScenario(source('interfaces { client { tx { queue 1 } } }')), /separate interface profile/);
  assert.throws(() => compileScenario(source('interface-profile separate interfaces { client { tx { travel 1ms } } }')), /travel/);

  const invalid = structuredClone(scenario);
  invalid.states['0'].resources.loadBalancer.interfaces = { client: { tx: { bandwidthBitsPerSecond: 0 } } };
  assert.throws(() => parseScenario(serializeScenario(invalid)), /client\.tx\.bandwidthBitsPerSecond/);
  invalid.states['0'].resources.loadBalancer.interfaces = { backend: { rx: { queueCapacity: -1 } } };
  assert.throws(() => parseScenario(serializeScenario(invalid)), /backend\.rx\.queueCapacity/);
});

function separateResources() {
  const definition = topologyDefinition();
  definition.interfaceProfile = 'separate';
  definition.nodes[0].interfaceProfile = 'separate';
  const config = definition.ingress!.config;
  const resource = () => ({ config: { ...config } });
  definition.interfaces = {
    client: { rx: resource(), tx: resource() }, backend: { rx: resource(), tx: resource() },
  };
  delete definition.ingress;
  const frame = telemetryFrame('1', 'run-1', 1, '3');
  frame.simulation.status = 'finished';
  frame.topology.interfaces = mapInterfaces(definition.interfaces, () => ({ stats: linkStats() }));
  frame.topology.interfaces.client.rx.stats.queueWaitNanoseconds = 123;
  frame.topology.interfaces.client.tx.stats.transmittedBytes = 250;
  delete frame.topology.ingress;
  return { definition, frame };
}

test('separate interfaces reach planned diagrams without a shared RX limit or extra physical nodes', () => {
  const shared = compileScenario(source(''));
  const separate = compileScenario(source('interface-profile separate interfaces { client { tx { rate 20MB } } }'));
  const sharedGraph = projectPlannedTopologyGraph(projectPlannedTopology(shared, 0n)).graph;
  const plan = projectPlannedTopology(separate, 0n);
  const graph = projectPlannedTopologyGraph(plan).graph;
  assert.equal(graph.interfaceProfile, 'separate');
  assert.equal(graph.ingress, undefined);
  assert.equal(graph.interfaces?.client.tx.config.bandwidthBitsPerSecond, 160_000_000);
  assert.equal(graph.interfaces?.client.tx.stats, undefined);
  assert.equal(graph.nodes.length, sharedGraph.nodes.length);
  assert.equal(graph.links.length, sharedGraph.links.length);
  const lb = graph.nodes.find(node => node.kind === 'loadBalancer')!;
  assert.equal(lb.interfaceProfile, 'separate');
  assert.ok(!lb.metrics.some(metric => metric.key === 'ingressBitsPerSecond'));
});

test('live definitions hydrate four resources and reject missing or malformed interface data', () => {
  const { definition, frame } = separateResources();
  const data = hydrateSnapshot(parseSnapshot(frame), parseTopologyDefinition(definition));
  assert.equal(data.topology?.ingress, undefined);
  assert.equal(data.topology?.interfaceProfile, 'separate');
  assert.equal(data.topology?.interfaces?.client.rx.stats.queueWaitNanoseconds, 123);
  assert.equal(data.topology?.interfaces?.client.tx.stats.transmittedBytes, 250);

  const missing = structuredClone(frame);
  delete missing.topology.interfaces;
  assert.throws(() => hydrateSnapshot(missing, definition), /interface resources/);
  const invalidDefinition = structuredClone(definition);
  invalidDefinition.interfaceProfile = undefined;
  assert.throws(() => parseTopologyDefinition(invalidDefinition), /incomplete/);
  const invalidFrame = structuredClone(frame);
  invalidFrame.topology.interfaces!.backend.rx.stats.queueWaitNanoseconds = Number.NaN;
  assert.throws(() => parseSnapshot(invalidFrame), /incomplete/);

  const details = {
    type: 'inspectionSnapshot', runId: 'run-1', requestId: 'detail-1', sampleSequence: '3',
    virtualTimeSeconds: 0.1, target: { kind: 'loadBalancer', id: 'lb' }, status: 'ready',
    data: { node: data.topology!.nodes[0], interfaces: data.topology!.interfaces,
      totalClients: 0, offset: 0, limit: 0, hasMore: false },
  };
  assert.equal(parseInspection(details)?.data?.interfaces?.client.rx.stats.queueWaitNanoseconds, 123);
  const invalidDetails = structuredClone(details);
  invalidDetails.data.interfaces!.backend.tx.stats.queueWaitOverflow = 'yes' as unknown as boolean;
  assert.throws(() => parseInspection(invalidDetails), /invalid inspection/);
});

function interfaceResult() {
  const base = resultFixture();
  const { definition, frame } = separateResources();
  const collection = {
    ...base.collection,
    definitions: [definition],
    samples: [{ ...base.collection.samples[0], snapshot: frame }],
  };
  return assembleRunResult(collection, { id: base.id, completion: base.completion });
}

test('Results retains exact interface measurements and counts mirrored queue drops once', () => {
  const result = interfaceResult();
  assert.equal(result.summary.resources.ingress, null);
  assert.deepEqual(result.summary.resources.interfaces?.map(row => row.id), [
    'client:rx', 'client:tx', 'backend:rx', 'backend:tx',
  ]);
  const serialized = JSON.stringify(result).replaceAll('"queueWaitNanoseconds":123', '"queueWaitNanoseconds":"9007199254740993"');
  const restored = parseRunResultJSON(serialized);
  assert.equal(restored.summary.resources.interfaces?.[0].value.stats.queueWaitNanoseconds, '9007199254740993');
  const rows = [...resultXlsxRows(restored, resolveXlsxLimits())];
  const waiting = rows.find(row => row.cells[1]
    === '/collection/samples/0/snapshot/topology/interfaces/client/rx/stats/queueWaitNanoseconds')!;
  assert.equal(waiting.table, 'LinksQueues');
  assert.deepEqual([waiting.cells[8], waiting.cells[9], waiting.cells[15], waiting.cells[16]], [
    'interface', 'client:rx', '9007199254740993', 'packet·ns',
  ]);

  const archive = structuredClone(restored);
  const topology = archive.collection.samples[0].snapshot.topology;
  topology.links.forEach(link => Object.assign(link.stats, linkStats()));
  topology.links[0].stats.offeredPackets = 10;
  topology.links[1].stats.queueDroppedPackets = 1;
  topology.interfaces!.client.tx.stats.queueDroppedPackets = 1;
  let totals = buildResultOverview(archive).totals;
  assert.equal(totals.networkDrops, '1');
  assert.equal(totals.packetAttempts, '10');
  assert.equal(totals.dropPercent, 10);

  // Direct client access owns its queue independently of LB NIC accounting.
  archive.collection.definitions[0].forwardingMode = 'dsr';
  totals = buildResultOverview(archive).totals;
  assert.equal(totals.networkDrops, '2');
  const malformed = structuredClone(archive);
  malformed.summary.resources.interfaces![0].value.stats.queueWaitOverflow = 'true' as unknown as boolean;
  assert.throws(() => parseRunResultJSON(JSON.stringify(malformed)), /queueWaitOverflow/);
});
