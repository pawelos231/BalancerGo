import type { ControlRecord, ControlSource } from '../telemetry/control-plane.ts';

const reasons: Record<ControlRecord['reason'], string> = {
  initial: 'Initial weights',
  'static-base': 'Static base weights',
  'base-reset': 'Base weight changed',
  'backend-retired': 'Backend removed',
  'health-unhealthy': 'Probe health excluded backend',
  'health-recovered': 'Probe health restored backend',
  'drain-started': 'Drain started',
  'drain-ended': 'Drain ended',
  'source-restored': 'Fresh measurements resumed',
  'missing-probe': 'Waiting for probe results',
  'stale-probe': 'Probe result is stale',
  'missing-report': 'Waiting for resource reports',
  'stale-report': 'Resource report is stale',
  'unknown-pressure': 'Reported pressure unavailable',
  'latency-high': 'High-latency streak',
  'latency-low': 'Low-latency streak',
  'latency-band': 'Latency between thresholds',
  'load-high': 'High-load streak',
  'load-low': 'Low-load streak',
  'load-band': 'Load between thresholds',
  'latency-feedback': 'Latency feedback adjustment',
  'load-feedback': 'Load feedback adjustment',
  'proposal-rejected': 'Proposal batch rejected',
  'proposal-changed': 'Proposed weight changed',
  'decision-cpu-rejected': 'CPU rejected decision work',
  'configuration-changed': 'Configuration changed',
  'controller-replaced': 'Controller replaced',
};

export function controlReason(reason: ControlRecord['reason']): string {
  return reasons[reason];
}

export function controlNumber(value: number): string {
  return new Intl.NumberFormat('en-US', { maximumSignificantDigits: 6 }).format(value);
}

export function controlTime(value: number | undefined): string {
  return value === undefined ? 'Unavailable' : `${controlNumber(value)} s`;
}

export function controlCounter(value: string): string {
  return new Intl.NumberFormat('en-US').format(BigInt(value));
}

// Missing measurements stay visibly unavailable; measured zero keeps its real value.
export function controlSource(source: ControlSource): string {
  if (source.kind === 'configuration') return 'Configuration';
  if (source.kind === 'none') return 'No measurement';
  const parts: string[] = [];
  if (source.kind === 'probe' || source.kind === 'latency-probe') {
    const label = source.kind === 'latency-probe' ? 'Latency probe' : 'Health probe';
    parts.push(source.timedOut === true ? `${label} timeout`
      : source.responseTimeSeconds === undefined ? `${label}: no delivered result`
        : `${label} RTT ${controlNumber(source.responseTimeSeconds * 1_000)} ms`);
    parts.push(`replies ${source.probeReplyCount} / timeouts ${source.probeTimeoutCount}`);
  } else {
    parts.push(source.loadPressure === undefined ? 'Resource pressure unavailable'
      : `Load pressure ${controlNumber(source.loadPressure * 100)}%`);
    if (source.reportSequence !== undefined) parts.push(`report ${source.reportSequence}`);
  }
  if (source.measuredAtSeconds !== undefined) parts.push(`measured ${controlTime(source.measuredAtSeconds)}`);
  if (source.ageSeconds !== undefined) parts.push(`age ${controlTime(source.ageSeconds)}`);
  return parts.join(' · ');
}
