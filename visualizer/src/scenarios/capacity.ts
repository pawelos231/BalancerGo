// These estimates come from Go; the visualizer never derives routing capacity.
export interface CapacityLimit {
  segmentsPerSecond: number;
  unlimited: boolean;
}

export interface CapacityMean {
  mean: number;
  absoluteError: number;
  method: 'fixed' | 'exact' | 'poisson' | 'quantile';
}

export interface BackendCapacity {
  referenceMSSBytes: number;
  segmentsPerACK: number;
  cpu: CapacityLimit;
  data: CapacityLimit;
  ack: CapacityLimit;
  capacity: CapacityLimit;
  meanCPUCostNanoseconds: CapacityMean;
  meanFromLBBitsPerSecond: CapacityMean;
  meanToLBBitsPerSecond: CapacityMean;
}

// Archives can preserve large numeric tokens as strings; live/API views use numbers.
export function capacityError(value: unknown, path: string, exact = false): string | null {
  if (!record(value)) return path;
  for (const key of ['referenceMSSBytes', 'segmentsPerACK']) {
    const count = value[key];
    const integer = typeof count === 'number' ? Number.isSafeInteger(count)
      : exact && typeof count === 'string' && /^[1-9]\d*$/.test(count);
    if (!integer || !Number.isFinite(Number(count)) || Number(count) <= 0) return `${path}.${key}`;
  }
  for (const key of ['cpu', 'data', 'ack', 'capacity']) {
    const limit = value[key];
    const where = `${path}.${key}`;
    if (!record(limit)) return where;
    if (typeof limit.unlimited !== 'boolean') return `${where}.unlimited`;
    if (!nonnegative(limit.segmentsPerSecond, exact)) return `${where}.segmentsPerSecond`;
  }
  for (const key of ['meanCPUCostNanoseconds', 'meanFromLBBitsPerSecond', 'meanToLBBitsPerSecond']) {
    const mean = value[key];
    const where = `${path}.${key}`;
    if (!record(mean)) return where;
    if (!nonnegative(mean.mean, exact)) return `${where}.mean`;
    if (!nonnegative(mean.absoluteError, exact)) return `${where}.absoluteError`;
    if (typeof mean.method !== 'string'
      || !['fixed', 'exact', 'poisson', 'quantile'].includes(mean.method)) return `${where}.method`;
  }
  return null;
}

function record(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === 'object' && !Array.isArray(value);
}

function nonnegative(value: unknown, exact: boolean): boolean {
  if (typeof value === 'number') return Number.isFinite(value) && value >= 0;
  return exact && typeof value === 'string'
    && /^(0|[1-9]\d*)(\.\d+)?([eE][+-]?\d+)?$/.test(value)
    && Number.isFinite(Number(value));
}
