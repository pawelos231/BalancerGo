// The total counts each refused TCP packet once; the three causes are mutually exclusive.
export interface AdmissionStats {
  droppedPackets: string;
  globalRateLimitDroppedPackets: string;
  ipRateLimitDroppedPackets: string;
  ipStateLimitDroppedPackets: string;
  trackedIPCount: number;
}

export function isAdmissionStats(value: unknown): value is AdmissionStats {
  if (value === null || typeof value !== 'object' || Array.isArray(value)) return false;
  const stats = value as Record<string, unknown>;
  const fields = ['droppedPackets', 'globalRateLimitDroppedPackets', 'ipRateLimitDroppedPackets', 'ipStateLimitDroppedPackets'];
  if (!Object.keys(stats).every(key => fields.includes(key) || key === 'trackedIPCount')
    || !fields.every(field => typeof stats[field] === 'string'
      && /^(0|[1-9]\d{0,19})$/.test(stats[field]) && BigInt(stats[field]) <= 18446744073709551615n)
    || !Number.isInteger(stats.trackedIPCount) || Number(stats.trackedIPCount) < 0 || Number(stats.trackedIPCount) > 65_536) {
    return false;
  }
  return BigInt(String(stats.droppedPackets)) === BigInt(String(stats.globalRateLimitDroppedPackets))
    + BigInt(String(stats.ipRateLimitDroppedPackets)) + BigInt(String(stats.ipStateLimitDroppedPackets));
}
