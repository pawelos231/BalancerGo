import { lazy, Suspense, useEffect, useRef, useState } from 'react';
import {
  Accordion, AccordionDetails, AccordionSummary, Alert, Box, Button, Card, CardContent,
  Chip, Skeleton, Stack, Table, TableBody, TableCell, TableContainer, TableHead,
  TablePagination, TableRow, Typography,
} from '@mui/material';
import ExpandMoreIcon from '@mui/icons-material/ExpandMore';
import { databaseResultsApi } from '../database-results/runtime';
import { count, date, virtualSeconds } from '../database-results/format';
import type { DatabaseRun } from '../database-results/types';
import type useDatabaseResults from '../database-results/use-database-results';

const RunDetails = lazy(() => import('../database-results/run-details'));
const SeriesResults = lazy(() => import('../series-results/series-results'));
type ResultsPageProps = ReturnType<typeof useDatabaseResults>;

export default function ResultsPage({ runs, loading, error, refresh }: ResultsPageProps) {
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [seriesOpen, setSeriesOpen] = useState(false);
  const [selection, setSelection] = useState<{
    id: string;
    loading: boolean;
    run: DatabaseRun | null;
    error: string | null;
  } | null>(null);
  const [page, setPage] = useState(0);
  const [detailRevision, setDetailRevision] = useState(0);
  const [actionError, setActionError] = useState<string | null>(null);
  const [deleting, setDeleting] = useState<string | null>(null);
  const deletion = useRef<AbortController | null>(null);
  const details = useRef<HTMLDivElement>(null);
  const currentPage = Math.min(page, Math.max(0, Math.ceil(runs.length / 10) - 1));
  const current = selection?.id === selectedId ? selection : null;

  useEffect(() => () => deletion.current?.abort(), []);
  useEffect(() => {
    if (!selectedId) return;
    const controller = new AbortController();
    const id = selectedId;
    setSelection({ id, loading: true, run: null, error: null });
    databaseResultsApi.get(id, controller.signal).then(run => {
      if (!controller.signal.aborted) setSelection({ id, loading: false, run, error: null });
    }).catch((failure: unknown) => {
      if (!controller.signal.aborted) setSelection({
        id, loading: false, run: null,
        error: failure instanceof Error ? failure.message : 'Cannot load this result.',
      });
    });
    return () => controller.abort();
  }, [selectedId, detailRevision]);

  useEffect(() => {
    if (selectedId) details.current?.scrollIntoView({ behavior: 'smooth', block: 'start' });
  }, [selectedId]);

  async function remove(runId: string) {
    if (deletion.current) return;
    const controller = new AbortController();
    deletion.current = controller;
    setDeleting(runId);
    setActionError(null);
    try {
      await databaseResultsApi.remove(runId, controller.signal);
      if (controller.signal.aborted) return;
      setSelectedId(currentId => currentId === runId ? null : currentId);
      refresh();
    } catch (failure) {
      if (!controller.signal.aborted) setActionError(failure instanceof Error ? failure.message : 'Deletion failed.');
    } finally {
      if (!controller.signal.aborted) setDeleting(null);
      if (deletion.current === controller) deletion.current = null;
    }
  }

  return (
    <Stack spacing={2} sx={{ mt: 3, pb: 2 }}>
      <Stack direction="row" justifyContent="space-between" spacing={2}>
        <Box>
          <Typography variant="h4" component="h1">Results</Typography>
          <Typography color="text.secondary" sx={{ mt: 0.5 }}>
            Saved runs are read from the database. Open a run to load its charts and details.
          </Typography>
        </Box>
        <Button variant="outlined" onClick={refresh} disabled={loading}>Refresh results</Button>
      </Stack>
      {error && (
        <Alert severity="error" action={<Button color="inherit" onClick={refresh}>Retry</Button>}>
          {error}
        </Alert>
      )}
      {actionError && <Alert severity="error" onClose={() => setActionError(null)}>{actionError}</Alert>}
      {loading && !runs.length ? (
        <Box role="status" aria-label="Loading database results">
          {[0, 1, 2].map(key => <Skeleton key={key} variant="rectangular" height={62} sx={{ mb: 1 }} />)}
        </Box>
      ) : !runs.length && !error ? (
        <Card variant="outlined">
          <CardContent sx={{ py: 5, textAlign: 'center' }}>
            <Typography variant="h6" component="h2">No saved results yet</Typography>
            <Typography color="text.secondary" sx={{ mt: 1 }}>
              Finished runs are saved automatically. For an interrupted run, choose Stop and save to Results.
            </Typography>
          </CardContent>
        </Card>
      ) : runs.length > 0 && (
        <Card variant="outlined">
          <TableContainer>
            <Table size="small" aria-label="Database results" sx={{ minWidth: 720 }}>
              <TableHead>
                <TableRow>
                  {['Run', 'Status', 'Observed time', 'Saved records', 'Saved on', 'Actions'].map(label => (
                    <TableCell key={label}>{label}</TableCell>
                  ))}
                </TableRow>
              </TableHead>
              <TableBody>
                {runs.slice(currentPage * 10, currentPage * 10 + 10).map(run => (
                  <TableRow key={run.runId} selected={selectedId === run.runId}>
                    <TableCell sx={{ maxWidth: 300, overflowWrap: 'anywhere' }}>
                      <Typography variant="subtitle2">{run.scenarioName || run.runId}</Typography>
                      <Typography variant="caption" color="text.secondary">seed {run.seed}</Typography>
                    </TableCell>
                    <TableCell>
                      <Stack direction="row" gap={0.5} flexWrap="wrap">
                        <Chip size="small" label={run.executionStatus} />
                        <Chip
                          size="small"
                          label={run.persistenceStatus}
                          color={run.persistenceStatus === 'success' ? 'success' : 'default'}
                        />
                      </Stack>
                    </TableCell>
                    <TableCell>{virtualSeconds(run.observedUntilNanoseconds)}</TableCell>
                    <TableCell>{count(run.savedSamples)}</TableCell>
                    <TableCell>{date(run.savedAt)}</TableCell>
                    <TableCell>
                      <Stack direction="row" spacing={0.5}>
                        <Button
                          size="small"
                          onClick={() => setSelectedId(run.runId)}
                          aria-label={`Open result ${run.runId}`}
                        >
                          Open
                        </Button>
                        <Button
                          size="small"
                          color="error"
                          disabled={deleting !== null}
                          onClick={() => { void remove(run.runId); }}
                          aria-label={`Delete result ${run.runId}`}
                        >
                          {deleting === run.runId ? 'Deleting…' : 'Delete'}
                        </Button>
                      </Stack>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
          <TablePagination component="div" count={runs.length} page={currentPage} rowsPerPage={10}
            rowsPerPageOptions={[]} onPageChange={(_, next) => setPage(next)} />
        </Card>
      )}

      <Accordion expanded={seriesOpen} onChange={(_, open) => setSeriesOpen(open)} disableGutters>
        <AccordionSummary expandIcon={<ExpandMoreIcon />}>
          <Typography>Compare experiment series</Typography>
        </AccordionSummary>
        <AccordionDetails>
          {seriesOpen && <Suspense fallback={
            <Skeleton variant="rectangular" height={90} role="status" aria-label="Loading series comparison tools" />
          }><SeriesResults /></Suspense>}
        </AccordionDetails>
      </Accordion>

      {selectedId && (
        <Box ref={details} sx={{ scrollMarginTop: 16 }}>
          <Stack direction="row" justifyContent="flex-end" spacing={1} sx={{ mb: 1 }}>
            <Button onClick={() => setDetailRevision(value => value + 1)}>Refresh details</Button>
            <Button onClick={() => setSelectedId(null)}>Close details</Button>
          </Stack>
          {!current || current.loading ? (
            <Skeleton variant="rectangular" height={240} aria-label="Loading result details" />
          ) : current.error ? (
            <Alert severity="error">{current.error}</Alert>
          ) : current.run && (
            <Suspense fallback={<Skeleton variant="rectangular" height={240} aria-label="Loading result charts" />}>
              <RunDetails key={current.run.runId} run={current.run} />
            </Suspense>
          )}
        </Box>
      )}
    </Stack>
  );
}
