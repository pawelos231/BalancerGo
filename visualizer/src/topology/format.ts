import type { TopologyLink, TopologyMetric } from './types';
import type { ScenarioLinkConfig } from '../scenarios/types';

const bandwidthUnits = [
  [1e15, 'Pbit/s'],
  [1e12, 'Tbit/s'],
  [1e9, 'Gbit/s'],
  [1e6, 'Mbit/s'],
  [1e3, 'kbit/s'],
] as const;

const byteUnits = [
  [1e15, 'PB'],
  [1e12, 'TB'],
  [1e9, 'GB'],
  [1e6, 'MB'],
  [1e3, 'kB'],
] as const;

const kindLabels: Record<string, string> = {
  client: 'TCP client',
  clientGroup: 'Client group',
  loadBalancer: 'Load balancer',
  networkAggregator: 'Upstream aggregation',
  aggregationGuide: 'Illustrative junction',
  backend: 'Backend',
};

// Default 1 remains visibly different from a user who explicitly entered 1.
export function declaredWeightLabel(weight: { declared: number | string; explicit: boolean }): string {
  return `${weight.declared}${weight.explicit ? '' : ' (default)'}`;
}

export function formatNumber(value: number, maximumFractionDigits = 2): string {
  if (!Number.isFinite(value)) {
    return 'Unknown';
  }

  return value.toLocaleString('en-US', { maximumFractionDigits });
}

export type QueuePolicyConfig = Pick<
  ScenarioLinkConfig,
  'queuePolicy' | 'congestionSojournThresholdNanoseconds' | 'congestionThresholdPercent' | 'congestionSignalProbability'
>;

// Planned and live inspectors share policy labels; native durations keep their exact integers.
export function queuePolicyFacts(config: QueuePolicyConfig): { label: string; value: string }[] {
  const sojourn = config.queuePolicy === 'sojournThreshold';
  if (!sojourn && config.queuePolicy !== 'threshold') {
    return [{ label: 'Queue policy', value: 'Tail drop' }];
  }
  return [
    { label: 'Queue policy', value: sojourn ? 'Sojourn threshold signaling' : 'Threshold signaling' },
    sojourn
      ? { label: 'Waiting time threshold', value: `${BigInt(config.congestionSojournThresholdNanoseconds ?? 0).toLocaleString('en-US')} ns` }
      : { label: 'Waiting occupancy threshold', value: `${formatNumber(config.congestionThresholdPercent ?? 0, 4)}%` },
    { label: 'Signal probability at threshold', value: `${formatNumber((config.congestionSignalProbability ?? 0) * 100, 4)}%` },
  ];
}

// Empty native process blocks disable sampling and keep the physical scalar limit visible.
export function plannedLinkProcesses(link: ScenarioLinkConfig) {
  const bandwidth = link.bandwidthProcess?.valueProfile ? link.bandwidthProcess : undefined;
  const loss = link.lossProcess;
  const lossEnabled = loss && (loss.goodDurationProfile || loss.badDurationProfile ||
    BigInt(loss.goodDurationNanoseconds ?? 0) > 0n || BigInt(loss.badDurationNanoseconds ?? 0) > 0n);
  const duplication = link.duplication && link.duplication.probability > 0 ? link.duplication : undefined;

  return { bandwidth, loss: lossEnabled ? loss : undefined, duplication };
}

export function formatBandwidth(value: number): string {
  if (!Number.isFinite(value)) {
    return 'Unknown';
  }

  for (const [scale, unit] of bandwidthUnits) {
    if (value >= scale) {
      return `${formatNumber(value / scale)} ${unit}`;
    }
  }

  return `${formatNumber(value)} bit/s`;
}

export function formatBytes(value: number): string {
  for (const [scale, unit] of byteUnits) {
    if (value >= scale) {
      return `${formatNumber(value / scale)} ${unit}`;
    }
  }

  return `${formatNumber(value)} B`;
}

// Measured traffic uses bytes per second, separate from configured bitrates.
export function formatBytesPerSecond(value: number | undefined): string {
  if (value === undefined || !Number.isFinite(value) || value < 0) {
    return '—';
  }
  return `${formatBytes(value)}/s`;
}

export function formatMetric(metric: TopologyMetric): string {
  if (metric.key === 'maxHalfOpen' && metric.value === 0) return 'Unlimited';
  if (metric.key === 'hostUtilization') return `${formatNumber(metric.value * 100)}%`;
  switch (metric.unit) {
    case 'bytes':
    case 'B':
      return formatBytes(metric.value);
    case 'bit/s':
      return formatBandwidth(metric.value);
    default: {
      const suffix = metric.unit ? ` ${metric.unit}` : '';
      return `${formatNumber(metric.value)}${suffix}`;
    }
  }
}

export function kindLabel(kind: string): string {
  const fallback = kind
    .replace(/([a-z])([A-Z])/g, '$1 $2')
    .replace(/[_-]/g, ' ');

  return kindLabels[kind] ?? fallback;
}

// Transport phases stay readable in the inspector while retaining unknown future values.
export function tcpPhaseLabel(phase: string): string {
  const labels: Record<string, string> = {
    slowStart: 'Slow start',
    congestionAvoidance: 'Congestion avoidance',
    fastRecovery: 'Fast recovery',
    startup: 'BBR STARTUP',
    drain: 'BBR DRAIN',
    probeBW: 'BBR PROBE_BW',
    probeRTT: 'BBR PROBE_RTT',
    disabled: 'Disabled',
  };
  return labels[phase] ?? phase;
}

export function tcpStateLabel(state: string): string {
  const labels: Record<string, string> = {
    closed: 'CLOSED',
    synSent: 'SYN_SENT',
    synReceived: 'SYN_RECEIVED',
    established: 'ESTABLISHED',
    finWait1: 'FIN_WAIT_1',
    finWait2: 'FIN_WAIT_2',
    closeWait: 'CLOSE_WAIT',
    closing: 'CLOSING',
    lastAck: 'LAST_ACK',
    timeWait: 'TIME_WAIT',
  };
  return labels[state] ?? state;
}

export function closeOutcomeLabel(outcome: string): string {
  const labels: Record<string, string> = {
    graceful: 'Closed gracefully',
    reset: 'Connection reset',
    finRetryLimit: 'FIN retry limit reached',
    finWaitTimeout: 'FIN wait timeout',
    aborted: 'Aborted',
  };
  return labels[outcome] ?? outcome;
}

export function linkIsBusy(link: TopologyLink): boolean {
  const { transmitting, queuedPackets, travellingPackets } = link.stats;

  return transmitting || queuedPackets > 0 || travellingPackets > 0;
}
