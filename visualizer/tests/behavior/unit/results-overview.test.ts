import assert from 'node:assert/strict';
import test from 'node:test';
import { assembleRunResult } from '../../../src/results/assembly.ts';
import { buildResultOverview } from '../../../src/results/overview-data.ts';
import type { CollectedSample, ObservationMarker, RunResult } from '../../../src/results/types.ts';
import type { ExactTelemetry } from '../../../src/telemetry/exact.ts';
import type { SimulationSnapshot, TopologyDefinition } from '../../../src/telemetry/types.ts';
import { resultFixture } from '../../result-fixture.ts';
import { linkStats, telemetryFrame, topologyDefinition } from '../../telemetry-fixture.ts';

// TCP outcome counts and all-source birth counters describe different populations during a SYN burst.
test('Results separates all created sources from legitimate TCP transfer outcomes', () => {
  const snapshot = frame('1', 5);
  snapshot.topology.nodes[0].metrics.createdClients = 1020;
  snapshot.topology.nodes[2].metrics.activeClients = 1002;
  snapshot.simulation.transfers!.started = 20;
  snapshot.simulation.transfers!.notStarted = 0;
  snapshot.simulation.transfers!.succeeded = 12;
  snapshot.simulation.transfers!.failed = 3;
  snapshot.simulation.transfers!.inProgress = 5;
  const totals = buildResultOverview(result([snapshot])).totals;
  assert.equal(totals.createdClients, '1020');
  assert.equal(totals.activeClients, '1002');
  assert.equal(totals.succeeded, '12');
  assert.equal(totals.failed, '3');
  assert.equal(totals.inProgress, '5');

  // Missing an all-source counter must not relabel 20 TCP starts as the total source population.
  const missing = JSON.parse(JSON.stringify(result([frame('1', 5)]))) as RunResult;
  const group = missing.context.scenario!.states['0'].workload.clientGroups[0];
  group.sourceMode = 'syn-only';
  assert.equal(buildResultOverview(missing).totals.createdClients, null);
});

// The aggregate admission total is one additional drop location; reasons are not added again.
test('Results adds backend admission once and keeps old or missing admission coverage honest', () => {
  const snapshot = frame('1', 5);
  snapshot.servers[0].admission = {
    droppedPackets: '6', globalRateLimitDroppedPackets: '3', ipRateLimitDroppedPackets: '2',
    ipStateLimitDroppedPackets: '1', trackedIPCount: 0,
  };
  snapshot.topology.links[0].stats.offeredPackets = 20;
  snapshot.topology.links[2].stats.offeredPackets = 10;
  snapshot.topology.links[0].stats.lostPackets = 2;
  snapshot.topology.nodes[1].metrics.hostQueueDroppedPackets = 1;
  const totals = buildResultOverview(result([snapshot])).totals;
  assert.equal(totals.droppedPackets, '9');
  assert.equal(totals.admissionDrops, '6');
  assert.equal(totals.globalRateLimitDrops, '3');
  assert.equal(totals.ipRateLimitDrops, '2');
  assert.equal(totals.ipStateLimitDrops, '1');
  assert.equal(totals.admissionSupported, true);
  assert.equal(totals.handshakeLimitDrops, null);

  // An older three-cause total is unchanged; current totals include the new cause only once.
  snapshot.servers[0].admission!.droppedPackets = '10';
  snapshot.servers[0].admission!.handshakeLimitDroppedPackets = '4';
  const current = buildResultOverview(result([snapshot])).totals;
  assert.equal(current.droppedPackets, '13');
  assert.equal(current.admissionDrops, '10');
  assert.equal(current.handshakeLimitDrops, '4');
  assert.equal(current.synCookieChallenges, null);

  snapshot.servers[0].admission!.droppedPackets = '12';
  snapshot.servers[0].admission!.synCookieValidationDroppedPackets = '2';
  snapshot.servers[0].admission!.synCookieChallengesSent = '100';
  snapshot.servers[0].admission!.synCookieAcceptedConnections = '5';
  const cookies = buildResultOverview(result([snapshot])).totals;
  assert.equal(cookies.droppedPackets, '15');
  assert.equal(cookies.admissionDrops, '12');
  assert.equal(cookies.synCookieValidationDrops, '2');
  assert.equal(cookies.synCookieChallenges, '100');
  assert.equal(cookies.synCookieConnections, '5');

  const legacy = buildResultOverview(result([frame('1', 5)])).totals;
  assert.equal(legacy.admissionSupported, false);
  assert.equal(legacy.admissionDrops, null);
  assert.equal(legacy.droppedPackets, '0');

  const currentDefinition = definition();
  currentDefinition.nodes[1].metrics.push({ key: 'admissionDroppedPackets', label: 'Admission drops' });
  const missing = buildResultOverview(result([frame('1', 5)], [currentDefinition])).totals;
  assert.equal(missing.admissionSupported, true);
  assert.equal(missing.admissionDrops, null);
  assert.equal(missing.droppedPackets, null);

  // A current protection selector without its counters cannot establish a complete drop total.
  const configured = JSON.parse(JSON.stringify(result([frame('1', 5)]))) as RunResult;
  configured.context.scenario!.states['0'].resources.backends[0].protection = { synCookies: 'on-overflow' };
  const unavailable = buildResultOverview(configured).totals;
  assert.equal(unavailable.admissionSupported, true);
  assert.equal(unavailable.admissionDrops, null);
  assert.equal(unavailable.droppedPackets, null);
});

type Frame = ExactTelemetry<SimulationSnapshot>;
type Definition = ExactTelemetry<TopologyDefinition>;

function definition(revision = '1'): Definition {
  const config = topologyDefinition().links[0].config;
  return {
    runId: 'run-1', revision, servers: [],
    nodes: [
      { id: 'lb', kind: 'loadBalancer', label: 'LB', metrics: [] },
      { id: 'backend', kind: 'backend', label: 'Backend', metrics: [] },
      { id: 'group', kind: 'clientGroup', label: 'Clients', metrics: [] },
    ],
    links: [
      { id: 'client-up', source: 'group', target: 'lb', label: 'Client source', config },
      { id: 'backend-up', source: 'backend', target: 'lb', label: 'Backend source', config },
      { id: 'client-down', source: 'lb', target: 'group', label: 'Client return', config },
      { id: 'backend-down', source: 'lb', target: 'backend', label: 'Backend forward', config },
    ],
    ingress: { config, queues: [] },
  };
}

function frame(sequence: string, time: number, forwarded: number | string = 0, revision = '1'): Frame {
  const value: Frame = telemetryFrame(revision, 'run-1', 0, sequence);
  value.simulation.virtualTimeSeconds = time;
  value.simulation.performance = {
    forwardedPackets: forwarded, forwardedPacketsPerWallSecond: 9999,
    eventsExecuted: 0, eventsPerWallSecond: 0, wallTimeSeconds: 1,
  };
  value.simulation.payload = { receivedBytes: 0, acknowledgedBytes: 0 };
  const duration = { samples: 0, meanSeconds: 0, minSeconds: 0, maxSeconds: 0 };
  value.simulation.transfers = {
    started: 5, notStarted: 0, succeeded: 2, failed: 1, inProgress: 2,
    failures: {}, synRetransmissions: 0, dataRetransmissions: 0,
    handshake: duration, payload: duration, completion: duration,
  };
  value.topology.nodes = [
    { id: 'lb', metrics: {} }, { id: 'backend', metrics: {} }, { id: 'group', metrics: { activeClients: 2 } },
  ];
  value.topology.links = definition().links.map(link => ({ id: link.id, stats: linkStats() }));
  value.topology.ingress = { stats: linkStats(), queues: [] };
  return value;
}

function result(frames: readonly Frame[], definitions: readonly Definition[] = [definition()],
  markers: readonly ObservationMarker[] = [], terminal?: string): RunResult {
  const base = resultFixture();
  const samples: CollectedSample[] = frames.map((snapshot, index) => ({
    snapshot, index, publicationSequence: snapshot.simulation.publicationSequence!,
    virtualTimeSeconds: Number(snapshot.simulation.virtualTimeSeconds), receivedAt: index * 10,
  }));
  const sequences = samples.map(sample => BigInt(sample.publicationSequence));
  const last = sequences.reduce((highest, value) => value > highest ? value : highest, 0n).toString();
  return assembleRunResult({
    ...base.collection, samples, definitions, markers, terminalPublicationSequence: terminal ?? (samples.length ? last : null),
  }, { id: base.id, completion: base.completion });
}

function removedBackend(sequence: string, time: number) {
  const graph = definition('2');
  graph.nodes = graph.nodes.filter(node => node.id !== 'backend');
  graph.links = graph.links.filter(link => !link.id.startsWith('backend-'));
  const snapshot = frame(sequence, time, 200, '2');
  snapshot.topology.nodes = snapshot.topology.nodes.filter(node => node.id !== 'backend');
  snapshot.topology.links = snapshot.topology.links.filter(link => !link.id.startsWith('backend-'));
  return { graph, snapshot };
}

test('overview counts each network and CPU drop once and includes packet copies only at their origin', () => {
  const value = frame('1', 10, 100);
  const [client, backend, clientReturn, backendForward] = value.topology.links;
  Object.assign(client.stats, { offeredPackets: 20, duplicatedPackets: 2, queueDroppedPackets: 2, lostPackets: 1, congestionDroppedPackets: 1 });
  Object.assign(backend.stats, { offeredPackets: 10, duplicatedPackets: 1, lostPackets: 2 });
  Object.assign(clientReturn.stats, { offeredPackets: 100, duplicatedPackets: 3, queueDroppedPackets: 1, lostPackets: 2 });
  Object.assign(backendForward.stats, { offeredPackets: 100, duplicatedPackets: 4, queueDroppedPackets: 2 });
  Object.assign(value.topology.ingress!.stats, { offeredPackets: 100, duplicatedPackets: 5, queueDroppedPackets: 3, lostPackets: 1 });
  value.topology.ingress!.queues = [{ id: 'front', stats: { ...linkStats(), queueDroppedPackets: 400, lostPackets: 400 } }];
  value.topology.nodes[0].metrics = { hostQueueDroppedPackets: 2, forwardingQueueDroppedPackets: 999 };
  value.topology.nodes[1].metrics = { hostQueueDroppedPackets: 1 };
  value.topology.nodes[2].metrics = { activeClients: 2, linkCount: 500, queueDroppedPackets: 999 };
  const source = result([value]);
  const before = JSON.stringify(source);
  const overview = buildResultOverview(source);

  assert.equal(overview.totals.networkDrops, '14');
  assert.equal(overview.totals.cpuDrops, '3');
  assert.equal(overview.totals.droppedPackets, '17');
  assert.equal(overview.totals.packetAttempts, '42');
  assert.equal(overview.totals.dropPercent, 17 / 42 * 100);
  assert.equal(overview.totals.dropHistoryIncomplete, false);
  assert.equal(overview.totals.forwardedPackets, '100');
  assert.equal(JSON.stringify(source), before);
});

test('final packet totals preserve exact counters beyond JavaScript integer precision', () => {
  const frames = [
    frame('9007199254740995', 4, '18446744073709551615'),
    frame('9007199254740993', 2, '18446744073709551610'),
    frame('9007199254740994', 2, '18446744073709551612'),
  ];
  const overview = buildResultOverview(result(frames));
  assert.equal(overview.totals.forwardedPackets, '18446744073709551615');
});

test('drop percentage is cumulative, includes CPU drops and remains unknown without a complete denominator', () => {
  const first = frame('1', 1);
  first.topology.links[0].stats.offeredPackets = 10;
  const later = frame('2', 2);
  later.topology.links[0].stats.offeredPackets = 10;
  later.topology.nodes[0].metrics.hostQueueDroppedPackets = 4;
  const overview = buildResultOverview(result([first, later]));
  assert.equal(overview.totals.dropPercent, 40);

  assert.equal(buildResultOverview(result([later], [])).totals.dropPercent, null);
  const missingSource = structuredClone(later);
  delete (missingSource.topology.links[0].stats as Partial<typeof missingSource.topology.links[0]['stats']>).offeredPackets;
  assert.equal(buildResultOverview(result([missingSource])).totals.dropPercent, null);
  const partial = structuredClone(later);
  partial.topology.links.pop();
  assert.equal(buildResultOverview(result([partial])).totals.dropPercent, null);
  assert.equal(buildResultOverview(result([frame('1', 0)])).totals.dropPercent, null);

});

test('enabled duplication with no generated copies retains a measured percentage and invalid copy counts stay unknown', () => {
  const value = frame('1', 1);
  value.topology.links[0].stats.offeredPackets = 10;
  value.topology.nodes[0].metrics.hostQueueDroppedPackets = 4;
  const enabledDuplication = definition();
  enabledDuplication.links[2].config = { ...enabledDuplication.links[2].config, duplication: { probability: 1 } };
  enabledDuplication.ingress!.config = { ...enabledDuplication.ingress!.config, duplication: { probability: 1 } };
  const totals = buildResultOverview(result([value], [enabledDuplication])).totals;
  assert.equal(totals.packetAttempts, '10');
  assert.equal(totals.dropPercent, 40);

  value.topology.links[2].stats.duplicatedPackets = -1;
  assert.equal(buildResultOverview(result([value], [enabledDuplication])).totals.dropPercent, null);
  delete value.topology.links[2].stats.duplicatedPackets;
  value.topology.ingress!.stats.duplicatedPackets = 'not-a-counter';
  assert.equal(buildResultOverview(result([value], [enabledDuplication])).totals.dropPercent, null);
});

test('large drop totals stay exact, bypassed CPU is zero and partially measured CPU stays unavailable', () => {
  const value = frame('1', 1);
  value.topology.links[0].stats.offeredPackets = '18446744073709551615';
  value.topology.links[0].stats.queueDroppedPackets = '9007199254740993';
  value.topology.nodes[0].metrics.hostQueueDroppedPackets = '9007199254740993';
  const totals = buildResultOverview(result([value])).totals;
  assert.equal(totals.networkDrops, '9007199254740993');
  assert.equal(totals.cpuDrops, '9007199254740993');
  assert.equal(totals.droppedPackets, '18014398509481986');
  assert.equal(totals.packetAttempts, '18446744073709551615');
  assert.equal(buildResultOverview(result([frame('1', 1)])).totals.cpuDrops, '0');

  value.topology.nodes[1].metrics.hostUtilization = 0.5;
  const incomplete = buildResultOverview(result([value])).totals;
  assert.equal(incomplete.cpuDrops, null);
  assert.equal(incomplete.droppedPackets, null);
  assert.equal(incomplete.dropPercent, null);
});

test('missing CPU counters remain unavailable when their topology definition declares them or enables CPU', () => {
  const value = frame('1', 1);
  const graph = definition();
  graph.nodes[0].metrics = [{ key: 'hostQueueDroppedPackets', label: 'CPU queue drops' }];
  assert.equal(buildResultOverview(result([value], [graph])).totals.cpuDrops, null);
  graph.nodes[0].metrics = [{ key: 'hostCPUEnabled', label: 'CPU enabled', value: 1 }];
  assert.equal(buildResultOverview(result([value], [graph])).totals.cpuDrops, null);
  graph.nodes[0].metrics[0].value = 0;
  assert.equal(buildResultOverview(result([value], [graph])).totals.cpuDrops, '0');
});

test('removed backend counters make later cumulative drops unavailable without changing packet or client metrics', () => {
  const before = frame('1', 1, 100);
  before.topology.links[1].stats.offeredPackets = 100;
  before.topology.links[1].stats.queueDroppedPackets = 8;
  before.topology.nodes[1].metrics.hostQueueDroppedPackets = 2;
  const { graph, snapshot: after } = removedBackend('2', 2);
  const later = structuredClone(after);
  later.simulation.publicationSequence = '3';
  later.simulation.virtualTimeSeconds = 3;
  const overview = buildResultOverview(result([before, after, later], [definition(), graph]));

  assert.equal(overview.totals.dropHistoryIncomplete, true);
  assert.deepEqual([
    overview.totals.droppedPackets, overview.totals.networkDrops, overview.totals.cpuDrops,
    overview.totals.packetAttempts, overview.totals.dropPercent,
  ], [null, null, null, null, null]);
  assert.equal(overview.totals.forwardedPackets, '200');
  assert.equal(overview.totals.activeClients, '2');
  assert.equal(overview.totals.createdClients, '5');

  const historicalDefinition = buildResultOverview(result([after], [definition(), graph]));
  assert.equal(historicalDefinition.totals.dropHistoryIncomplete, true);
  const missingDefinition = buildResultOverview(result([before, after], [definition()]));
  assert.equal(missingDefinition.totals.dropHistoryIncomplete, true);
});

test('scenario backend removal marks drop history unavailable for a late join only once its virtual time is reached', () => {
  const { graph, snapshot } = removedBackend('1', 3);
  const source = result([snapshot], [graph]);
  const scenario = structuredClone(source.context.scenario!);
  scenario.states['2000000000'] = structuredClone(scenario.states['0']);
  scenario.states['2000000000'].resources.backends = [];
  const late = { ...source, context: { ...source.context, scenario } };
  const overview = buildResultOverview(late);
  assert.equal(overview.totals.dropHistoryIncomplete, true);
  assert.equal(overview.totals.droppedPackets, null);
  assert.equal(overview.totals.dropPercent, null);

  const earlier = removedBackend('1', 1.5);
  const beforeRemoval = result([earlier.snapshot], [earlier.graph]);
  assert.equal(buildResultOverview({ ...beforeRemoval, context: { ...beforeRemoval.context, scenario } })
    .totals.dropHistoryIncomplete, false);
});

test('clients use transfer starts, sum aggregate active clients and fall back to the legacy LB counter', () => {
  const value = frame('1', 1);
  const groups = definition();
  groups.nodes.push({ id: 'second-group', kind: 'clientGroup', label: 'More clients', metrics: [] });
  value.topology.nodes.push({ id: 'second-group', metrics: { activeClients: 3 } });
  value.topology.nodes[0].metrics.activeClients = 99;
  value.simulation.transfers!.started = '9007199254740993';
  const totals = buildResultOverview(result([value], [groups])).totals;
  assert.equal(totals.createdClients, '9007199254740993');
  assert.equal(totals.activeClients, '5');
  assert.deepEqual([totals.succeeded, totals.failed, totals.inProgress], ['2', '1', '2']);

  delete value.topology.nodes[3].metrics.activeClients;
  assert.equal(buildResultOverview(result([value], [groups])).totals.activeClients, null);
  const legacy = definition();
  legacy.nodes[2].kind = 'client';
  assert.equal(buildResultOverview(result([value], [legacy])).totals.activeClients, '99');
  delete value.topology.nodes[0].metrics.activeClients;
  delete value.simulation.transfers;
  const unavailable = buildResultOverview(result([value], [legacy])).totals;
  assert.equal(unavailable.activeClients, null);
  assert.equal(unavailable.createdClients, null);
});

test('overview ends at the summary publication and an empty result has unavailable totals', () => {
  const overview = buildResultOverview(result([frame('3', 3, 300), frame('1', 1, 100), frame('2', 2, 200)], [definition()], [], '2'));
  assert.equal(overview.totals.forwardedPackets, '200');
  const empty = buildResultOverview(result([]));
  assert.equal(empty.totals.dropHistoryIncomplete, false);
  assert.equal(empty.totals.admissionSupported, false);
  assert.ok(Object.entries(empty.totals).every(([key, value]) =>
    ['dropHistoryIncomplete', 'admissionSupported'].includes(key) || value === null));
});
