import type { LoadBalancerState } from '../types';
import type { TopologyMetric } from '../topology/types';
import type { MetricDefinition, SimulationSnapshot, TopologyDefinition } from './types.ts';
import { isWeightStages } from './parse.ts';
import { mapInterfaces } from '../topology/interfaces.ts';

function indexById<T extends { id: string }>(items: T[]): Map<string, T> {
  const index = new Map(items.map((item) => [item.id, item]));
  if (index.size !== items.length) throw new Error('Topology contains duplicate resource IDs.');
  return index;
}

function required<T>(value: T | undefined): T {
  if (value === undefined) throw new Error('Topology definitions do not cover the live resources.');
  return value;
}

function metricValue(definition: MetricDefinition, values: Record<string, number>): TopologyMetric {
  if (definition.value !== undefined) return definition as TopologyMetric;
  return { ...definition, value: required(values[definition.key]) };
}

// Hydration reuses HTTP settings and resolves routed clients by their physical IDs.
export function hydrateSnapshot(
  frame: SimulationSnapshot,
  definition: TopologyDefinition,
): LoadBalancerState {
  if (frame.simulation.runId !== definition.runId || frame.topology.revision !== definition.revision) {
    throw new Error('Cannot combine different runs or topology revisions.');
  }

  const nodeStates = indexById(frame.topology.nodes);
  const linkStates = indexById(frame.topology.links);
  const nodeDefinitions = indexById(definition.nodes);
  const serverDefinitions = indexById(definition.servers);
  if (nodeStates.size !== definition.nodes.length || linkStates.size !== definition.links.length) {
    throw new Error('Topology definitions do not match the live resource set.');
  }

  const nodes = definition.nodes.map((node) => {
    const state = required(nodeStates.get(node.id));
    const weights = state.routingWeight;
    if (weights !== undefined) {
      const valid = node.kind === 'backend' && node.routingWeight !== undefined
        && isWeightStages(weights);
      if (!valid) throw new Error('The live routing weights are incomplete.');
    }
    return {
      ...node,
      // Runtime weights can change while the cached topology revision stays the same.
      routingWeight: weights === undefined ? node.routingWeight : { ...required(node.routingWeight), ...weights },
      metrics: node.metrics.map((metric) => metricValue(metric, state.metrics)),
      active: state.active,
      tcpPhase: state.tcpPhase,
      tcpState: state.tcpState,
      closeOutcome: state.closeOutcome,
      traffic: state.traffic,
    };
  });
  const groups = new Map(nodes.filter(node => node.kind === 'clientGroup').map(node => [node.id, node]));
  const links = definition.links.map((link) => {
    required(nodeDefinitions.get(link.source));
    required(nodeDefinitions.get(link.target));
    const group = groups.get(link.source) ?? groups.get(link.target);
    const direction = group?.id === link.source ? 'toLB' : 'fromLB';
    const metric = (key: string) => group?.metrics.find(item => item.key === key)?.value;
    const minimum = metric(`${direction}MinimumBitsPerSecond`);
    const maximum = metric(`${direction}MaximumBitsPerSecond`);
    const bandwidthRange = minimum !== undefined && maximum !== undefined
      ? { minimum, maximum }
      : undefined;
    return {
      ...link,
      stats: required(linkStates.get(link.id)).stats,
      ...(group && {
        memberCount: metric('clientCount') ?? 0,
        bandwidthRange,
      }),
    };
  });

  let ingress;
  if (Boolean(definition.interfaces) !== Boolean(frame.topology.interfaces)) {
    throw new Error('Topology definitions do not cover the live interface resources.');
  }
  const interfaces = definition.interfaces ? mapInterfaces(definition.interfaces, (resource, side, direction) => ({
    config: resource.config,
    stats: required(frame.topology.interfaces)[side][direction].stats,
  })) : undefined;
  if (definition.ingress) {
    const state = required(frame.topology.ingress);
    const queues = indexById(state.queues);
    ingress = {
      config: definition.ingress.config,
      stats: state.stats,
      queues: definition.ingress.queues.map((queue) => ({
        ...queue,
        stats: required(queues.get(queue.id)).stats,
      })),
    };
  }

  const servers = frame.servers.map((server) => {
    const identity = required(serverDefinitions.get(server.id));
    return {
      server: {
        ID: identity.id,
        Admission: server.admission,
        Name: identity.name,
        Address: identity.address,
        Port: identity.port,
        Active: server.active,
        ActiveConnections: server.activeConnections,
        HalfOpenConnections: server.halfOpenConnections,
        MaxHalfOpen: server.maxHalfOpen,
        PeakHalfOpenConnections: server.peakHalfOpenConnections,
        LatencyP95Milli: server.latencyP95Milli,
        NumberOfHandledPackets: server.numberOfHandledPackets,
        ReceivedPayloadBytes: server.receivedPayloadBytes,
      },
      clients: server.clients.map((client) => ({
        sourceMode: client.sourceMode,
        Key: required(required(nodeDefinitions.get(client.id)).clientKey),
        RetrySyn: client.retrySyn,
        RetryData: client.retryData,
        AcknowledgedPayloadBytes: client.acknowledgedPayloadBytes,
        Transfer: client.transfer,
        Connection: client.connection,
        ...(client.recovery === undefined ? {} : { recovery: client.recovery }),
      })),
    };
  });

  return {
    mode: frame.mode,
    algorithm: frame.algorithm,
    simulation: frame.simulation,
    servers,
    topology: {
      nodes, links, ingress,
      ...(definition.forwardingMode ? { forwardingMode: definition.forwardingMode } : {}),
      ...(definition.interfaceProfile ? { interfaceProfile: definition.interfaceProfile } : {}),
      ...(interfaces ? { interfaces } : {}),
    },
  };
}

// Idle is self-contained and clears the graph without waiting for HTTP.
export function idleSnapshot(frame: SimulationSnapshot): LoadBalancerState {
  return {
    mode: frame.mode,
    algorithm: frame.algorithm,
    simulation: frame.simulation,
    servers: [],
    topology: { nodes: [], links: [] },
  };
}
