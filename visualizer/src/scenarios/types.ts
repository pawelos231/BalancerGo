import type { ExperimentContext } from '../experiment';
import type { RandomProfile } from './randomness';
import type { BackendCapacity } from './capacity';
import type { ResolvedBackendProtection } from './protection';

// Large integers stay as decimal strings so JSON round trips preserve every digit.
export type ExactInteger = number | string;

export interface ScenarioLinkConfig {
  bandwidthBitsPerSecond: ExactInteger;
  packetTravelTimeNanoseconds: ExactInteger;
  queueCapacity: ExactInteger;
  lossRate: number;
  queuePolicy?: '' | 'tailDrop' | 'threshold' | 'sojournThreshold';
  congestionSojournThresholdNanoseconds?: ExactInteger;
  congestionThresholdPercent?: number;
  congestionSignalProbability?: number;
  packetTravelTimeProfile?: string;
  bandwidthProcess?: ScenarioBandwidthProcess;
  lossProcess?: ScenarioLossProcess;
  duplication?: ScenarioDuplication;
}

// A period keeps one sampled bitrate; packets already transmitting retain their rate.
export interface ScenarioBandwidthProcess {
  valueProfile: string;
  intervalNanoseconds?: ExactInteger;
  intervalProfile?: string;
}

// Loss alternates between good and bad periods, starting in the good period.
export interface ScenarioLossProcess {
  goodLossRate: number;
  badLossRate: number;
  goodDurationNanoseconds?: ExactInteger;
  goodDurationProfile?: string;
  badDurationNanoseconds?: ExactInteger;
  badDurationProfile?: string;
}

// At most one extra copy is created per original packet; copies keep their TCP identity.
export interface ScenarioDuplication {
  probability: number;
  delayNanoseconds?: ExactInteger;
  delayProfile?: string;
}

// One integer selects an entry once at endpoint creation, shared by both directions.
export interface ScenarioInitialProfileSelection {
  distribution: string;
  profiles: string[];
}

// A scalar or a named nanosecond profile occupies virtual cores; scalar zero bypasses CPU.
export interface ScenarioHostConfig {
  cores?: ExactInteger;
  packetProcessingTimeNanoseconds?: ExactInteger;
  packetProcessingTimeProfile?: string;
  queueCapacity?: ExactInteger;
  availability?: ScenarioHostAvailability;
}

// Limited periods reduce available cores without preempting already started work.
export interface ScenarioHostAvailability {
  availableForNanoseconds?: ExactInteger;
  availableForProfile?: string;
  limitedForNanoseconds?: ExactInteger;
  limitedForProfile?: string;
  limitedCores: ExactInteger;
}

export interface ScenarioBackendAvailability {
  group?: string;
  upForNanoseconds?: ExactInteger;
  upForProfile?: string;
  downForNanoseconds?: ExactInteger;
  downForProfile?: string;
}

export type CongestionMode = 'reno' | 'newReno' | 'tahoe' | 'cubic' | 'bbr' | 'none';

// The initial window counts segments; the slow-start threshold counts payload bytes.
export interface ScenarioCongestionConfig {
  mode: CongestionMode;
  fastRetransmit: boolean;
  cubicFastConvergence: boolean;
  initialWindowSegments: ExactInteger;
  maximumWindowSegments?: ExactInteger;
  initialSlowStartThresholdBytes: ExactInteger;
}

// RTT-based estimation and timeout backoff can be enabled independently.
export interface ScenarioRTOConfig {
  mode: 'fixed' | 'adaptive';
  exponentialBackoff: boolean;
  initialTimeoutNanoseconds: ExactInteger;
  minimumTimeoutNanoseconds: ExactInteger;
  maximumTimeoutNanoseconds: ExactInteger;
}

export interface ScenarioCloseConfig {
  mslNanoseconds: ExactInteger;
  finWaitTimeoutNanoseconds: ExactInteger;
  maxFINRetries: ExactInteger;
}

// Ordinary data ACKs wait for this packet count or the virtual timer.
export interface ScenarioDelayedACKConfig {
  enabled: boolean;
  segmentsPerACK: ExactInteger;
  maxDelayNanoseconds: ExactInteger;
}

export interface ScenarioStream {
  packets: ExactInteger;
  bytes: ExactInteger;
  packetGapNanoseconds: ExactInteger;
  bytesProfile?: string;
  packetGapProfile?: string;
  holdOpenNanoseconds?: ExactInteger;
  holdOpenProfile?: string;
  disconnectAfterNanoseconds?: ExactInteger;
  disconnectAfterProfile?: string;
  activity?: ScenarioSourceActivity;
}

// Active/idle periods describe source availability, independently of TCP windows.
export interface ScenarioSourceActivity {
  activeTimeNanoseconds?: ExactInteger;
  activeTimeProfile?: string;
  idleTimeNanoseconds?: ExactInteger;
  idleTimeProfile?: string;
}

export interface ScenarioExecution {
  durationNanoseconds: ExactInteger;
  snapshotIntervalNanoseconds: ExactInteger;
  seed: ExactInteger;
  speed: number;
  maxEvents: ExactInteger;
}

// Manual uses backend declarations; auto calculates base weights from configured resources.
export interface ScenarioBaseWeightConfig {
  policy: 'manual' | 'auto';
}

// Control-plane settings are independent of the algorithm that selects a backend.
// Omitted or null fields keep the defaults without changing the source document.
export interface ScenarioControlPlaneConfig {
  policy?: ControlPlanePolicy | null;
  // Nominal virtual cadence for dedicated latency attempts or delivered resource reports.
  reportIntervalNanoseconds?: ExactInteger | null;
  decisionClock?: 'virtual' | 'real' | null;
  decisionIntervalNanoseconds?: ExactInteger | null;
  freshnessWindowNanoseconds?: ExactInteger | null;
  latencyThreshold?: ScenarioLatencyThresholdConfig | null;
  loadThreshold?: ScenarioLoadThresholdConfig | null;
  latencyFeedback?: ScenarioLatencyFeedbackConfig | null;
  loadFeedback?: ScenarioLoadFeedbackConfig | null;
}

export type ControlPlanePolicy =
  'static' | 'latency-threshold' | 'load-threshold' | 'latency-feedback' | 'load-feedback';

// Consecutive high/low probe results reduce or restore a fraction of the base weight.
export interface ScenarioLatencyThresholdConfig {
  highNanoseconds?: ExactInteger | null;
  lowNanoseconds?: ExactInteger | null;
  highSamples?: ExactInteger | null;
  lowSamples?: ExactInteger | null;
  reducedFactor?: number | null;
}

export interface ResolvedLatencyThresholdConfig {
  highNanoseconds: ExactInteger;
  lowNanoseconds: ExactInteger;
  highSamples: ExactInteger;
  lowSamples: ExactInteger;
  reducedFactor: number;
}

// Load pressure is a fraction: 0.8 means 80% CPU use or queue occupancy.
export interface ScenarioLoadThresholdConfig {
  high?: number | null;
  low?: number | null;
  highSamples?: ExactInteger | null;
  lowSamples?: ExactInteger | null;
  reducedFactor?: number | null;
}

export interface ResolvedLoadThresholdConfig {
  high: number;
  low: number;
  highSamples: ExactInteger;
  lowSamples: ExactInteger;
  reducedFactor: number;
}

// A reference RTT sets the desired weight; smoothing controls each step toward it.
export interface ScenarioLatencyFeedbackConfig {
  referenceNanoseconds?: ExactInteger | null;
  smoothing?: number | null;
  minimumFactor?: number | null;
}

export interface ResolvedLatencyFeedbackConfig {
  referenceNanoseconds: ExactInteger;
  smoothing: number;
  minimumFactor: number;
}

// Correct the current proposal toward a desired resource pressure, one report at a time.
export interface ScenarioLoadFeedbackConfig {
  targetPressure?: number | null;
  smoothing?: number | null;
  minimumFactor?: number | null;
}

export interface ResolvedLoadFeedbackConfig {
  targetPressure: number;
  smoothing: number;
  minimumFactor: number;
}

// Concrete controller settings returned by authoritative scenario validation.
export interface ResolvedControlPlaneConfig {
  policy: ControlPlanePolicy;
  reportIntervalNanoseconds: ExactInteger;
  decisionClock: 'virtual' | 'real';
  decisionIntervalNanoseconds: ExactInteger;
  freshnessWindowNanoseconds: ExactInteger;
  latencyThreshold?: ResolvedLatencyThresholdConfig;
  loadThreshold?: ResolvedLoadThresholdConfig;
  latencyFeedback?: ResolvedLatencyFeedbackConfig;
  loadFeedback?: ResolvedLoadFeedbackConfig;
}

// Omitted and null values use the run-wide backend probe defaults.
export interface ScenarioHealthCheckConfig {
  intervalNanoseconds?: ExactInteger | null;
  timeoutNanoseconds?: ExactInteger | null;
  failureThreshold?: ExactInteger | null;
  successThreshold?: ExactInteger | null;
}

// Effective probe settings returned by authoritative backend validation.
export interface ResolvedHealthCheckConfig {
  intervalNanoseconds: ExactInteger;
  timeoutNanoseconds: ExactInteger;
  failureThreshold: ExactInteger;
  successThreshold: ExactInteger;
}

// Go pointer fields accept omission or null; explicit zero remains an override.
export type NullablePatch<T> = { [Key in keyof T]?: T[Key] | null };
export type ScenarioLinkPatch = NullablePatch<ScenarioLinkConfig>;
export type ScenarioHostPatch = NullablePatch<ScenarioHostConfig>;
export type ScenarioStreamPatch = NullablePatch<ScenarioStream>;

// Fixed settings stay constant; state keys are exact decimal virtual nanoseconds.
// The same document is used by the JSON editor, files and runtime admission.
export interface Scenario {
  scenarioVersion: ExactInteger;
  fixed: {
    execution: ScenarioExecution;
    tcp: ScenarioTCPConfig;
    loadBalancer: ScenarioFixedLoadBalancerConfig;
    baseWeights?: ScenarioBaseWeightConfig | null;
    controlPlane?: ScenarioControlPlaneConfig | null;
    healthChecks?: ScenarioHealthCheckConfig | null;
    network: ScenarioNetworkConfig;
    workload: { defaults: ScenarioStream };
    // Definitions affect execution only when a model field explicitly selects one.
    randomProfiles?: Record<string, RandomProfile>;
  };
  states: Record<string, ScenarioState>;
}

export interface ScenarioFixedLoadBalancerConfig {
  id: string;
  forwardingMode?: '' | 'nat' | 'dsr' | 'tunnel';
  egressPolicy?: string;
  interfaceProfile?: '' | 'shared' | 'separate';
}

// Interfaces add rate and waiting-capacity settings without another travel/loss stage.
export interface ScenarioInterfaceResourcePatch {
  bandwidthBitsPerSecond?: ExactInteger | null;
  queueCapacity?: ExactInteger | null;
}

export interface ScenarioInterfaceConfig {
  rx?: ScenarioInterfaceResourcePatch;
  tx?: ScenarioInterfaceResourcePatch;
}

export interface ScenarioInterfacesConfig {
  client?: ScenarioInterfaceConfig;
  backend?: ScenarioInterfaceConfig;
}

export interface ResolvedInterfacesConfig {
  client: { rx: ScenarioLinkConfig; tx: ScenarioLinkConfig };
  backend: { rx: ScenarioLinkConfig; tx: ScenarioLinkConfig };
}

// Every state is complete; omitted entities are removed, not inherited.
export interface ScenarioState {
  resources: {
    loadBalancer: ScenarioLoadBalancerState;
    backends: ScenarioBackendState[];
  };
  workload: { clientGroups: ScenarioClientGroup[] };
}

// These defaults and profiles apply independently in every state.
export interface ScenarioNetworkConfig {
  defaults: ScenarioLinkConfig;
  profiles: { id: string; config: ScenarioLinkPatch }[];
}

export interface ScenarioEndpointNetwork {
  profile: string;
  toLoadBalancer: ScenarioLinkPatch;
  fromLoadBalancer: ScenarioLinkPatch;
  initialProfileSelection?: ScenarioInitialProfileSelection | null;
}

// Algorithm changes affect new mappings; idle limits also apply to existing ones.
export interface ScenarioLoadBalancerState {
  algorithm: string;
  hashVirtualNodes?: ExactInteger | null; // Consistent hashing only; omitted/null uses 128.
  maglevTableSize?: ExactInteger | null; // Maglev only; omitted/null uses 65537.
  host?: ScenarioHostPatch;
  ingress: ScenarioLinkConfig;
  interfaces?: ScenarioInterfacesConfig | null;
  forwardingBitsPerSecond: ExactInteger;
  mappingTimeouts: ScenarioMappingTimeouts;
}

export interface ScenarioMappingTimeouts {
  halfOpenIdleTimeoutNanoseconds?: ExactInteger | null;
  establishedIdleTimeoutNanoseconds?: ExactInteger | null;
  closingIdleTimeoutNanoseconds?: ExactInteger | null;
  resetIdleTimeoutNanoseconds?: ExactInteger | null;
}

// Availability describes the backend itself; health observed by the LB is runtime state.
export interface ScenarioBackendState {
  id: string;
  // Zero blocks new mappings; existing connections keep their backend.
  weight?: number | null;
  name?: string;
  address: string;
  port: ExactInteger;
  network: ScenarioEndpointNetwork;
  host?: ScenarioHostPatch;
  physicalAvailable?: boolean | null;
  administrativeState?: 'active' | 'drain' | null;
  availability?: ScenarioBackendAvailability | null;
  protection?: ScenarioBackendProtection | null;
}

// Omitted handshake limits use 100; absent/null rate scopes stay disabled.
export interface ScenarioBackendProtection {
  handshakeLimit?: ExactInteger | null;
  synCookies?: SynCookieMode | null;
  rateLimits?: {
    ip?: ScenarioRateLimit | null;
    global?: ScenarioRateLimit | null;
  } | null;
}

export type SynCookieMode = 'off' | 'on-overflow';

export interface ScenarioRateLimit {
  packetsPerSecond: ExactInteger;
  burstPackets: ExactInteger;
}

// Count is a lifetime birth budget. Existing clients survive a smaller budget.
export interface ScenarioClientGroup {
  id: string;
  sourceMode?: SourceMode | null;
  count: ExactInteger;
  startAtNanoseconds: ExactInteger;
  clientGapNanoseconds: ExactInteger;
  clientGapProfile?: string | null;
  network: ScenarioEndpointNetwork;
  stream: ScenarioStreamPatch;
  overrides?: {
    index: ExactInteger;
    network: ScenarioEndpointNetwork;
    stream: ScenarioStreamPatch;
  }[];
}

// SYN-only births emit one SYN without starting a TCP transfer or retry timers.
export type SourceMode = 'tcp' | 'syn-only';

// TCP remains fixed for a run; nested settings fill omitted fields from model defaults.
export interface ScenarioTCPConfig {
  mssBytes?: ExactInteger | null;
  receiveBufferBytes?: ExactInteger | null;
  windowScaling?: boolean | null;
  recovery?: 'classic' | 'prr' | null;
  sackEnabled?: boolean | null;
  ECNenabled?: boolean | null;
  delayedAck?: NullablePatch<ScenarioDelayedACKConfig>;
  rto?: NullablePatch<ScenarioRTOConfig>;
  close?: NullablePatch<ScenarioCloseConfig>;
  congestionControl?: NullablePatch<ScenarioCongestionConfig>;
  clientIdleTimeoutNanoseconds?: ExactInteger | null;
  backendHalfOpenIdleTimeoutNanoseconds?: ExactInteger | null;
  backendEstablishedIdleTimeoutNanoseconds?: ExactInteger | null;
}

export interface ScenarioSummary {
  totalClients: ExactInteger;
  backendCount: ExactInteger;
  clientGroupCount: ExactInteger;
}

export interface ValidatedScenario {
  scenario: Scenario;
  summary: ScenarioSummary;
  resolved?: ResolvedScenario;
  warnings?: ScenarioValidationWarning[];
}

export interface ScenarioValidationWarning {
  code: 'manual_weight_ignored';
  backendId: string;
  stateAtNanoseconds: string;
  path: string;
  declaredWeight: number;
}

// The applied native document and its server projection travel together.
export interface ScenarioPreview {
  scenario: Scenario;
  resolved?: ResolvedScenario;
}

export interface ResolvedBackend {
  id: string;
  weight: number;
  weightDeclared: boolean;
  // Nominal manual/auto value before controller proposals and availability checks.
  baseWeight: number;
  capacity?: BackendCapacity;
  protection: ResolvedBackendProtection;
}

// Read-only settings after the backend applies profiles and endpoint overrides.
// Client groups stay compact; the native Scenario remains the file and Start format.
export interface ResolvedScenario {
  scenarioVersion: ExactInteger;
  fixed: {
    execution: ScenarioExecution;
    tcp: Record<string, unknown>;
    loadBalancer: ScenarioFixedLoadBalancerConfig;
    baseWeights?: ScenarioBaseWeightConfig;
    controlPlane: ResolvedControlPlaneConfig;
    healthChecks?: ResolvedHealthCheckConfig;
    networkDefaults: ScenarioLinkConfig;
    defaultStream: ScenarioStream;
  };
  states: {
    atNanoseconds: ExactInteger;
    loadBalancer: Record<string, unknown>;
    backends: ResolvedBackend[];
    clientGroups: unknown[];
    totalClients: ExactInteger;
  }[];
  totalClients: ExactInteger;
}

// Both directions have concrete values, with no inherited patches left to apply.
export interface ResolvedLinks {
  toLoadBalancer: ScenarioLinkConfig;
  fromLoadBalancer: ScenarioLinkConfig;
  initialProfileSelection?: ScenarioInitialProfileSelection;
  // Checked alternatives retain group patches when a client adds its own overrides.
  initialProfileCandidates?: { toLoadBalancer: ScenarioLinkConfig; fromLoadBalancer: ScenarioLinkConfig }[];
}

export interface SimulationReceipt {
  runId: string;
  status: 'accepted';
}

export interface CurrentSimulation {
  runId: string;
  status: 'accepted' | 'running' | 'finished' | 'failed';
  scenario: Scenario;
  experiment: ExperimentContext;
}
