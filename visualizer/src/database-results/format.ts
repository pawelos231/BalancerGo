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

function counter(value: unknown): bigint | undefined {
  if (typeof value === 'string' && /^\d+$/.test(value)) return BigInt(value);
  if (typeof value === 'number' && Number.isSafeInteger(value) && value >= 0) return BigInt(value);
  return undefined;
}

// The budget covers both samples and completed phases. Hitting it can coincide
// with the last record. A longer interval affects every periodic series, while
// the per-turn visit limit only skips client slots.
export function historyCoverage(manifest: unknown) {
  const recording = nested(manifest, 'recording');
  const cutoff = nested(recording, 'cutoff');
  const droppedRecords = counter(nested(recording, 'droppedRecords'));
  const uncertainRecords = counter(nested(recording, 'uncertainRecords'));
  const skippedClientSlots = counter(nested(manifest, 'sampling.skippedClientSlots'));
  const multiplier = counter(nested(manifest, 'sampling.finalIntervalMultiplier'));
  const possiblyIncomplete = cutoff === true || !!droppedRecords || !!uncertainRecords
    || nested(recording, 'finalizationUncertain') === true || nested(manifest, 'partial') === true;
  const unknown = !possiblyIncomplete && (typeof cutoff !== 'boolean'
    || droppedRecords === undefined || uncertainRecords === undefined);
  const intervalIncreased = (multiplier ?? 1n) > 1n;
  const clientsSkipped = !!skippedClientSlots;
  return {
    possiblyIncomplete, unknown, recording, cutoff: cutoff === true,
    droppedRecords: droppedRecords?.toString(), uncertainRecords: uncertainRecords?.toString(),
    clientsSkipped, intervalIncreased, thinned: clientsSkipped || intervalIncreased,
    skippedClientSlots: skippedClientSlots?.toString(), multiplier,
  };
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
