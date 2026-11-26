import { useEffect, useRef, useState } from 'react';
import { Alert, Button, CircularProgress, Stack, Typography } from '@mui/material';
import { downloadResultFile } from '../results/export';
import { comparisonJSON, comparisonXLSX } from './export';
import type { SeriesComparisonReport } from './export';

export default function ComparisonExports({ report }: { report: SeriesComparisonReport }) {
  const [error, setError] = useState<string | null>(null);
  const [working, setWorking] = useState(false);
  const operation = useRef<AbortController | null>(null);
  useEffect(() => () => operation.current?.abort(), []);

  function json() {
    try {
      setError(null);
      downloadResultFile(comparisonJSON(report));
    } catch (failure) {
      setError(failure instanceof Error ? failure.message : 'Comparison JSON export failed.');
    }
  }

  async function xlsx() {
    if (operation.current) return;
    const controller = new AbortController();
    operation.current = controller;
    setWorking(true);
    setError(null);
    try {
      const file = await comparisonXLSX(report, controller.signal);
      if (!controller.signal.aborted) downloadResultFile(file);
    } catch (failure) {
      if (!controller.signal.aborted) {
        setError(failure instanceof Error ? failure.message : 'Comparison XLSX export failed.');
      }
    } finally {
      if (!controller.signal.aborted) setWorking(false);
      if (operation.current === controller) operation.current = null;
    }
  }

  return (
    <Stack spacing={1}>
      <Stack direction="row" spacing={1} flexWrap="wrap" useFlexGap>
        <Button variant="outlined" onClick={json} disabled={working}>Export comparison JSON</Button>
        <Button variant="outlined" onClick={() => { void xlsx(); }} disabled={working}
          startIcon={working ? <CircularProgress size={16} /> : undefined}
        >{working ? 'Preparing XLSX…' : 'Export comparison XLSX'}</Button>
      </Stack>
      <Typography variant="caption" color="text.secondary">
        Includes the durable series plan, every attempt and reason, query bounds, variant statistics
        and paired comparisons. Seeds and per-attempt percentile nanoseconds remain exact text.
        Summary estimates retain the server's numeric precision. No raw endpoint history is fetched.
      </Typography>
      {error && <Alert severity="error">{error}</Alert>}
    </Stack>
  );
}
