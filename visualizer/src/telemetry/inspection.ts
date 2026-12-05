import type { ClientKey } from '../types';
import type { SourceMode } from '../scenarios/types';
import type { TopologyGraph, TopologyLink, TopologyNode } from '../topology/types';
import { isControlPlaneDiagnostics, type ControlPlaneDiagnostics } from './control-plane.ts';
import { validInterfaces } from '../topology/interfaces.ts';
import { linkConfig, linkStats } from './network-resources.ts';

export interface InspectionTarget {
  kind: 'loadBalancer' | 'backend' | 'clientGroup' | 'client' | 'link';
  id: string;
  offset?: number;
  limit?: number;
  search?: string;
}

export interface InspectionRequest {
  runId: string;
  requestId: string;
  target: InspectionTarget | null;
}

export interface InspectionClient {
  id: string;
  sourceMode?: SourceMode;
  groupId: string;
  backendId?: string;
  key: ClientKey;
  active: boolean;
}

export interface InspectionData {
  controlPlane?: ControlPlaneDiagnostics;
  node?: TopologyNode;
  link?: TopologyLink;
  links?: TopologyLink[];
  ingress?: TopologyGraph['ingress'];
  interfaces?: TopologyGraph['interfaces'];
  clients?: InspectionClient[];
  totalClients: number;
  offset: number;
  limit: number;
  hasMore: boolean;
}

export interface InspectionSnapshot {
  type: 'inspectionSnapshot';
  runId: string;
  requestId: string;
  sampleSequence: string;
  virtualTimeSeconds: number;
  target: InspectionTarget | null;
  status: 'ready' | 'unavailable' | 'error';
  error?: string;
  data?: InspectionData;
}

export interface InspectionState {
  runId: string | null;
  requestId: string | null;
  target: InspectionTarget | null;
  status: 'idle' | 'loading' | 'ready' | 'unavailable' | 'error';
  snapshot: InspectionSnapshot | null;
  error: string | null;
}

function record(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === 'object' && !Array.isArray(value);
}

function validTarget(value: unknown): boolean {
  if (value === null) return true;
  if (!record(value)) return false;
  const kinds = ['loadBalancer', 'backend', 'clientGroup', 'client', 'link'];
  return typeof value.kind === 'string' && kinds.includes(value.kind)
    && typeof value.id === 'string' && value.id.length > 0;
}

function validNode(value: unknown): boolean {
  return record(value) && typeof value.id === 'string' && typeof value.kind === 'string'
    && (value.sourceMode === undefined || value.sourceMode === 'tcp' || value.sourceMode === 'syn-only')
    && (value.interfaceProfile === undefined || value.interfaceProfile === 'separate')
    && typeof value.label === 'string' && Array.isArray(value.metrics)
    && value.metrics.every(metric => record(metric)
      && typeof metric.key === 'string' && typeof metric.label === 'string'
      && typeof metric.value === 'number' && Number.isFinite(metric.value));
}

function validLink(value: unknown): boolean {
  return record(value) && typeof value.id === 'string' && typeof value.label === 'string'
    && typeof value.source === 'string' && typeof value.target === 'string'
    && record(value.config) && record(value.stats);
}

function validClient(value: unknown): boolean {
  return record(value) && typeof value.id === 'string' && typeof value.groupId === 'string'
    && (value.sourceMode === undefined || value.sourceMode === 'tcp' || value.sourceMode === 'syn-only')
    && typeof value.active === 'boolean' && record(value.key)
    && typeof value.key.SrcIP === 'string' && typeof value.key.DstIP === 'string'
    && Number.isSafeInteger(value.key.SrcPort) && Number.isSafeInteger(value.key.DstPort)
    && typeof value.key.Protocol === 'string';
}

// Detail replies have their own identity; they never enter the Results archive.
export function parseInspection(value: unknown): InspectionSnapshot | null {
  if (!record(value) || value.type !== 'inspectionSnapshot') return null;
  const sequence = value.sampleSequence;
  const validSequence = typeof sequence === 'string' && /^\d{1,20}$/.test(sequence);
  const validTime = typeof value.virtualTimeSeconds === 'number'
    && Number.isFinite(value.virtualTimeSeconds) && value.virtualTimeSeconds >= 0;
  const validStatus = ['ready', 'unavailable', 'error'].includes(String(value.status));
  if (typeof value.runId !== 'string' || typeof value.requestId !== 'string'
    || !validSequence || !validTime || !validStatus || !validTarget(value.target)) {
    throw new Error('The server sent invalid inspection details.');
  }
  if (value.status === 'ready') {
    const data = value.data;
    if (!record(data) || !Number.isSafeInteger(data.totalClients)
      || !Number.isSafeInteger(data.offset) || !Number.isSafeInteger(data.limit)
      || Number(data.totalClients) < 0 || Number(data.offset) < 0
      || Number(data.limit) < 0 || Number(data.limit) > 50
      || typeof data.hasMore !== 'boolean'
      || (data.node !== undefined && !validNode(data.node))
      || (data.link !== undefined && !validLink(data.link))
      || (data.links !== undefined && (!Array.isArray(data.links) || !data.links.every(validLink)))
      || (data.interfaces !== undefined && !validInterfaces(data.interfaces, resource => (
        record(resource) && linkConfig(resource.config) && linkStats(resource.stats)
      )))
      || (data.interfaces !== undefined && data.ingress !== undefined)
      || (data.clients !== undefined && (!Array.isArray(data.clients)
        || data.clients.length > 50 || !data.clients.every(validClient)))
      || (data.controlPlane !== undefined && !isControlPlaneDiagnostics(data.controlPlane))) {
      throw new Error('The server sent invalid inspection details.');
    }
    if (data.controlPlane !== undefined) {
      const target = value.target as InspectionTarget | null;
      const backend = (data.controlPlane as ControlPlaneDiagnostics).backend;
      if (target?.kind !== 'loadBalancer' && target?.kind !== 'backend'
        || target.kind === 'loadBalancer' && backend !== undefined
        || target.kind === 'backend' && backend === undefined) {
        throw new Error('The server sent controller details for a different resource kind.');
      }
    }
  }
  return value as unknown as InspectionSnapshot;
}

const emptyState = (): InspectionState => ({
  runId: null, requestId: null, target: null,
  status: 'idle', snapshot: null, error: null,
});

// One selection survives refreshes, but every new intent gets a fresh request ID.
// For example, A → close → A must reject the first A's late response.
export class InspectionSession {
  state = emptyState();
  private runId: string | null = null;
  private connected = false;
  private awaitingRun = true;
  private lastSequence: bigint | null = null;

  constructor(
    private readonly newRequestId: () => string,
    private readonly send: (request: InspectionRequest) => boolean,
    private readonly changed: (state: InspectionState) => void,
  ) {}

  private update(state: InspectionState) {
    this.state = state;
    this.changed(state);
  }

  openConnection() {
    this.connected = true;
    this.awaitingRun = true;
  }

  // Wait for a fresh run identity before restoring a disconnected selection.
  observeRun(runId: string | null) {
    this.awaitingRun = false;
    if (this.runId !== runId) {
      this.runId = runId;
      this.lastSequence = null;
      this.update(emptyState());
      return;
    }
    if (this.connected && this.state.target && this.state.requestId === null
      && this.state.status === 'loading') {
      this.select(this.state.target, true);
    }
  }

  select(target: InspectionTarget, force = false): boolean {
    if (!this.runId || !this.connected || this.awaitingRun) return false;
    const unchanged = JSON.stringify(this.state.target) === JSON.stringify(target);
    if (!force && unchanged && ['loading', 'ready'].includes(this.state.status)) return true;

    const request: InspectionRequest = {
      runId: this.runId, requestId: this.newRequestId(), target: { ...target },
    };
    this.lastSequence = null;
    this.update({ ...request, status: 'loading', snapshot: null, error: null });
    if (!this.send(request)) this.fail(request.requestId, 'Cannot request details while disconnected.');
    return true;
  }

  close() {
    if (this.runId && this.state.target && this.connected) {
      this.send({ runId: this.runId, requestId: this.newRequestId(), target: null });
    }
    this.lastSequence = null;
    this.update(emptyState());
  }

  disconnect() {
    this.connected = false;
    if (this.state.target) {
      this.update({ ...this.state, requestId: null, status: 'loading', snapshot: null, error: null });
    }
  }

  receive(snapshot: InspectionSnapshot): boolean {
    const current = this.state;
    if (!current.target || snapshot.runId !== current.runId
      || snapshot.requestId !== current.requestId) return false;
    const sequence = BigInt(snapshot.sampleSequence);
    if (this.lastSequence !== null && sequence < this.lastSequence) return false;
    this.lastSequence = sequence;
    this.update({ ...current, status: snapshot.status, snapshot, error: snapshot.error ?? null });
    return true;
  }

  // A timeout retires this token, so its late reply cannot replace a retry.
  fail(requestId: string, error: string) {
    if (this.state.requestId !== requestId) return;
    if (this.runId && this.connected) {
      this.send({ runId: this.runId, requestId: this.newRequestId(), target: null });
    }
    this.update({ ...this.state, requestId: null, status: 'error', error });
  }
}
