import type { ExactInteger, ScenarioBackendProtection, ScenarioRateLimit } from './types.ts';

export interface ResolvedBackendProtection {
  handshakeLimit: ExactInteger;
  rateLimits: { ip: ScenarioRateLimit | null; global: ScenarioRateLimit | null };
}

// Full native states disable missing scopes; source timeline lowering preserves unmentioned settings.
export function resolveBackendProtection(config?: ScenarioBackendProtection | null): ResolvedBackendProtection {
  const limits = config?.rateLimits;
  return { handshakeLimit: config?.handshakeLimit ?? 100, rateLimits: {
    ip: limits?.ip ? { ...limits.ip } : null,
    global: limits?.global ? { ...limits.global } : null,
  } };
}

export function validateBackendProtection(config: ScenarioBackendProtection | null | undefined, path: string): void {
  if (config?.handshakeLimit != null) {
    const limit = BigInt(config.handshakeLimit);
    if (limit < 0n || limit > 4_294_967_295n) {
      throw new Error(`${path}.handshakeLimit: must be between 0 and 4294967295`);
    }
  }
  for (const scope of ['ip', 'global'] as const) {
    const limit = config?.rateLimits?.[scope];
    if (!limit) continue;
    for (const field of ['packetsPerSecond', 'burstPackets'] as const) {
      const value = BigInt(limit[field]);
      if (value < 1n || value > 4_294_967_295n) {
        throw new Error(`${path}.rateLimits.${scope}.${field}: must be between 1 and 4294967295`);
      }
    }
  }
}

export function isResolvedBackendProtection(value: unknown): value is ResolvedBackendProtection {
  if (!record(value) || !record(value.rateLimits)) return false;
  const handshake = value.handshakeLimit;
  if (!(typeof handshake === 'number' && Number.isSafeInteger(handshake)
    || typeof handshake === 'string' && /^(0|[1-9]\d*)$/.test(handshake))
    || BigInt(handshake) < 0n || BigInt(handshake) > 4_294_967_295n) return false;
  const limits = value.rateLimits;
  return ['ip', 'global'].every(scope => {
    const limit = limits[scope];
    if (limit === null) return true;
    return record(limit) && ['packetsPerSecond', 'burstPackets'].every(field => {
      const setting = limit[field];
      return (typeof setting === 'number' && Number.isSafeInteger(setting)
        || typeof setting === 'string' && /^(0|[1-9]\d*)$/.test(setting))
        && BigInt(setting) >= 1n && BigInt(setting) <= 4_294_967_295n;
    });
  });
}

function record(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === 'object' && !Array.isArray(value);
}
