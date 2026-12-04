import { useEffect, useRef, useState } from 'react';
import { Alert, Button, CircularProgress, Stack, Typography } from '@mui/material';
import { downloadResultFile } from '../results/export';
import { createSelectedJSON, createSelectedXLSX } from './export';
import type { SelectedReport } from './types';

export default function ReportExports({ report }: { report: SelectedReport }) {
  const [working, setWorking] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const generation = useRef<AbortController | null>(null);
  useEffect(() => () => generation.current?.abort(), []);

  function json() {
    try {
      setError(null);
      downloadResultFile(createSelectedJSON(report));
    } catch (failure) {
      setError(failure instanceof Error ? failure.message : 'JSON export failed.');
    }
  }

  async function xlsx() {
    if (generation.current) return;
    const controller = new AbortController();
    generation.current = controller;
    setWorking(true);
    setError(null);
    try {
      const file = await createSelectedXLSX(report, controller.signal);
      if (!controller.signal.aborted) downloadResultFile(file);
    } catch (failure) {
      if (!controller.signal.aborted) setError(failure instanceof Error ? failure.message : 'XLSX export failed.');
    } finally {
      if (!controller.signal.aborted) setWorking(false);
      if (generation.current === controller) generation.current = null;
    }
  }

  return (
    <Stack spacing={1}>
      <Stack direction="row" spacing={1} flexWrap="wrap" useFlexGap>
        <Button variant="outlined" onClick={json} disabled={working}>Export selected report JSON</Button>
        <Button variant="outlined" onClick={() => { void xlsx(); }} disabled={working}
          startIcon={working ? <CircularProgress size={16} /> : undefined}
        >
          {working ? 'Preparing XLSX…' : 'Export selected report XLSX'}
        </Button>
      </Stack>
      <Typography variant="caption" color="text.secondary">
        Includes the run, configuration, coverage and query results loaded in these details
        ({report.metricQueries.length} metric queries, {report.percentileQueries.length} percentile queries).
        Query bounds and exact values are retained. This report is not a full raw history archive.
      </Typography>
      {error && <Alert severity="error">{error}</Alert>}
    </Stack>
  );
}
