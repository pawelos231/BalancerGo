import type { ResolvedControlPlaneConfig, ScenarioControlPlaneConfig } from './types.ts';

// Resolve for validation and comparisons; the editable document retains omitted values.
export function resolveControlPlane(config?: ScenarioControlPlaneConfig | null): ResolvedControlPlaneConfig {
  return {
    policy: config?.policy ?? 'static',
    reportIntervalNanoseconds: config?.reportIntervalNanoseconds ?? 1_000_000_000,
    decisionClock: config?.decisionClock ?? 'virtual',
    decisionIntervalNanoseconds: config?.decisionIntervalNanoseconds ?? 0,
    freshnessWindowNanoseconds: config?.freshnessWindowNanoseconds ?? 5_000_000_000,
  };
}

// Real decisions require a positive cadence; zero virtual cadence reacts to fresh delivery.
export function validateControlPlane(config?: ScenarioControlPlaneConfig | null): void {
  const resolved = resolveControlPlane(config);
  if (resolved.policy !== 'static') throw new Error('fixed.controlPlane.policy: must be static');
  if (resolved.decisionClock !== 'virtual' && resolved.decisionClock !== 'real') {
    throw new Error('fixed.controlPlane.decisionClock: must be virtual or real');
  }
  for (const field of ['reportIntervalNanoseconds', 'freshnessWindowNanoseconds'] as const) {
    if (BigInt(resolved[field]) <= 0n) throw new Error(`fixed.controlPlane.${field}: must be positive`);
  }
  const interval = BigInt(resolved.decisionIntervalNanoseconds);
  if (interval < 0n || resolved.decisionClock === 'real' && interval === 0n) {
    throw new Error('fixed.controlPlane.decisionIntervalNanoseconds: must be nonnegative, and positive with real clock');
  }
}
