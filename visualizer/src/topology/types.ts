import type { ScenarioBandwidthProcess, ScenarioLossProcess, ScenarioDuplication, SourceMode } from '../scenarios/types';
import type { BackendCapacity } from '../scenarios/capacity';

// Snapshot DTOs describe the physical graph; grouping adds explicit view metadata.
export interface TopologyMetric {
  key: string;
  label: string;
  value: number;
  unit?: string;
}

// A default declaration and an explicit 1 have the same value but different provenance.
export interface RoutingWeight {
  declared: number;
  explicit: boolean;
  base: number; // Starting value supplied by manual or auto settings.
  proposed: number; // Controller request before availability checks.
  applied: number; // Value used for new mappings after health and drain checks.
  capacity?: BackendCapacity;
}

export interface TopologyNode {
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
  active?: boolean;
  tcpPhase?: string;
  tcpState?: string;
  closeOutcome?: string;
  metrics: TopologyMetric[];
  traffic?: TopologyTraffic;
}

// Measured wire-byte rates share the previous virtual sampling window.
export interface TopologyTraffic {
  transmitBytesPerSecond: number;
  receiveBytesPerSecond: number;
  sampleWindowSeconds: number;
}

export interface TopologyLinkConfig {
  bandwidthBitsPerSecond: number;
  packetTravelTimeMs: number;
  queueCapacity: number;
  lossRate: number;
  queuePolicy?: '' | 'tailDrop' | 'threshold' | 'sojournThreshold';
  congestionSojournThresholdNanoseconds?: number;
  congestionThresholdPercent?: number;
  congestionSignalProbability?: number;
  packetTravelTimeProfile?: string;
  bandwidthProcess?: ScenarioBandwidthProcess;
  lossProcess?: ScenarioLossProcess;
  duplication?: ScenarioDuplication;
}

export interface TopologyLinkStats {
  queueWaitNanoseconds?: number;
  queueWaitOverflow?: boolean;
  transmittedBytes?: number;
  queuedPackets: number;
  transmitting: boolean;
  travellingPackets: number;
  offeredPackets: number;
  offeredBytes: number;
  acceptedPackets: number;
  acceptedBytes: number;
  queueDroppedPackets: number;
  queueDroppedBytes: number;
  ecnMarkedPackets?: number;
  ecnMarkedBytes?: number;
  congestionDroppedPackets?: number;
  congestionDroppedBytes?: number;
  lostPackets: number;
  lostBytes: number;
  deliveredPackets: number;
  deliveredBytes: number;
  duplicatedPackets?: number;
  duplicatedBytes?: number;
  availableBandwidthBitsPerSecond?: number;
  effectiveLossRate?: number;
  badLossPeriod?: boolean;
}

export interface TopologyLink {
  id: string;
  label: string;
  source: string;
  target: string;
  config: TopologyLinkConfig;
  stats: TopologyLinkStats;
  memberCount?: number; // UI bundles only: number of independent physical links.
  bandwidthRange?: { minimum: number; maximum: number };
}

export interface TopologyGraph {
  forwardingMode?: 'nat' | 'dsr' | 'tunnel';
  interfaceProfile?: 'separate';
  interfaces?: Interfaces<InterfaceResource>;
  nodes: TopologyNode[];
  links: TopologyLink[];
  ingress?: TopologyIngress;
}

// Configuration diagrams share the canvas without inventing measured counters.
export type DiagramLink = Omit<TopologyLink, 'stats'> & { stats?: TopologyLinkStats };

export interface DiagramGraph {
  forwardingMode?: 'nat' | 'dsr' | 'tunnel';
  interfaceProfile?: 'separate';
  interfaces?: Interfaces<Omit<InterfaceResource, 'stats'> & { stats?: TopologyLinkStats }>;
  nodes: TopologyNode[];
  links: DiagramLink[];
  ingress?: TopologyIngress;
}

// Two full-duplex NICs, each with independent receive and transmit resources.
export interface Interfaces<T> {
  client: { rx: T; tx: T };
  backend: { rx: T; tx: T };
}

export interface InterfaceResource {
  config: TopologyLinkConfig;
  stats: TopologyLinkStats;
}

export type DiagramMode = 'live' | 'planned';

// Separate input queues feed one shared physical receiver and bitrate limit.
export interface TopologyIngress {
  config: TopologyLinkConfig;
  stats: TopologyLinkStats;
  queues: TopologyInputQueue[];
}

// Counters belong to one input side; capacity counts its waiting slots only.
export interface TopologyInputQueue {
  id: string;
  side: 'clients' | 'backends';
  label: string;
  capacity: number;
  stats: TopologyLinkStats;
}

export type TopologySelection = {
  kind: 'node' | 'link';
  id: string;
} | null;

// Search entries refer to either a physical resource or a displayed group.
export interface TopologySearchOption {
  kind: 'node' | 'link';
  id: string;
  label: string;
  detail: string;
}
