export function count(value: unknown): string {
  if (typeof value === 'number' && Number.isSafeInteger(value)) value = String(value);
  if (typeof value !== 'string' || !/^\d+$/.test(value)) return 'Unavailable';
  return BigInt(value).toLocaleString('en-US');
}

export function virtualSeconds(nanoseconds: string): string {
  if (!/^\d+$/.test(nanoseconds)) return 'Unavailable';
  const value = BigInt(nanoseconds);
  const whole = value / 1_000_000_000n;
  const fraction = (value % 1_000_000_000n).toString().padStart(9, '0').replace(/0+$/, '');
  return `${whole}${fraction ? `.${fraction}` : ''} s`;
}

export function date(value: string | undefined): string {
  if (!value) return 'Not saved';
  const timestamp = new Date(value);
  return Number.isFinite(timestamp.getTime()) ? timestamp.toLocaleString() : value;
}

export function nested(value: unknown, path: string): unknown {
  let current = value;
  for (const key of path.split('.')) {
    if (current === null || typeof current !== 'object') return undefined;
    current = (current as Record<string, unknown>)[key];
  }
  return current;
}

export function validateWindow(from: string, to: string): void {
  const maximum = 9_223_372_036_854_775_807n;
  if (!/^\d+$/.test(from) || !/^\d+$/.test(to)) {
    throw new Error('Time bounds must be nonnegative integer nanoseconds.');
  }
  const start = BigInt(from);
  const end = BigInt(to);
  if (start > maximum || end > maximum || (end !== 0n && end <= start)) {
    throw new Error('Choose a valid time window: to must exceed from, or use 0 for an open end.');
  }
}
