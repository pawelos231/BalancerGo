import type {
  ResolvedControlPlaneConfig, ResolvedLoadThresholdConfig, ScenarioControlPlaneConfig,
} from './types.ts';

// Resolve for validation and comparisons; the editable document retains omitted values.
export function resolveControlPlane(config?: ScenarioControlPlaneConfig | null): ResolvedControlPlaneConfig {
  return {
    policy: config?.policy ?? 'static',
    reportIntervalNanoseconds: config?.reportIntervalNanoseconds ?? 1_000_000_000,
    decisionClock: config?.decisionClock ?? 'virtual',
    decisionIntervalNanoseconds: config?.decisionIntervalNanoseconds ?? 0,
    freshnessWindowNanoseconds: config?.freshnessWindowNanoseconds ?? 5_000_000_000,
    ...(config?.policy === 'latency-threshold' ? {
      latencyThreshold: {
        highNanoseconds: config.latencyThreshold?.highNanoseconds ?? 50_000_000,
        lowNanoseconds: config.latencyThreshold?.lowNanoseconds ?? 20_000_000,
        highSamples: config.latencyThreshold?.highSamples ?? 3,
        lowSamples: config.latencyThreshold?.lowSamples ?? 3,
        reducedFactor: config.latencyThreshold?.reducedFactor ?? 0.25,
      },
    } : {}),
    ...(config?.policy === 'load-threshold' ? {
      loadThreshold: {
        high: config.loadThreshold?.high ?? 0.8,
        low: config.loadThreshold?.low ?? 0.5,
        highSamples: config.loadThreshold?.highSamples ?? 3,
        lowSamples: config.loadThreshold?.lowSamples ?? 3,
        reducedFactor: config.loadThreshold?.reducedFactor ?? 0.25,
      },
    } : {}),
  };
}

// Real decisions require a positive cadence; zero virtual cadence reacts to fresh delivery.
export function validateControlPlane(config?: ScenarioControlPlaneConfig | null): void {
  const resolved = resolveControlPlane(config);
  if (!['static', 'latency-threshold', 'load-threshold'].includes(resolved.policy)) {
    throw new Error('fixed.controlPlane.policy: must be static, latency-threshold or load-threshold');
  }
  for (const [field, policy] of [
    ['latencyThreshold', 'latency-threshold'], ['loadThreshold', 'load-threshold'],
  ] as const) {
    if (resolved.policy !== policy && config?.[field] != null) {
      throw new Error(`fixed.controlPlane.${field}: requires ${policy} policy`);
    }
  }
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
  // Separate thresholds prevent a single noisy boundary from toggling the weight.
  if (resolved.latencyThreshold) {
    const high = BigInt(resolved.latencyThreshold.highNanoseconds);
    const low = BigInt(resolved.latencyThreshold.lowNanoseconds);
    if (low < 0n || high <= low) {
      throw new Error('fixed.controlPlane.latencyThreshold: highNanoseconds must exceed lowNanoseconds, with low nonnegative');
    }
    validateThresholdResponse(resolved.latencyThreshold, 'latencyThreshold');
  }
  if (resolved.loadThreshold) {
    const { high, low } = resolved.loadThreshold;
    if (!Number.isFinite(high) || !Number.isFinite(low) || low < 0 || high > 1 || low >= high) {
      throw new Error('fixed.controlPlane.loadThreshold: high must exceed low, with both finite and between 0 and 1');
    }
    validateThresholdResponse(resolved.loadThreshold, 'loadThreshold');
  }
}

// Both policies count consecutive samples before applying a fraction of the base weight.
function validateThresholdResponse(
  thresholds: Pick<ResolvedLoadThresholdConfig, 'highSamples' | 'lowSamples' | 'reducedFactor'>,
  parameterBlock: 'latencyThreshold' | 'loadThreshold',
): void {
  for (const field of ['highSamples', 'lowSamples'] as const) {
    const count = BigInt(thresholds[field]);
    if (count < 1n || count > 1_000_000n) {
      throw new Error(`fixed.controlPlane.${parameterBlock}.${field}: must be between 1 and 1000000`);
    }
  }
  const factor = thresholds.reducedFactor;
  if (!Number.isFinite(factor) || factor < 0 || factor > 1) {
    throw new Error(`fixed.controlPlane.${parameterBlock}.reducedFactor: must be finite and between 0 and 1`);
  }
}
