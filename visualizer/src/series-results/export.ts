import type { ResultDownload } from '../results/export.ts';
import type { SeriesComparison, SeriesRow, Statistic } from './types.ts';

export interface SeriesComparisonReport {
  reportVersion: 1;
  scope: 'seriesComparison';
  exportedAt: string;
  series: SeriesRow;
  comparison: SeriesComparison;
}

function filename(report: SeriesComparisonReport, extension: string): string {
  const id = report.series.seriesId.replace(/[^a-zA-Z0-9_-]/g, '-').slice(0, 100);
  return `load-balancer-series-${id}.${extension}`;
}

export function comparisonJSON(report: SeriesComparisonReport): ResultDownload {
  return {
    filename: filename(report, 'json'),
    blob: new Blob([JSON.stringify(report, null, 2), '\n'], { type: 'application/json;charset=utf-8' }),
  };
}

export async function comparisonXLSX(
  report: SeriesComparisonReport, signal?: AbortSignal,
): Promise<ResultDownload> {
  const { default: ExcelJS } = await import('exceljs');
  signal?.throwIfAborted();
  const workbook = new ExcelJS.Workbook();
  workbook.creator = 'Load balancer simulator';
  const comparison = report.comparison;
  const metadata = workbook.addWorksheet('Comparison');
  metadata.addRow(['Field', 'Value']);
  const metadataRows = {
    seriesId: report.series.seriesId,
    seriesRevision: report.series.revision,
    seriesCreatedAt: report.series.createdAt,
    seriesUpdatedAt: report.series.updatedAt,
    exportedAt: report.exportedAt,
    phase: comparison.phase,
    fromNanoseconds: comparison.fromNanoseconds,
    toNanoseconds: comparison.toNanoseconds,
    confidenceMethod: comparison.confidenceMethod,
    runMetricBasis: comparison.runMetricBasis,
    p99Basis: 'Mean per-run p99, using one averaged value per independent seed; not a global p99.',
    pairedDifference: 'Compared variant minus baseline; matched independent seeds only.',
  };
  for (const [key, value] of Object.entries(metadataRows)) {
    metadata.addRow([key, value]);
  }
  for (const warning of comparison.warnings) {
    metadata.addRow(['warning', warning]);
  }

  const attempts = workbook.addWorksheet('Every planned attempt');
  attempts.addRow([
    'Attempt ID', 'Variant ID', 'Run ID', 'Seed', 'Repetition', 'Scenario', 'Algorithm', 'Weight policy',
    'Execution status', 'Persistence status', 'Available', 'Reason', 'Observed seconds',
    'Succeeded', 'Failed', 'In progress', 'Goodput B/s', 'Network drop %', 'CPU drop %',
    'p95 ns', 'p99 ns', 'Completed measurements', 'Partial history',
  ]);
  for (const attempt of comparison.attempts) {
    attempts.addRow([
      attempt.id, attempt.variantId, attempt.runId ?? '', attempt.seed, attempt.repetition,
      attempt.scenario, attempt.algorithm, attempt.weightPolicy, attempt.executionStatus,
      attempt.persistenceStatus, attempt.available, attempt.reason ?? '', attempt.observedSeconds,
      attempt.succeeded, attempt.failed, attempt.inProgress, attempt.goodputBytesPerSecond,
      attempt.networkDropPercent, attempt.cpuDropPercent, attempt.p95Nanoseconds,
      attempt.p99Nanoseconds, attempt.completedMeasurements, attempt.historyPartial,
    ]);
  }

  const variants = workbook.addWorksheet('Variant statistics');
  variants.addRow([
    'Variant', 'Scenario', 'Algorithm', 'Weight policy', 'Runs', 'Independent seeds',
    'Statistic', 'Unit', 'Count', 'Mean', 'Standard deviation', 'CI95 low', 'CI95 high',
  ]);
  for (const variant of comparison.variants) {
    const prefix = [
      variant.variantId, variant.scenario, variant.algorithm, variant.weightPolicy,
      variant.runs, variant.independentSeeds,
    ];
    variants.addRow([...prefix, 'Goodput', 'B/s', ...statisticCells(variant.goodput)]);
    variants.addRow([...prefix, 'Success rate', 'percent', ...statisticCells(variant.successRate)]);
    variants.addRow([...prefix, 'Mean per-run p99', 'nanoseconds', ...statisticCells(variant.p99Nanoseconds)]);
  }
  const paired = workbook.addWorksheet('Paired goodput');
  paired.addRow([
    'Baseline variant', 'Compared variant', 'Independent seed pairs',
    'Count', 'Mean difference B/s', 'Standard deviation', 'CI95 low', 'CI95 high',
  ]);
  for (const pair of comparison.paired) {
    paired.addRow([
      pair.baselineVariantId, pair.variantId, pair.independentSeedPairs,
      ...statisticCells(pair.goodputDifference),
    ]);
  }

  const source = workbook.addWorksheet('Series manifest');
  source.addRow(['Part', 'JSON text']);
  const manifest = JSON.stringify(report.series.manifest ?? null);
  let part = 1;
  for (let offset = 0; offset < manifest.length; part++) {
    let end = Math.min(offset + 30_000, manifest.length);
    const last = manifest.charCodeAt(end - 1);
    if (end < manifest.length && last >= 0xd800 && last <= 0xdbff) end--;
    source.addRow([String(part), manifest.slice(offset, end)]);
    offset = end;
  }
  for (const sheet of workbook.worksheets) {
    sheet.getRow(1).font = { bold: true };
    sheet.views = [{ state: 'frozen', ySplit: 1 }];
    sheet.columns.forEach(column => { column.width = 24; });
  }
  signal?.throwIfAborted();
  const bytes = new Uint8Array(await workbook.xlsx.writeBuffer());
  signal?.throwIfAborted();
  return {
    filename: filename(report, 'xlsx'),
    blob: new Blob([bytes], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' }),
  };
}

function statisticCells(value: Statistic): (number | null)[] {
  return [value.count, value.mean, value.stddev, value.ci95Low, value.ci95High];
}
