// From visualizer/: node --experimental-transform-types --import ./tests/register-raw-sources.mjs ./scripts/verify-capacity-algorithm-examples.mjs
// Add --update to refresh the native inputs and measured evidence after a reviewed model change.
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { compileScenario } from '../src/scenario-language/compile.ts';
import { retainRecordedWeightMetadata } from './algorithm-evidence.mjs';

const update = process.argv.includes('--update');
assert.ok(process.argv.slice(2).every(argument => argument === '--update'), 'Only --update is supported.');
const root = fileURLToPath(new URL('../../', import.meta.url));
const examples = join(root, 'visualizer', 'docs', 'examples', 'algorithms', 'capacity');
const artifacts = join(root, '.repo-backups', 'capacity-algorithm-doc-examples');
const executable = join(artifacts, process.platform === 'win32' ? 'simulator.exe' : 'simulator');
const recorded = update ? undefined : JSON.parse(readFileSync(join(examples, 'verified-results.json'), 'utf8'));
mkdirSync(artifacts, { recursive: true });

function execute(command, args, options = {}) {
  const result = spawnSync(command, args, { encoding: 'utf8', maxBuffer: 8 * 1024 * 1024, ...options });
  assert.ifError(result.error);
  assert.equal(result.status, 0, `${command} failed:\n${result.stderr}`);
  return result.stdout;
}

// Always build the checked-out source, not an executable left by an earlier experiment.
execute('go', ['build', '-o', executable, '.'], {
  cwd: join(root, 'simulator'),
  env: { ...process.env, GOCACHE: join(root, '.repo-backups', 'algorithm-doc-go-cache') },
});

const specifications = [
  { name: 'weighted-round-robin', algorithm: 'weightedRoundRobin' },
  { name: 'weighted-least-connections', algorithm: 'weightedLeastConnections' },
  { name: 'shortest-expected-delay', algorithm: 'shortestExpectedDelay' },
  { name: 'never-queue', algorithm: 'neverQueue' },
];
const expectedCores = [1, 2, 3, 4, 6];
const expectedCounts = [4, 8, 12, 16, 24];
const sum = values => values.reduce((total, value) => total + value, 0);

function measure(specification, input, report) {
  const result = report.result;
  const initial = input.states['0'];
  const stream = initial.workload.clientGroups[0];
  const clientCount = stream.count;
  const payloadBytes = clientCount * stream.stream.bytes;
  const clients = result.State.servers.flatMap(backend => backend.clients);
  assert.equal(report.status, 'finished');
  assert.equal(result.VirtualTime, '1s');
  assert.equal(result.Seed, input.fixed.execution.seed);
  assert.equal(result.State.weightPolicy, 'auto');
  assert.equal(result.CreatedClients, clientCount);
  assert.equal(result.CompletedStreams, clientCount);
  assert.equal(result.Transfers.succeeded, clientCount);
  assert.equal(result.Transfers.failed, 0);
  assert.equal(result.Transfers.inProgress, 0);
  assert.equal(result.ReceivedPayloadBytes, payloadBytes);
  assert.equal(result.AcknowledgedPayloadBytes, payloadBytes);
  assert.equal(clients.length, clientCount, 'Retained mappings attribute confirmed payload to each backend.');
  assert.ok(clients.every(client => client.Transfer.status === 'succeeded'));
  assert.ok(clients.every(client => client.AcknowledgedPayloadBytes === stream.stream.bytes));
  assert.equal(result.loadBalancerHost.enabled, false);

  const counters = [...result.Links, result.Ingress, ...result.IngressQueues];
  const hosts = [result.loadBalancerHost, ...result.State.servers.map(backend => backend.server.Host)];
  const packetLoss = sum(counters.map(link => link.LostPackets));
  const queueDrops = sum([...result.Links, result.Ingress, result.Forwarding].map(link => link.QueueDroppedPackets))
    + sum(hosts.map(host => host.queueDroppedPackets));
  const retransmissions = result.Transfers.synRetransmissions + result.Transfers.dataRetransmissions
    + sum(clients.map(client => client.Connection.finRetransmissions));
  assert.equal(packetLoss, 0);
  assert.equal(queueDrops, 0);
  assert.equal(retransmissions, 0);
  assert.ok(counters.every(link => link.QueuedPackets === 0 && !link.Transmitting && link.TravellingPackets === 0));
  assert.ok(hosts.every(host => host.busyCores === 0 && host.queuedPackets === 0));

  const linkBytes = name => {
    const link = result.Links.find(candidate => candidate.Name === name);
    assert.ok(link, `Missing native wire counter: ${name}`);
    return link.TransmittedBytes;
  };
  const backends = result.State.servers.map(({ server, clients: assigned }, index) => {
    const configured = initial.resources.backends[index];
    const weight = server.RoutingWeight;
    const capacity = weight.capacity;
    assert.equal(server.ID, configured.id);
    assert.equal(server.Host.enabled, true);
    assert.equal(server.Host.cores, configured.host.cores);
    assert.equal(server.Host.packetProcessingTimeNanoseconds, configured.host.packetProcessingTimeNanoseconds);
    assert.equal(weight.declared, 1);
    assert.equal(weight.explicit, false);
    assert.equal(weight.base, expectedCores[index] / Math.max(...expectedCores));
    assert.equal(weight.proposed, weight.base);
    assert.equal(weight.applied, weight.base);
    assert.equal(capacity.capacity.unlimited, false);
    assert.equal(capacity.capacity.segmentsPerSecond, capacity.cpu.segmentsPerSecond);
    assert.equal(capacity.capacity.segmentsPerSecond, configured.host.cores * 10_000);

    return {
      id: server.ID,
      name: server.Name,
      weight: weight.declared,
      // Historical evidence called this nominal value effectiveWeight.
      effectiveWeight: weight.base,
      weightExplicit: weight.explicit,
      cpuCores: server.Host.cores,
      cpuPacketTimeNanoseconds: server.Host.packetProcessingTimeNanoseconds,
      estimatedSegmentsPerSecond: capacity.capacity.segmentsPerSecond,
      assignedClients: assigned.length,
      uniqueReceivedPayloadBytes: server.ReceivedPayloadBytes,
      ackConfirmedPayloadBytes: sum(assigned.map(client => client.AcknowledgedPayloadBytes)),
      lbToBackendWireBytes: linkBytes(`LB -> ${server.ID}`),
      backendToLbWireBytes: linkBytes(`${server.ID} -> LB input`),
    };
  });
  assert.deepEqual(backends.map(backend => backend.assignedClients), expectedCounts);
  assert.equal(sum(backends.map(backend => backend.uniqueReceivedPayloadBytes)), payloadBytes);
  assert.equal(sum(backends.map(backend => backend.ackConfirmedPayloadBytes)), payloadBytes);
  const wireBytes = {
    clientsToLb: sum(result.Links.filter(link => link.Name.startsWith('client/')).map(link => link.TransmittedBytes)),
    lbToClients: sum(result.Links.filter(link => link.Name.startsWith('LB -> client/')).map(link => link.TransmittedBytes)),
    lbToBackends: sum(backends.map(backend => backend.lbToBackendWireBytes)),
    backendsToLb: sum(backends.map(backend => backend.backendToLbWireBytes)),
    sharedIngressTotal: result.Ingress.TransmittedBytes,
    sharedEgressTotal: result.Forwarding.ForwardedBytes,
  };
  assert.equal(wireBytes.sharedIngressTotal, wireBytes.clientsToLb + wireBytes.backendsToLb);
  assert.equal(wireBytes.sharedEgressTotal, wireBytes.lbToClients + wireBytes.lbToBackends);

  return {
    name: specification.name,
    sourceFile: `${specification.name}.lb`,
    algorithm: initial.resources.loadBalancer.algorithm,
    weightPolicy: 'auto',
    seed: result.Seed,
    windowSeconds: input.fixed.execution.durationNanoseconds / 1e9,
    clientCount,
    payloadBytesPerClient: stream.stream.bytes,
    scenarioSha256: report.manifest.scenarioSha256,
    backends,
    wireBytes,
    delivery: {
      successfulClients: result.Transfers.succeeded,
      uniqueReceivedPayloadBytes: result.ReceivedPayloadBytes,
      ackConfirmedPayloadBytes: result.AcknowledgedPayloadBytes,
      retransmissions,
      packetLoss,
      queueDrops,
    },
  };
}

const fixtures = [];
let model;
let commonInput;
let measurement;
for (const specification of specifications) {
  const source = readFileSync(join(examples, `${specification.name}.lb`), 'utf8');
  const input = compileScenario(source);
  const initial = input.states['0'];
  const resources = initial.resources;
  assert.equal(resources.loadBalancer.algorithm, specification.algorithm);
  assert.equal(input.fixed.baseWeights.policy, 'auto');
  assert.ok(resources.backends.every(backend => backend.weight === undefined), 'No manual weights are declared.');
  assert.deepEqual(resources.backends.map(backend => backend.host.cores), expectedCores);
  const comparable = structuredClone(input);
  comparable.states['0'].resources.loadBalancer.algorithm = 'weightedRoundRobin';
  commonInput ??= comparable;
  assert.deepEqual(comparable, commonInput, 'Only the algorithm differs across these experiments.');
  measurement ??= {
    windowSeconds: input.fixed.execution.durationNanoseconds / 1e9,
    network: {
      endpointBandwidthBitsPerSecond: input.fixed.network.defaults.bandwidthBitsPerSecond,
      sharedBandwidthBitsPerSecond: resources.loadBalancer.ingress.bandwidthBitsPerSecond,
      packetTravelTimeNanoseconds: input.fixed.network.defaults.packetTravelTimeNanoseconds,
      queueCapacity: input.fixed.network.defaults.queueCapacity,
    },
    mssBytes: input.fixed.tcp.mssBytes,
    loadBalancerCpuPacketTimeNanoseconds: resources.loadBalancer.host.packetProcessingTimeNanoseconds,
    backendCpuPacketTimeNanoseconds: resources.backends[0].host.packetProcessingTimeNanoseconds,
    clientGapNanoseconds: initial.workload.clientGroups[0].clientGapNanoseconds,
    delayedAckEnabled: input.fixed.tcp.delayedAck.enabled,
    wireBytesInclude: 'Payload, IPv4/TCP headers, SYN/FIN, ACK and any retransmitted packets.',
    wireLoadDefinition: 'Total transmitted bytes during one virtual second; not instantaneous utilization or link capacity.',
    weightDefinition: 'Nominal CPU-limited capacity relative to the strongest backend; not measured throughput.',
  };
  const encoded = `${JSON.stringify(input, null, 2)}\n`;
  const inputPath = join(artifacts, `${specification.name}.json`);
  writeFileSync(inputPath, encoded);
  const output = execute(executable, ['-scenario', inputPath, '-headless']);
  const report = JSON.parse(output);
  const measured = measure(specification, input, report);
  const repeated = measure(specification, input, JSON.parse(execute(executable, ['-scenario', inputPath, '-headless'])));
  assert.deepEqual(repeated, measured, `${specification.name}: repeated native measurement must match.`);
  model ??= report.manifest.model;
  assert.equal(report.manifest.model, model);
  writeFileSync(join(artifacts, `${specification.name}-report.json`), output);
  if (update) writeFileSync(join(examples, `${specification.name}.json`), encoded);
  else assert.deepEqual(JSON.parse(readFileSync(join(examples, `${specification.name}.json`), 'utf8')), JSON.parse(encoded));
  // Preserve old evidence only after proving the admitted controls match its input digest.
  fixtures.push(update ? measured : retainRecordedWeightMetadata(measured,
    recorded.fixtures.find(fixture => fixture.name === measured.name), report.manifest.scenario));
  console.log(`${specification.name}: ${measured.backends.map(backend => backend.assignedClients).join('/')} mappings, `
    + `${measured.clientCount} successful transfers, no loss or retransmissions.`);
}

const evidence = { schemaVersion: 1, model, measurement, fixtures };
const evidencePath = join(examples, 'verified-results.json');
if (update) writeFileSync(evidencePath, `${JSON.stringify(evidence, null, 2)}\n`);
else assert.deepEqual(JSON.parse(readFileSync(evidencePath, 'utf8')), evidence);
console.log(`Verified capacity-derived weights and wire totals. Raw reports: ${artifacts}`);
