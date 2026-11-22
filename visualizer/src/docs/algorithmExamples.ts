import measuredResults from '../../docs/examples/algorithms/verified-results.json?raw';
import roundRobinSource from '../../docs/examples/algorithms/round-robin.lb?raw';
import weightedSource from '../../docs/examples/algorithms/weighted-round-robin.lb?raw';
import randomSource from '../../docs/examples/algorithms/random-routing.lb?raw';
import leastConnectionsSource from '../../docs/examples/algorithms/least-connections.lb?raw';
import weightedLeastConnectionsSource from '../../docs/examples/algorithms/weighted-least-connections.lb?raw';
import powerOfTwoChoicesSource from '../../docs/examples/algorithms/power-of-two-choices.lb?raw';
import sourceHashingSource from '../../docs/examples/algorithms/source-hashing.lb?raw';
import flowHashingSource from '../../docs/examples/algorithms/flow-hashing.lb?raw';
import consistentHashingSource from '../../docs/examples/algorithms/consistent-hashing.lb?raw';
import maglevSource from '../../docs/examples/algorithms/maglev.lb?raw';
import shortestExpectedDelaySource from '../../docs/examples/algorithms/shortest-expected-delay.lb?raw';
import neverQueueSource from '../../docs/examples/algorithms/never-queue.lb?raw';
import type { DiagramGraph, TopologyLinkConfig } from '../topology/types';

const sources = {
  'round-robin': roundRobinSource,
  'weighted-round-robin': weightedSource,
  'random-routing': randomSource,
  'least-connections': leastConnectionsSource,
  'weighted-least-connections': weightedLeastConnectionsSource,
  'power-of-two-choices': powerOfTwoChoicesSource,
  'source-hashing': sourceHashingSource,
  'flow-hashing': flowHashingSource,
  'consistent-hashing': consistentHashingSource,
  maglev: maglevSource,
  'shortest-expected-delay': shortestExpectedDelaySource,
  'never-queue': neverQueueSource,
};

export type AlgorithmExamplePage = keyof typeof sources;

const algorithmTitles: Record<AlgorithmExamplePage, string> = {
  'round-robin': 'Round Robin',
  'weighted-round-robin': 'Weighted Round Robin',
  'random-routing': 'Random',
  'least-connections': 'Least Connections',
  'weighted-least-connections': 'Weighted Least Connections',
  'power-of-two-choices': 'Power of Two Choices',
  'source-hashing': 'Source Hashing',
  'flow-hashing': 'Flow Hashing',
  'consistent-hashing': 'Consistent Hashing',
  maglev: 'Maglev',
  'shortest-expected-delay': 'Shortest Expected Delay',
  'never-queue': 'Never Queue',
};

interface ExampleBackend {
  id: string;
  name: string;
  weight: number;
  assignedClients: number;
  uniqueReceivedPayloadBytes: number;
  lbToBackendWireBytes: number;
  backendToLbWireBytes: number;
}

interface VerifiedExample {
  name: AlgorithmExamplePage;
  algorithm: string;
  seed: number;
  clientCount: number;
  payloadBytesPerClient: number;
  backends: ExampleBackend[];
  wireBytes: {
    clientsToLb: number;
    lbToClients: number;
    sharedIngressTotal: number;
    sharedEgressTotal: number;
  };
}

interface VerifiedResults {
  measurement: {
    windowSeconds: number;
    network: {
      endpointBandwidthBitsPerSecond: number;
      sharedBandwidthBitsPerSecond: number;
      packetTravelTimeNanoseconds: number;
      queueCapacity: number;
    };
  };
  fixtures: VerifiedExample[];
}

// These totals come from the native simulator; opening the docs runs no experiment.
const results = JSON.parse(measuredResults) as VerifiedResults;
export const algorithmExampleMeasurement = results.measurement;

export function algorithmExample(page: AlgorithmExamplePage) {
  const result = results.fixtures.find(example => example.name === page)!;
  return { ...result, source: sources[page] };
}

export interface AlgorithmLinkRow {
  path: string;
  connections: number;
  payloadBytes: number;
  wireBytes: number;
  reason: string;
}

// Return traffic carries TCP replies; only the client-to-backend direction uploads payload.
export function algorithmLinkRows(example: VerifiedExample): AlgorithmLinkRow[] {
  const rows: AlgorithmLinkRow[] = [{
    path: `Clients → LB (${example.clientCount} links)`,
    connections: example.clientCount,
    payloadBytes: example.clientCount * example.payloadBytesPerClient,
    wireBytes: example.wireBytes.clientsToLb,
    reason: 'All clients upload through the LB.',
  }];

  for (const backend of example.backends) {
    let reason = 'Every other connection goes here.';
    if (example.name === 'weighted-round-robin') {
      reason = `Weight ${backend.weight} gives ${backend.assignedClients} of ${example.clientCount} connections.`;
    } else if (example.name === 'random-routing') {
      reason = `Seed ${example.seed} selected ${backend.assignedClients} clients for this backend.`;
    } else if (example.name === 'least-connections') {
      reason = 'Each new mapping goes to the backend with fewer mappings; ties go to A.';
    } else if (example.name === 'weighted-least-connections') {
      const weightedMappingCount = backend.assignedClients / backend.weight;
      reason = `${backend.assignedClients} mappings / weight ${backend.weight} = ${weightedMappingCount}; `
        + 'both backends finish with the same count relative to weight.';
    } else if (example.name === 'power-of-two-choices') {
      reason = 'With only two eligible backends, every pair includes both; the smaller mapping count wins.';
    } else if (example.name === 'source-hashing') {
      reason = `The source-IP hash sends ${backend.assignedClients} of these ${example.clientCount} addresses here.`;
    } else if (example.name === 'flow-hashing') {
      reason = `The five-field flow hash sends ${backend.assignedClients} of these ${example.clientCount} connections here.`;
    } else if (example.name === 'consistent-hashing') {
      reason = `This backend owns the next ring position for ${backend.assignedClients} of these ${example.clientCount} flow keys.`;
    } else if (example.name === 'maglev') {
      reason = `This backend owns the table entries selected by ${backend.assignedClients} of these ${example.clientCount} flow keys.`;
    } else if (example.name === 'shortest-expected-delay') {
      reason = 'The next-mapping score, (count + 1) / weight, assigned '
        + `${backend.assignedClients} of these ${example.clientCount} connections here.`;
    } else if (example.name === 'never-queue') {
      reason = 'Idle backends get a first connection; then the weighted SED score gives '
        + `${backend.assignedClients} of these ${example.clientCount} connections here.`;
    }
    rows.push({
      path: `LB → ${backend.name}`,
      connections: backend.assignedClients,
      payloadBytes: backend.uniqueReceivedPayloadBytes,
      wireBytes: backend.lbToBackendWireBytes,
      reason,
    }, {
      path: `${backend.name} → LB`,
      connections: backend.assignedClients,
      payloadBytes: 0,
      wireBytes: backend.backendToLbWireBytes,
      reason: 'TCP acknowledgments, connection setup and closing.',
    });
  }

  rows.push({
    path: `LB → clients (${example.clientCount} links)`,
    connections: example.clientCount,
    payloadBytes: 0,
    wireBytes: example.wireBytes.lbToClients,
    reason: 'TCP replies from both backends return to the clients.',
  });
  return rows;
}

// Use the same cards and directed paths as Planned topology, with verified totals on nodes.
export function algorithmExampleGraph(example: VerifiedExample): DiagramGraph {
  const network = results.measurement.network;
  const linkConfig: TopologyLinkConfig = {
    bandwidthBitsPerSecond: network.endpointBandwidthBitsPerSecond,
    packetTravelTimeMs: network.packetTravelTimeNanoseconds / 1_000_000,
    queueCapacity: network.queueCapacity,
    lossRate: 0,
  };
  const graph: DiagramGraph = {
    nodes: [{
      id: 'clients', kind: 'clientGroup', label: `${example.clientCount} clients`,
      description: 'Independent client links',
      metrics: [
        { key: 'clients', label: 'Connections', value: example.clientCount },
        { key: 'payload', label: 'Payload / client', value: example.payloadBytesPerClient, unit: 'bytes' },
      ],
    }, {
      id: 'lb', kind: 'loadBalancer', label: 'Load balancer',
      description: algorithmTitles[example.name], weightPolicy: 'manual',
      metrics: [
        { key: 'ingressBitsPerSecond', label: 'Shared ingress', value: network.sharedBandwidthBitsPerSecond, unit: 'bit/s' },
        { key: 'forwardingBitsPerSecond', label: 'Shared forwarding', value: network.sharedBandwidthBitsPerSecond, unit: 'bit/s' },
      ],
    }],
    links: [],
  };

  function addPaths(id: string, name: string, members = 1) {
    graph.links.push({
      id: `${id}-to-lb`, source: id, target: 'lb', label: `${name} → LB`,
      config: linkConfig, memberCount: members,
    }, {
      id: `lb-to-${id}`, source: 'lb', target: id, label: `LB → ${name}`,
      config: linkConfig, memberCount: members,
    });
  }

  addPaths('clients', 'Clients', example.clientCount);
  for (const backend of example.backends) {
    graph.nodes.push({
      id: backend.id, kind: 'backend', label: `Backend ${backend.name}`,
      description: backend.id,
      routingWeight: { declared: backend.weight, effective: backend.weight, explicit: true },
      metrics: [
        { key: 'connections', label: 'Assigned clients', value: backend.assignedClients },
        { key: 'payload', label: 'Payload received', value: backend.uniqueReceivedPayloadBytes, unit: 'bytes' },
      ],
    });
    addPaths(backend.id, backend.name);
  }
  return graph;
}
