const estimateFormat = new Intl.NumberFormat('en-US', { maximumSignificantDigits: 5 });

export function estimate(value: number | null, unit = ''): string {
  return value === null ? 'NO DATA' : `≈ ${estimateFormat.format(value)}${unit ? ` ${unit}` : ''}`;
}

export function interval(low: number | null, high: number | null): string {
  return low === null || high === null ? '95% CI unavailable'
    : `95% CI [${estimateFormat.format(low)}, ${estimateFormat.format(high)}]`;
}
