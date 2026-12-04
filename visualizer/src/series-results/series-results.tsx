import { lazy, Suspense, useEffect, useState } from 'react';
import {
  Accordion, AccordionDetails, AccordionSummary, Alert, Box, Button, MenuItem,
  Skeleton, Stack, TextField, Typography,
} from '@mui/material';
import ExpandMoreIcon from '@mui/icons-material/ExpandMore';
import { date, validateWindow, virtualSeconds } from '../database-results/format';
import { AttemptsTable, PairedTable, VariantTable } from './comparison-tables';
import ComparisonExports from './comparison-exports';
import GoodputPlot from './goodput-plot';
import { seriesResultsApi } from './runtime';
import type { ComparisonPhase, ComparisonQuery, SeriesComparison, SeriesListEntry, SeriesRow } from './types';

const SeriesGuide = lazy(() => import('./series-guide'));
const phases: Record<ComparisonPhase, string> = {
  payload: 'Payload', handshake: 'Handshake', transfer: 'Complete transfer', lifetime: 'Connection lifetime',
};

interface ComparisonRequest { seriesId: string; query: ComparisonQuery }
interface ComparisonState {
  request: ComparisonRequest;
  loading: boolean;
  series: SeriesRow | null;
  comparison: SeriesComparison | null;
  error: string | null;
}

export default function SeriesResults() {
  const [series, setSeries] = useState<SeriesListEntry[]>([]);
  const [listLoading, setListLoading] = useState(true);
  const [listError, setListError] = useState<string | null>(null);
  const [listRevision, setListRevision] = useState(0);
  const [seriesId, setSeriesId] = useState('');
  const [draft, setDraft] = useState<ComparisonQuery>({
    phase: 'payload', fromNanoseconds: '0', toNanoseconds: '0',
  });
  const [inputError, setInputError] = useState<string | null>(null);
  const [request, setRequest] = useState<ComparisonRequest | null>(null);
  const [state, setState] = useState<ComparisonState | null>(null);
  const [guideOpen, setGuideOpen] = useState(false);
  const current = state?.request === request ? state : null;

  useEffect(() => {
    const controller = new AbortController();
    setListLoading(true);
    setListError(null);
    seriesResultsApi.list(controller.signal).then(entries => {
      if (!controller.signal.aborted) setSeries(entries);
    }).catch((failure: unknown) => {
      if (!controller.signal.aborted) setListError(message(failure));
    }).finally(() => {
      if (!controller.signal.aborted) setListLoading(false);
    });
    return () => controller.abort();
  }, [listRevision]);

  useEffect(() => {
    if (!request) return;
    const controller = new AbortController();
    setState({ request, loading: true, series: null, comparison: null, error: null });
    Promise.all([
      seriesResultsApi.get(request.seriesId, controller.signal),
      seriesResultsApi.comparison(request.seriesId, request.query, controller.signal),
    ]).then(([seriesRow, comparison]) => {
      if (!controller.signal.aborted) {
        setState({ request, loading: false, series: seriesRow, comparison, error: null });
      }
    }).catch((failure: unknown) => {
      if (controller.signal.aborted) return;
      setState({ request, loading: false, series: null, comparison: null, error: message(failure) });
      controller.abort();
    });
    return () => controller.abort();
  }, [request]);

  function change(patch: Partial<ComparisonQuery>) {
    setDraft(value => ({ ...value, ...patch }));
    setInputError(null);
    setRequest(null);
  }

  function compare() {
    try {
      validateWindow(draft.fromNanoseconds, draft.toNanoseconds);
      setRequest({ seriesId, query: { ...draft } });
      setInputError(null);
    } catch (failure) {
      setInputError(message(failure));
    }
  }

  return (
    <Stack spacing={2}>
      <Stack direction="row" justifyContent="space-between" alignItems="flex-start" spacing={2}>
        <Typography variant="body2" color="text.secondary">
          Compare recorded variants and independent seeds. Planned, failed and removed attempts remain visible.
          Select a series and load a comparison; endpoint histories are not requested.
        </Typography>
        <Button onClick={() => setListRevision(value => value + 1)} disabled={listLoading}>Refresh series</Button>
      </Stack>
      {listLoading && !series.length && <Skeleton variant="rectangular" height={64}
        role="status" aria-label="Loading experiment series" />}
      {listError && <Alert severity="error" action={
        <Button color="inherit" onClick={() => setListRevision(value => value + 1)}>Retry</Button>
      }>{listError}</Alert>}
      {!listLoading && !listError && !series.length && (
        <Typography color="text.secondary">No recorded experiment series yet.</Typography>
      )}
      {series.length > 0 && <>
        <Stack direction="row" gap={1.5} flexWrap="wrap">
          <TextField select size="small" label="Recorded series" value={seriesId} disabled={listLoading}
            sx={{ minWidth: 280, maxWidth: 520 }} onChange={event => {
              setSeriesId(event.target.value);
              setRequest(null);
              setInputError(null);
            }}
          >
            <MenuItem value="" disabled>Choose a recorded series</MenuItem>
            {series.map(entry => <MenuItem key={entry.seriesId} value={entry.seriesId}>
              {entry.seriesId} · {entry.status} · {entry.plannedAttempts} attempts
            </MenuItem>)}
          </TextField>
          <TextField select size="small" label="Percentile phase" value={draft.phase} sx={{ minWidth: 200 }}
            onChange={event => change({ phase: event.target.value as ComparisonPhase })}
          >
            {Object.entries(phases).map(([value, label]) => <MenuItem key={value} value={value}>{label}</MenuItem>)}
          </TextField>
          <TextField size="small" label="From virtual ns" value={draft.fromNanoseconds}
            onChange={event => change({ fromNanoseconds: event.target.value })} />
          <TextField size="small" label="To virtual ns (0 = open)" value={draft.toNanoseconds}
            onChange={event => change({ toNanoseconds: event.target.value })} />
          <Button variant="contained" disabled={!seriesId || current?.loading}
            onClick={compare}>Compare selected series</Button>
        </Stack>
        <Typography variant="caption" color="text.secondary">
          Phase and time bounds filter completed percentile measurements. Goodput, success and drop rates
          describe each whole observed run. The percentile window includes its lower bound and excludes its upper bound.
        </Typography>
      </>}
      {inputError && <Alert severity="error">{inputError}</Alert>}
      {request && (!current || current.loading) && <Skeleton variant="rectangular" height={230}
        role="status" aria-label="Loading series comparison" />}
      {current?.error && <Alert severity="error" action={
        <Button color="inherit" onClick={() => setRequest(request ? { ...request } : null)}>Retry</Button>
      }>{current.error}</Alert>}
      {current?.series && current.comparison && (
        <LoadedComparison key={`${current.series.seriesId}:${JSON.stringify(request?.query)}`}
          series={current.series} comparison={current.comparison} />
      )}
      <Accordion expanded={guideOpen} onChange={(_, open) => setGuideOpen(open)} disableGutters>
        <AccordionSummary expandIcon={<ExpandMoreIcon />}>
          <Typography>How to read series comparisons</Typography>
        </AccordionSummary>
        <AccordionDetails>
          {guideOpen && <Suspense fallback={<Typography role="status">Loading comparison guide…</Typography>}>
            <SeriesGuide />
          </Suspense>}
        </AccordionDetails>
      </Accordion>
    </Stack>
  );
}

function LoadedComparison({ series, comparison }: { series: SeriesRow; comparison: SeriesComparison }) {
  const [manifestOpen, setManifestOpen] = useState(false);
  const available = comparison.attempts.filter(attempt => attempt.available).length;
  return (
    <Stack spacing={2}>
      <Box>
        <Typography variant="h6" component="h3">{comparison.seriesId}</Typography>
        <Typography variant="body2" color="text.secondary">
          {comparison.attempts.length} planned attempts · {available} available
          {' · '}{comparison.attempts.length - available} unavailable
        </Typography>
        <Typography variant="caption" color="text.secondary" component="p">
          {phases[comparison.phase]} percentile window: from {virtualSeconds(comparison.fromNanoseconds)}
          {' '}to {comparison.toNanoseconds === '0' ? 'an open end' : virtualSeconds(comparison.toNanoseconds)}.
          {' '}Plan revision {series.revision}, updated {date(series.updatedAt)}.
        </Typography>
      </Box>
      {comparison.warnings.map((warning, index) => <Alert key={index} severity="warning">{warning}</Alert>)}
      {comparison.variants.length > 0 && <>
        <GoodputPlot variants={comparison.variants} />
        <Typography variant="subtitle1" component="h4">Variant statistics</Typography>
        <VariantTable variants={comparison.variants} />
        <Typography variant="body2" color="text.secondary">
          Repetitions of the same seed are averaged before calculating mean, sample SD and 95% CI.
          Each independent seed contributes once. Metric counts can differ when measurements are unavailable.
          The p99 column is a mean of per-run p99 values, never a global p99 across transfers.
        </Typography>
        <Typography variant="subtitle1" component="h4">Paired goodput differences</Typography>
        <PairedTable paired={comparison.paired} />
        <Typography variant="caption" color="text.secondary">
          Differences are compared variant minus baseline, using matching independent seeds within the same scenario.
          Positive values favor the compared variant. Intervals use the normalApprox95 method and are weak with few seeds.
          One contributing seed has no SD or confidence interval.
        </Typography>
      </>}
      <Typography variant="subtitle1" component="h4">Every planned attempt</Typography>
      {comparison.attempts.length > 0 ? <AttemptsTable attempts={comparison.attempts} />
        : <Typography color="text.secondary">This series has no planned attempts.</Typography>}
      <ComparisonExports report={{
        reportVersion: 1, scope: 'seriesComparison', exportedAt: new Date().toISOString(), series, comparison,
      }} />
      <Accordion expanded={manifestOpen} onChange={(_, open) => setManifestOpen(open)} disableGutters>
        <AccordionSummary expandIcon={<ExpandMoreIcon />}><Typography>Durable series plan</Typography></AccordionSummary>
        <AccordionDetails>{manifestOpen && (
          <Box component="pre" sx={{ m: 0, maxHeight: 360, overflow: 'auto', fontSize: 12 }}>
            {JSON.stringify(series.manifest, null, 2)}
          </Box>
        )}</AccordionDetails>
      </Accordion>
    </Stack>
  );
}

function message(failure: unknown): string {
  return failure instanceof Error ? failure.message : 'Series comparison request failed.';
}
