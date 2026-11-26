import type { ResultDownload } from '../results/export.ts';
import type { SelectedReport } from './types.ts';

function filename(report: SelectedReport, extension: string): string {
  const safeID = report.run.runId.replace(/[^a-zA-Z0-9_-]/g, '-').slice(0, 100);
  return `load-balancer-report-${safeID}.${extension}`;
}

export function createSelectedJSON(report: SelectedReport): ResultDownload {
  return {
    filename: filename(report, 'json'),
    blob: new Blob([JSON.stringify(report, null, 2), '\n'], { type: 'application/json;charset=utf-8' }),
  };
}

export async function createSelectedXLSX(report: SelectedReport, signal?: AbortSignal): Promise<ResultDownload> {
  const { default: ExcelJS } = await import('exceljs');
  signal?.throwIfAborted();
  const workbook = new ExcelJS.Workbook();
  workbook.creator = 'Load balancer simulator';
  const run = workbook.addWorksheet('Run');
  run.addRow(['Field', 'Value']);
  for (const [key, value] of Object.entries(report.run)) {
    if (value === null || typeof value !== 'object') run.addRow([key, value === undefined ? '' : String(value)]);
  }
  run.addRow(['exportScope', report.scope]);
  run.addRow(['exportedAt', report.exportedAt]);

  const metrics = workbook.addWorksheet('Selected metrics');
  metrics.addRow([
    'Endpoint kind', 'Endpoint ID', 'Client group', 'Field', 'Mode', 'From ns', 'To ns',
    'Timestamp ns', 'Value', 'Unit', 'Aggregation', 'Sample count', 'Reason',
  ]);
  for (const { query, result } of report.metricQueries) {
    const selection = [
      query.endpointKind, query.endpointId ?? '', query.clientGroupId ?? '',
      query.field, query.mode, query.fromNanoseconds, query.toNanoseconds,
    ];
    if (!result.points.length) {
      metrics.addRow([
        ...selection, '', '', result.unit, result.aggregation,
        result.sampleCount, result.message ?? 'NO DATA',
      ]);
    }
    for (const point of result.points) {
      metrics.addRow([
        ...selection, point.virtualTimeNanoseconds, point.value, result.unit,
        result.aggregation, result.sampleCount, '',
      ]);
    }
  }

  const percentiles = workbook.addWorksheet('Selected percentiles');
  percentiles.addRow([
    'Phase', 'Backend ID', 'Client group', 'Client ID', 'From ns', 'To ns',
    'Count', 'Mean ns', 'Min ns', 'Max ns', 'p95 ns', 'p99 ns', 'Reason',
  ]);
  for (const { query, result } of report.percentileQueries) {
    percentiles.addRow([
      query.phase, query.backendId ?? '', query.clientGroupId ?? '', query.clientId ?? '',
      query.fromNanoseconds, query.toNanoseconds, result.count, result.mean, result.min,
      result.max, result.p95, result.p99, result.message ?? '',
    ]);
  }

  const documents = workbook.addWorksheet('Documents');
  documents.addRow(['Document', 'Part', 'JSON text']);
  const sourceDocuments = {
    scenarioConfig: report.run.scenarioConfig, metricsConfig: report.run.metricsConfig,
    executionContext: report.run.executionContext, summary: report.run.summary,
    historyManifest: report.run.historyManifest,
    metricQueryManifests: report.metricQueries.map(item => ({
      query: item.query, manifest: item.result.historyManifest,
    })),
    percentileQueryManifests: report.percentileQueries.map(item => ({
      query: item.query, manifest: item.result.historyManifest,
    })),
  };
  for (const [name, value] of Object.entries(sourceDocuments)) {
    const text = JSON.stringify(value ?? null);
    let part = 1;
    for (let offset = 0; offset < text.length; part++) {
      let end = Math.min(offset + 30_000, text.length);
      const last = text.charCodeAt(end - 1);
      if (end < text.length && last >= 0xd800 && last <= 0xdbff) end--;
      documents.addRow([name, String(part), text.slice(offset, end)]);
      offset = end;
    }
  }
  for (const sheet of workbook.worksheets) {
    if (sheet.rowCount > 1_000_000) throw new Error('This report is too large for XLSX. Export JSON instead.');
    sheet.getRow(1).font = { bold: true };
    sheet.views = [{ state: 'frozen', ySplit: 1 }];
    sheet.columns.forEach(column => { column.width = 25; });
  }
  signal?.throwIfAborted();
  const bytes = new Uint8Array(await workbook.xlsx.writeBuffer());
  signal?.throwIfAborted();
  return {
    filename: filename(report, 'xlsx'),
    blob: new Blob([bytes], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' }),
  };
}
