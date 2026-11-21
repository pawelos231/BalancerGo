import type { ExactTelemetry } from '../telemetry/exact';
import type { CapacityLimit, CapacityMean } from '../scenarios/capacity';

// Keep tiny positive weights visible while trimming floating-point display noise.
export function formatEffectiveWeight(value: number | string): string {
  const numeric = Number(value);
  if (!Number.isFinite(numeric)) return 'Unavailable';
  if (numeric > 0 && numeric < 0.0001) {
    const [mantissa, exponent] = numeric.toExponential(5).split('e');
    return `${Number(mantissa)}e${exponent}`;
  }
  return numeric.toLocaleString('en-US', { maximumSignificantDigits: 6 });
}

export function formatCapacityLimit(limit: ExactTelemetry<CapacityLimit>, cpu = false): string {
  if (limit.unlimited) return cpu ? 'No CPU limit' : 'Unlimited';
  return `${formatEffectiveWeight(limit.segmentsPerSecond)} segments/s`;
}

export function formatCapacityMean(estimate: ExactTelemetry<CapacityMean>, unit: 'ns' | 'bit/s'): string {
  const mean = quantity(Number(estimate.mean), unit);
  const error = quantity(Number(estimate.absoluteError), unit);
  return `${mean} · ${estimate.method} · absolute error ${error}`;
}

function quantity(value: number, unit: 'ns' | 'bit/s'): string {
  if (!Number.isFinite(value)) return 'Unavailable';
  if (value > 0 && value < 0.01) return `<0.01 ${unit}`;
  const units: readonly [number, string][] = unit === 'ns'
    ? [[1e9, 's'], [1e6, 'ms'], [1e3, 'µs']]
    : [[1e12, 'Tbit/s'], [1e9, 'Gbit/s'], [1e6, 'Mbit/s'], [1e3, 'kbit/s']];
  const [scale, label] = units.find(([scale]) => value >= scale) ?? [1, unit];
  return `${(value / scale).toLocaleString('en-US', { maximumFractionDigits: 2 })} ${label}`;
}
