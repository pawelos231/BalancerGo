// The total counts each refused TCP packet once; its recorded causes are mutually exclusive.
export interface AdmissionStats {
  droppedPackets: string;
  globalRateLimitDroppedPackets: string;
  ipRateLimitDroppedPackets: string;
  ipStateLimitDroppedPackets: string;
  handshakeLimitDroppedPackets?: string; // Older rate-only archives did not record backlog rejections.
  synCookieChallengesSent?: string;
  synCookieAcceptedConnections?: string;
  synCookieValidationDroppedPackets?: string;
  trackedIPCount: number;
}

export function isAdmissionStats(value: unknown): value is AdmissionStats {
  if (value === null || typeof value !== 'object' || Array.isArray(value)) return false;
  const stats = value as Record<string, unknown>;
  const fields = ['droppedPackets', 'globalRateLimitDroppedPackets', 'ipRateLimitDroppedPackets', 'ipStateLimitDroppedPackets'];
  const optionalCounters = [
    'handshakeLimitDroppedPackets', 'synCookieChallengesSent', 'synCookieAcceptedConnections',
    'synCookieValidationDroppedPackets',
  ];
  if (!Object.keys(stats).every(key => fields.includes(key) || key === 'trackedIPCount' || optionalCounters.includes(key))
    || !fields.every(field => counter(stats[field]))
    || !optionalCounters.every(field => stats[field] === undefined || counter(stats[field]))
    || !Number.isInteger(stats.trackedIPCount) || Number(stats.trackedIPCount) < 0 || Number(stats.trackedIPCount) > 65_536) {
    return false;
  }
  return BigInt(String(stats.droppedPackets)) === BigInt(String(stats.globalRateLimitDroppedPackets))
    + BigInt(String(stats.ipRateLimitDroppedPackets)) + BigInt(String(stats.ipStateLimitDroppedPackets))
    + BigInt(String(stats.handshakeLimitDroppedPackets ?? '0'))
    + BigInt(String(stats.synCookieValidationDroppedPackets ?? '0'));
}

function counter(value: unknown): value is string {
  return typeof value === 'string' && /^(0|[1-9]\d{0,19})$/.test(value) && BigInt(value) <= 18446744073709551615n;
}

export function isHalfOpenGauge(value: unknown): value is number {
  return typeof value === 'number' && Number.isInteger(value) && value >= 0 && value <= 4_294_967_295;
}
