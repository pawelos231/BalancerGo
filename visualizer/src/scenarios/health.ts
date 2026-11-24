import type { ResolvedHealthCheckConfig, ScenarioHealthCheckConfig } from './types.ts';

// Resolve for checks and comparisons without adding default fields to the source document.
export function resolveHealthChecks(config?: ScenarioHealthCheckConfig | null): ResolvedHealthCheckConfig {
  return {
    intervalNanoseconds: config?.intervalNanoseconds ?? 2_000_000_000,
    timeoutNanoseconds: config?.timeoutNanoseconds ?? 1_000_000_000,
    failureThreshold: config?.failureThreshold ?? 3,
    successThreshold: config?.successThreshold ?? 2,
  };
}

// A timeout cannot extend into the next probe's interval.
export function validateHealthChecks(config?: ScenarioHealthCheckConfig | null): void {
  const resolved = resolveHealthChecks(config);
  for (const [field, value] of Object.entries(resolved)) {
    if (BigInt(value) <= 0n) throw new Error(`fixed.healthChecks.${field}: must be positive`);
  }
  if (BigInt(resolved.timeoutNanoseconds) > BigInt(resolved.intervalNanoseconds)) {
    throw new Error('fixed.healthChecks.timeoutNanoseconds: must not exceed intervalNanoseconds so probes do not overlap');
  }
}
