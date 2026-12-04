import type { ReadyResultEntry } from './repository.ts';
import type { ResultsHistoryState } from './history.ts';
import type { CollectedSample, PublicationRange, ResultCoverage, RunResult, SampleReference } from './types.ts';
import type { ExactTelemetry } from '../telemetry/exact.ts';
import type { NodeDefinition } from '../telemetry/types.ts';
import { isControlPlaneHistory, isControlPlaneSummary, type ControlPlaneView } from '../telemetry/control-plane.ts';

export type DisplayValue = number | string | boolean | null | undefined;
export type FinishedResultSaveState = 'unavailable' | 'preparing' | 'ready' | 'saved';

// Only the recorded terminal publication owns history; earlier samples supply summary at most.
export function resultControlPlane(result: RunResult): ControlPlaneView | undefined {
  const terminal = result.collection.samples.find(sample =>
    sample.publicationSequence === result.collection.terminalPublicationSequence);
  const latest = terminal ?? result.collection.samples.find(sample =>
    sample.publicationSequence === result.summary.observation?.publicationSequence);
  const metadata = latest?.snapshot.simulation;
  if (!isControlPlaneSummary(metadata?.controlPlane)) return undefined;
  const history = terminal?.snapshot.simulation.controlPlaneHistory;
  return {
    summary: metadata.controlPlane,
    ...(isControlPlaneHistory(history) ? { history } : {}),
  };
}

// A cached definition keeps input metadata; its selected sample supplies current weights.
// This also reads old Results unchanged when they have only a recorded nominal value.
export function resourceRoutingWeight(
  node: ExactTelemetry<NodeDefinition>,
  observation: Pick<SampleReference, 'publicationSequence' | 'topologyRevision'>,
  samples: readonly CollectedSample[],
) {
  if (!node.routingWeight) return undefined;
  const sample = samples.find(sample => sample.publicationSequence === observation.publicationSequence
    && sample.snapshot.topology.revision === observation.topologyRevision);
  const stages = sample?.snapshot.topology.nodes.find(value => value.id === node.id)?.routingWeight;
  return stages ? { ...node.routingWeight, ...stages } : node.routingWeight;
}

// An unfinished storage write may leave both an index entry and a retry candidate.
// Keep Save available until that candidate has been saved successfully.
export function finishedResultSaveState(
  runId: string | undefined,
  history: Pick<ResultsHistoryState, 'candidates' | 'preparing' | 'entries'>,
): FinishedResultSaveState {
  if (!runId) return 'unavailable';

  if (history.candidates.some(candidate => candidate.runId === runId)) return 'ready';
  if (history.preparing.includes(runId)) return 'preparing';

  const saved = history.entries.some(entry => entry.status === 'ready' && entry.runId === runId);
  return saved ? 'saved' : 'unavailable';
}

// Decimal counter strings never pass through Number or locale formatting.
export function exactValue(value: DisplayValue): string {
  if (value === null || value === undefined) return 'Unavailable';
  if (typeof value === 'boolean') return value ? 'Yes' : 'No';
  return String(value);
}

export function approximateValue(value: number | string | null | undefined, unit = '', factor = 1): string {
  if (value === null || value === undefined) return 'Unavailable';
  const numeric = Number(value) * factor;
  if (!Number.isFinite(numeric)) return 'Unavailable';
  const formatted = new Intl.NumberFormat('en-US', { maximumSignificantDigits: 6 }).format(numeric);
  return `≈ ${formatted}${unit ? ` ${unit}` : ''}`;
}

// Compact labels are for presentation; stored counters and exports stay exact.
export function resultCount(value: number | string | null | undefined): string {
  if (value === null || value === undefined || !/^\d+$/.test(String(value))) return 'Unavailable';
  const counter = BigInt(value);
  return new Intl.NumberFormat('en-US', {
    notation: counter < 10_000n ? 'standard' : 'compact',
    maximumFractionDigits: 1,
  }).format(counter).replace('K', 'k');
}

export function resultDuration(seconds: number | string | null | undefined): string {
  if (seconds === null || seconds === undefined) return 'Unavailable';
  const value = Number(seconds);
  if (!Number.isFinite(value) || value < 0) return 'Unavailable';
  const format = new Intl.NumberFormat('en-US', { maximumSignificantDigits: 3 });
  if (value > 0 && value < 1) {
    if (value < 1e-9) return '<1 ns';
    if (value < 1e-6) return `${format.format(value * 1e9)} ns`;
    if (value < 1e-3) return `${format.format(value * 1e6)} µs`;
    return `${format.format(value * 1e3)} ms`;
  }
  if (value < 60) return `${format.format(value)} s`;
  if (value < 3600) {
    const minutes = Math.floor(value / 60);
    const remainder = Math.floor(value % 60);
    return `${minutes} min${remainder ? ` ${remainder} s` : ''}`;
  }
  const hours = Math.floor(value / 3600);
  const minutes = Math.floor(value % 3600 / 60);
  return `${hours} h${minutes ? ` ${minutes} min` : ''}`;
}

export function resultAlgorithm(value: string | null | undefined): string {
  if (!value) return 'Algorithm unavailable';
  const label = value.replace(/([a-z])([A-Z])/g, '$1 $2').replace(/[_-]+/g, ' ');
  return label.charAt(0).toUpperCase() + label.slice(1);
}

export function clientTransferDurationValue(
  transfer: unknown,
  field: 'handshakeDurationSeconds' | 'payloadDurationSeconds',
): string {
  if (transfer === null || typeof transfer !== 'object' || Array.isArray(transfer)) return 'Unavailable';
  const source = transfer as Record<string, unknown>;
  const complete = field === 'handshakeDurationSeconds'
    ? source.handshakeCompleted === true : source.status === 'succeeded';
  const duration = source[field];
  if (!complete || typeof duration !== 'number' && typeof duration !== 'string') return 'Unavailable';
  return approximateValue(duration, 's');
}

export function resultDate(value: number | null): string {
  if (value === null || !Number.isFinite(value)) return 'Unavailable';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return 'Unavailable';
  return date.toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'medium' });
}

export function virtualRange(start: number | null, end: number | null): string {
  if (start === null && end === null) return 'Unavailable';
  return `${approximateValue(start)} – ${approximateValue(end)} virtual s`;
}

export function publicationRange(range: PublicationRange): string {
  return range.first === range.last ? range.first : `${range.first}–${range.last}`;
}

export function resultListEntry(result: RunResult): ReadyResultEntry {
  let start: number | null = null;
  let end: number | null = null;
  let algorithm: string | null = null;
  for (const sample of result.collection.samples) {
    start = start === null ? sample.virtualTimeSeconds : Math.min(start, sample.virtualTimeSeconds);
    end = end === null ? sample.virtualTimeSeconds : Math.max(end, sample.virtualTimeSeconds);
    if (sample.publicationSequence === result.summary.observation?.publicationSequence) {
      algorithm = sample.snapshot.algorithm;
    }
  }
  return {
    status: 'ready', id: result.id, runId: result.runId, resultVersion: result.resultVersion,
    receivedAt: result.completion.receivedAt, completionReason: result.completion.reason,
    complete: result.coverage.complete, sampleCount: result.collection.samples.length,
    virtualTimeStartSeconds: start, virtualTimeEndSeconds: end,
    seed: result.context.seed, model: result.context.experiment?.model ?? null, algorithm,
  };
}

export function coverageNotes(coverage: ResultCoverage): string[] {
  const notes: string[] = [];
  if (coverage.joinedAfterStart) notes.push('Observation joined after the run started.');
  if (coverage.publicationsBeforeFirstReceipt) {
    notes.push(`Publications before the first receipt: ${publicationRange(coverage.publicationsBeforeFirstReceipt)}.`);
  }
  if (coverage.unrecordedPublicationCount !== '0') {
    notes.push(`Unrecorded publications: ${coverage.unrecordedPublicationCount}.`);
  }
  if (coverage.disconnections) notes.push(`Connection interruptions: ${coverage.disconnections}.`);
  if (coverage.missingDefinitionRevisions.length) {
    notes.push(`Missing topology definitions: ${coverage.missingDefinitionRevisions.length} revision(s).`);
  }
  if (coverage.missingScenario) notes.push('The executed scenario is missing.');
  if (coverage.missingAuthoritativeScenario) notes.push('An authoritative backend scenario was not received.');
  if (coverage.missingExperiment) notes.push('The experiment manifest is missing.');
  if (coverage.metadataAfterFirstSample) notes.push('Scenario metadata arrived after the first sample.');
  if (coverage.terminalSampleMissing) notes.push('The terminal sample is missing; summary uses the last observation.');
  if (coverage.memoryLimited) notes.push('The collection memory budget was reached.');
  const limits = coverage.limits;
  for (const [label, count] of [
    ['samples', limits.droppedSamples], ['definitions', limits.droppedDefinitions],
    ['metadata deliveries', limits.droppedMetadata], ['observation markers', limits.droppedMarkers],
  ] as const) {
    if (count) notes.push(`Rejected ${label}: ${count}.`);
  }
  if (limits.markerLimitReached) notes.push('The observation marker limit was reached.');
  if (limits.terminalSnapshotDropped) notes.push('The terminal snapshot could not be retained.');
  return notes;
}

export function sourceExecutionError(result: RunResult): string | null {
  const sequence = result.summary.observation?.publicationSequence;
  const source = result.collection.samples.find(sample => sample.publicationSequence === sequence);
  return source?.snapshot.simulation.error ?? null;
}
