export type ComparisonPhase = 'handshake' | 'payload' | 'transfer' | 'lifetime';

export interface ComparisonQuery {
  phase: ComparisonPhase;
  fromNanoseconds: string;
  toNanoseconds: string;
}

export interface SeriesListEntry {
  seriesId: string;
  createdAt: string;
  updatedAt: string;
  revision: string;
  status: string;
  plannedAttempts: number;
}

export interface SeriesRow {
  seriesId: string;
  createdAt: string;
  updatedAt: string;
  revision: string;
  manifest: unknown;
}

export interface Statistic {
  count: number;
  mean: number | null;
  stddev: number | null;
  ci95Low: number | null;
  ci95High: number | null;
}

export interface ComparisonAttempt {
  id: string;
  variantId: string;
  runId?: string;
  seed: string;
  repetition: number;
  scenario: string;
  algorithm: string;
  weightPolicy: string;
  executionStatus: string;
  persistenceStatus: string;
  available: boolean;
  reason?: string;
  observedSeconds: number;
  succeeded: number;
  failed: number;
  inProgress: number;
  goodputBytesPerSecond: number | null;
  networkDropPercent: number | null;
  cpuDropPercent: number | null;
  p95Nanoseconds: string | null;
  p99Nanoseconds: string | null;
  completedMeasurements: string;
  historyPartial: boolean;
}

export interface VariantStats {
  variantId: string;
  scenario: string;
  algorithm: string;
  weightPolicy: string;
  runs: number;
  independentSeeds: number;
  goodput: Statistic;
  successRate: Statistic;
  p99Nanoseconds: Statistic;
}

export interface PairedStats {
  baselineVariantId: string;
  variantId: string;
  independentSeedPairs: number;
  goodputDifference: Statistic;
}

export interface SeriesComparison {
  seriesId: string;
  phase: ComparisonPhase;
  confidenceMethod: 'normalApprox95';
  runMetricBasis: 'wholeObservedRun';
  warnings: string[];
  fromNanoseconds: string;
  toNanoseconds: string;
  attempts: ComparisonAttempt[];
  variants: VariantStats[];
  paired: PairedStats[];
}
