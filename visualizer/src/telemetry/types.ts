import type { ClientConnection, ClientKey, ClientRecovery, ClientTransfer, SimulationMetadata } from '../types';
import type { SourceMode } from '../scenarios/types';
import type { AdmissionStats } from './admission';
import type {
  TopologyLinkConfig,
  TopologyLinkStats,
  TopologyTraffic,
  RoutingWeight,
  Interfaces,
} from '../topology/types';

// These are numeric live-view projections, not the exact archive representation.
// Results uses telemetrySource() before hydration to retain original integer digits.
// HTTP carries resource identities and settings only when the topology changes.
export interface MetricDefinition {
  key: string;
  label: string;
  unit?: string;
  value?: number;
}

export interface NodeDefinition {
  id: string;
  kind: string;
  label: string;
  resourceId?: string;
  groupId?: string;
  sourceMode?: SourceMode;
  description?: string;
  address?: string;
  packetProcessingTimeProfile?: string;
  forwardingMode?: 'nat' | 'dsr' | 'tunnel';
  interfaceProfile?: 'separate';
  weightPolicy?: string;
  egressPolicy?: string;
  routingWeight?: RoutingWeight;
  metrics: MetricDefinition[];
  clientKey?: ClientKey;
}

export interface LinkDefinition {
  id: string;
  label: string;
  source: string;
  target: string;
  config: TopologyLinkConfig;
}

export interface IngressDefinition {
  config: TopologyLinkConfig;
  queues: {
    id: string;
    side: 'clients' | 'backends';
    label: string;
    capacity: number;
  }[];
}

export interface ServerDefinition {
  id: string;
  name: string;
  address: string;
  port: number;
}

export interface TopologyDefinition {
  forwardingMode?: 'nat' | 'dsr' | 'tunnel';
  interfaceProfile?: 'separate';
  interfaces?: Interfaces<{ config: TopologyLinkConfig }>;
  runId: string;
  revision: string;
  nodes: NodeDefinition[];
  links: LinkDefinition[];
  ingress?: IngressDefinition;
  servers: ServerDefinition[];
}

// Each frame is a complete current measurement, independent of skipped frames.
export interface NodeTelemetry {
  id: string;
  routingWeight?: Pick<RoutingWeight, 'base' | 'proposed' | 'applied'>;
  active?: boolean;
  tcpPhase?: string;
  tcpState?: string;
  closeOutcome?: string;
  metrics: Record<string, number>;
  traffic?: TopologyTraffic;
}

export interface ServerTelemetry {
  id: string;
  admission?: AdmissionStats;
  active: boolean;
  activeConnections: number;
  halfOpenConnections: number;
  maxHalfOpen?: number;
  peakHalfOpenConnections?: number;
  latencyP95Milli: number;
  numberOfHandledPackets: number;
  receivedPayloadBytes?: number;
  cpuUsage?: number;
  clients: {
    id: string;
    sourceMode?: SourceMode;
    retrySyn: number;
    retryData: number;
    acknowledgedPayloadBytes?: number;
    transfer?: ClientTransfer;
    connection?: ClientConnection;
    recovery?: ClientRecovery;
  }[];
}

export interface SimulationSnapshot {
  type: 'simulationSnapshot';
  snapshotVersion: 1;
  simulation: SimulationMetadata;
  mode: string;
  algorithm: string;
  servers: ServerTelemetry[];
  topology: {
    revision: string;
    nodes: NodeTelemetry[];
    links: { id: string; stats: TopologyLinkStats }[];
    ingress?: {
      stats: TopologyLinkStats;
      queues: { id: string; stats: TopologyLinkStats }[];
    };
    interfaces?: Interfaces<{ stats: TopologyLinkStats }>;
  };
}

// End events carry their own topology: current HTTP may already describe the next run.
export interface SimulationEnded {
  type: 'simulationEnded';
  runId: string;
  reason: 'finished' | 'failed' | 'stopped';
  commandId?: string;
  finalSnapshot: SimulationSnapshot | null;
  topologyDefinition: TopologyDefinition | null;
}
