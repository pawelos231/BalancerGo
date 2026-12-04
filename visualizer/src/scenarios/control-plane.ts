import type {
  ResolvedControlPlaneConfig, ResolvedLoadFeedbackConfig,
  ResolvedLoadThresholdConfig, ScenarioControlPlaneConfig,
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
    ...(config?.policy === 'latency-feedback' ? {
      latencyFeedback: {
        referenceNanoseconds: config.latencyFeedback?.referenceNanoseconds ?? 20_000_000,
        smoothing: config.latencyFeedback?.smoothing ?? 0.2,
        minimumFactor: config.latencyFeedback?.minimumFactor ?? 0.1,
      },
    } : {}),
    ...(config?.policy === 'load-feedback' ? {
      loadFeedback: {
        targetPressure: config.loadFeedback?.targetPressure ?? 0.7,
        smoothing: config.loadFeedback?.smoothing ?? 0.2,
        minimumFactor: config.loadFeedback?.minimumFactor ?? 0.1,
      },
    } : {}),
  };
}

// Real decisions require a positive cadence; zero virtual cadence reacts to fresh delivery.
export function validateControlPlane(config?: ScenarioControlPlaneConfig | null): void {
  const resolved = resolveControlPlane(config);
  if (![
    'static', 'latency-threshold', 'load-threshold', 'latency-feedback', 'load-feedback',
  ].includes(resolved.policy)) {
    throw new Error(
      'fixed.controlPlane.policy: must be static, latency-threshold, load-threshold, latency-feedback or load-feedback',
    );
  }
  for (const [field, policy] of [
    ['latencyThreshold', 'latency-threshold'], ['loadThreshold', 'load-threshold'],
    ['latencyFeedback', 'latency-feedback'],
    ['loadFeedback', 'load-feedback'],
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
  if (resolved.latencyFeedback) {
    const { referenceNanoseconds } = resolved.latencyFeedback;
    if (BigInt(referenceNanoseconds) <= 0n) {
      throw new Error('fixed.controlPlane.latencyFeedback.referenceNanoseconds: must be positive');
    }
    validateFeedbackStep(resolved.latencyFeedback, 'latencyFeedback');
  }
  if (resolved.loadFeedback) {
    const { targetPressure } = resolved.loadFeedback;
    if (!Number.isFinite(targetPressure) || targetPressure <= 0 || targetPressure > 1) {
      throw new Error('fixed.controlPlane.loadFeedback.targetPressure: must be finite, greater than 0 and at most 1');
    }
    validateFeedbackStep(resolved.loadFeedback, 'loadFeedback');
  }
}

// A positive step responds to measurements, while the minimum desired fraction may be zero.
function validateFeedbackStep(
  config: Pick<ResolvedLoadFeedbackConfig, 'smoothing' | 'minimumFactor'>,
  parameterBlock: 'latencyFeedback' | 'loadFeedback',
): void {
  const { smoothing, minimumFactor } = config;
  if (!Number.isFinite(smoothing) || smoothing <= 0 || smoothing > 1) {
    throw new Error(`fixed.controlPlane.${parameterBlock}.smoothing: must be finite, greater than 0 and at most 1`);
  }
  if (!Number.isFinite(minimumFactor) || minimumFactor < 0 || minimumFactor > 1) {
    throw new Error(`fixed.controlPlane.${parameterBlock}.minimumFactor: must be finite and between 0 and 1`);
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
