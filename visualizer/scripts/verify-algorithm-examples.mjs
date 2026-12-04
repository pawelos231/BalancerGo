// From visualizer/: node --experimental-transform-types --import ./tests/register-raw-sources.mjs ./scripts/verify-algorithm-examples.mjs
// Add --update to regenerate the native inputs and frozen measurements after a reviewed model change.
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
const examples = join(root, 'visualizer', 'docs', 'examples', 'algorithms');
const artifacts = join(root, '.repo-backups', 'algorithm-doc-examples');
const executable = join(artifacts, process.platform === 'win32' ? 'simulator.exe' : 'simulator');
const recorded = update ? undefined : JSON.parse(readFileSync(join(examples, 'verified-results.json'), 'utf8'));
mkdirSync(artifacts, { recursive: true });

function execute(command, args, options = {}) {
  const result = spawnSync(command, args, { encoding: 'utf8', maxBuffer: 8 * 1024 * 1024, ...options });
  assert.ifError(result.error);
  assert.equal(result.status, 0, `${command} failed:\n${result.stderr}`);
  return result.stdout;
}

// Build current simulator sources; a previously cached executable cannot silently verify new code.
execute('go', ['build', '-o', executable, '.'], {
  cwd: join(root, 'simulator'),
  env: { ...process.env, GOCACHE: join(root, '.repo-backups', 'algorithm-doc-go-cache') },
});

const specifications = [
  { name: 'round-robin', algorithm: 'roundRobin', counts: [6, 6] },
  { name: 'weighted-round-robin', algorithm: 'weightedRoundRobin', counts: [3, 9] },
  { name: 'random-routing', algorithm: 'random', counts: [4, 8] },
  { name: 'least-connections', algorithm: 'leastConnections', counts: [6, 6] },
  { name: 'weighted-least-connections', algorithm: 'weightedLeastConnections', counts: [3, 9] },
  { name: 'power-of-two-choices', algorithm: 'powerOfTwoChoices', counts: [6, 6] },
  { name: 'source-hashing', algorithm: 'sourceHashing', counts: [6, 6] },
  { name: 'flow-hashing', algorithm: 'flowHashing', counts: [6, 6] },
  { name: 'consistent-hashing', algorithm: 'consistentHashing', counts: [5, 7] },
  { name: 'maglev', algorithm: 'maglev', counts: [8, 4] },
  { name: 'shortest-expected-delay', algorithm: 'shortestExpectedDelay', counts: [3, 9] },
  { name: 'never-queue', algorithm: 'neverQueue', counts: [3, 9] },
];
const sum = values => values.reduce((total, value) => total + value, 0);

function measure(specification, input, report) {
  const result = report.result;
  const initial = input.states['0'];
  const clients = result.State.servers.flatMap(backend => backend.clients);
  assert.equal(report.status, 'finished');
  assert.equal(result.VirtualTime, '1s');
  assert.equal(result.Seed, input.fixed.execution.seed);
  assert.equal(result.CreatedClients, 12);
  assert.equal(result.CompletedStreams, 12);
  assert.equal(result.Transfers.succeeded, 12);
  assert.equal(result.Transfers.failed, 0);
  assert.equal(result.Transfers.inProgress, 0);
  assert.equal(result.ReceivedPayloadBytes, 120_000);
  assert.equal(result.AcknowledgedPayloadBytes, 120_000);
  assert.equal(clients.length, 12, 'Mappings must still exist to attribute ACK-confirmed bytes to backends.');
  assert.ok(clients.every(client => client.Transfer.status === 'succeeded'));
  assert.ok(clients.every(client => client.AcknowledgedPayloadBytes === 10_000));
  assert.equal(result.loadBalancerHost.enabled, false);
  assert.ok(result.State.servers.every(backend => backend.server.Host.enabled === false));
  assert.ok(result.State.servers.every(backend => backend.server.RoutingWeight.explicit));

  const counters = [...result.Links, result.Ingress, ...result.IngressQueues];
  const packetLoss = sum(counters.map(link => link.LostPackets));
  const queueDrops = sum([...result.Links, result.Ingress, result.Forwarding].map(link => link.QueueDroppedPackets))
    + result.loadBalancerHost.queueDroppedPackets
    + sum(result.State.servers.map(backend => backend.server.Host.queueDroppedPackets));
  const retransmissions = result.Transfers.synRetransmissions + result.Transfers.dataRetransmissions
    + sum(clients.map(client => client.Connection.finRetransmissions));
  assert.equal(packetLoss, 0);
  assert.equal(queueDrops, 0);
  assert.equal(retransmissions, 0);
  assert.ok(counters.every(link => link.QueuedPackets === 0 && !link.Transmitting && link.TravellingPackets === 0));

  const linkBytes = name => {
    const link = result.Links.find(candidate => candidate.Name === name);
    assert.ok(link, `Missing native wire counter: ${name}`);
    return link.TransmittedBytes;
  };
  const backends = result.State.servers.map(({ server, clients: assigned }) => ({
    id: server.ID,
    name: server.Name,
    weight: server.RoutingWeight.declared,
    assignedClients: assigned.length,
    uniqueReceivedPayloadBytes: server.ReceivedPayloadBytes,
    ackConfirmedPayloadBytes: sum(assigned.map(client => client.AcknowledgedPayloadBytes)),
    lbToBackendWireBytes: linkBytes(`LB -> ${server.ID}`),
    backendToLbWireBytes: linkBytes(`${server.ID} -> LB input`),
  }));
  assert.deepEqual(backends.map(backend => backend.assignedClients), specification.counts);
  assert.deepEqual(backends.map(backend => backend.weight), [0.25, 0.75]);
  assert.equal(sum(backends.map(backend => backend.uniqueReceivedPayloadBytes)), result.ReceivedPayloadBytes);
  assert.equal(sum(backends.map(backend => backend.ackConfirmedPayloadBytes)), result.AcknowledgedPayloadBytes);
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
    seed: result.Seed,
    windowSeconds: input.fixed.execution.durationNanoseconds / 1e9,
    clientCount: result.CreatedClients,
    payloadBytesPerClient: initial.workload.clientGroups[0].stream.bytes,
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
let configuration;
for (const specification of specifications) {
  const source = readFileSync(join(examples, `${specification.name}.lb`), 'utf8');
  const input = compileScenario(source);
  assert.equal(input.states['0'].resources.loadBalancer.algorithm, specification.algorithm);
  const resources = input.states['0'].resources;
  assert.equal(resources.loadBalancer.ingress.bandwidthBitsPerSecond, resources.loadBalancer.forwardingBitsPerSecond);
  assert.ok(resources.backends.every(backend => backend.host.packetProcessingTimeNanoseconds === resources.loadBalancer.host.packetProcessingTimeNanoseconds));
  const controls = {
    network: {
      endpointBandwidthBitsPerSecond: input.fixed.network.defaults.bandwidthBitsPerSecond,
      sharedBandwidthBitsPerSecond: resources.loadBalancer.ingress.bandwidthBitsPerSecond,
      packetTravelTimeNanoseconds: input.fixed.network.defaults.packetTravelTimeNanoseconds,
      queueCapacity: input.fixed.network.defaults.queueCapacity,
    },
    mssBytes: input.fixed.tcp.mssBytes,
    cpuPacketTimeNanoseconds: resources.loadBalancer.host.packetProcessingTimeNanoseconds,
    clientGapNanoseconds: input.states['0'].workload.clientGroups[0].clientGapNanoseconds,
    delayedAckEnabled: input.fixed.tcp.delayedAck.enabled,
  };
  configuration ??= controls;
  assert.deepEqual(controls, configuration, 'Algorithm fixtures must use identical network and TCP controls.');
  const encoded = `${JSON.stringify(input, null, 2)}\n`;
  const inputPath = join(artifacts, `${specification.name}.json`);
  writeFileSync(inputPath, encoded);
  const output = execute(executable, ['-scenario', inputPath, '-headless']);
  const report = JSON.parse(output);
  const measured = measure(specification, input, report);
  const repeated = measure(specification, input, JSON.parse(execute(executable, ['-scenario', inputPath, '-headless'])));
  assert.deepEqual(repeated, measured, `${specification.name}: native run must repeat exactly.`);
  model ??= report.manifest.model;
  assert.equal(report.manifest.model, model);
  writeFileSync(join(artifacts, `${specification.name}-report.json`), output);
  if (update) writeFileSync(join(examples, `${specification.name}.json`), encoded);
  else assert.deepEqual(JSON.parse(readFileSync(join(examples, `${specification.name}.json`), 'utf8')), JSON.parse(encoded));
  // Preserve old evidence only after proving the admitted controls match its input digest.
  fixtures.push(update ? measured : retainRecordedWeightMetadata(measured,
    recorded.fixtures.find(fixture => fixture.name === measured.name), report.manifest.scenario));
  console.log(`${specification.name}: ${measured.backends.map(backend => backend.assignedClients).join('/')} clients, 12 successes, no loss or retries.`);
}

const measurements = {
  schemaVersion: 1,
  model,
  measurement: {
    windowSeconds: 1,
    ...configuration,
    wireBytesInclude: 'Payload, IPv4/TCP headers, SYN/FIN, ACK and any retransmitted packets.',
    wireLoadDefinition: 'Total transmitted bytes during one virtual second; not instantaneous utilization or link capacity.',
    sharedIngressDefinition: 'Clients-to-LB plus backends-to-LB wire bytes.',
    sharedEgressDefinition: 'LB-to-clients plus LB-to-backends wire bytes, charged to the shared forwarding budget.',
  },
  fixtures,
};
const measurementsPath = join(examples, 'verified-results.json');
if (update) writeFileSync(measurementsPath, `${JSON.stringify(measurements, null, 2)}\n`);
else assert.deepEqual(JSON.parse(readFileSync(measurementsPath, 'utf8')), measurements);
console.log(`Verified native inputs and measured wire-byte totals. Raw reports: ${artifacts}`);
