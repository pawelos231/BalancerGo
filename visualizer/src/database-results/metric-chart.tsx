import { useEffect, useId, useState } from 'react';
import {
  Alert, Box, Button, Card, CardContent, Skeleton, Stack, Typography,
} from '@mui/material';
import { databaseResultsApi } from './runtime';
import { count, historyCoverage, virtualSeconds } from './format';
import type { MetricHistory, MetricQuery } from './types';

interface MetricChartProps {
  runId: string;
  title: string;
  query: MetricQuery;
  onLoaded: (query: MetricQuery, history: MetricHistory) => void;
}

interface ChartState {
  key: string;
  loading: boolean;
  history: MetricHistory | null;
  error: string | null;
}

export default function MetricChart({ runId, title, query, onLoaded }: MetricChartProps) {
  const key = `${runId}:${JSON.stringify(query)}`;
  const serializedQuery = JSON.stringify(query);
  const [attempt, setAttempt] = useState(0);
  const [state, setState] = useState<ChartState>({ key: '', loading: true, history: null, error: null });
  const current = state.key === key ? state : { key, loading: true, history: null, error: null };

  useEffect(() => {
    const controller = new AbortController();
    const request = JSON.parse(serializedQuery) as MetricQuery;
    const requestKey = `${runId}:${serializedQuery}`;
    setState({ key: requestKey, loading: true, history: null, error: null });
    databaseResultsApi.metrics(runId, request, controller.signal).then(history => {
      if (controller.signal.aborted) return;
      setState({ key: requestKey, loading: false, history, error: null });
      onLoaded(request, history);
    }).catch((failure: unknown) => {
      if (!controller.signal.aborted) {
        setState({
          key: requestKey, loading: false, history: null,
          error: failure instanceof Error ? failure.message : 'Metric request failed.',
        });
      }
    });
    return () => controller.abort();
  }, [runId, serializedQuery, attempt, onLoaded]);

  const coverage = historyCoverage(current.history?.historyManifest);
  const skipped = query.endpointKind === 'client' && coverage.clientsSkipped;
  return (
    <Card variant="outlined" sx={{ minWidth: 0 }}>
      <CardContent>
        <Typography variant="subtitle1" component="h3">{title}</Typography>
        {current.history && (coverage.possiblyIncomplete || coverage.unknown || skipped || coverage.intervalIncreased) && (
          <Typography variant="body2" color="warning.main">
            {coverage.possiblyIncomplete && 'History may be incomplete.'}
            {coverage.unknown && 'Recording coverage unknown.'}
            {coverage.intervalIncreased && ' Periodic sampling slowed down.'}
            {skipped && ' Some client sampling slots were skipped.'}
            {' '}Gaps have no recorded value. They do not imply zero.
          </Typography>
        )}
        {current.loading ? (
          <Box role="status" aria-label={`Loading ${title}`}>
            <Skeleton variant="rectangular" height={170} sx={{ mt: 1 }} />
          </Box>
        ) : current.error ? (
          <Alert severity="error" sx={{ mt: 1 }}
            action={<Button color="inherit" onClick={() => setAttempt(value => value + 1)}>Retry</Button>}
          >
            {current.error}
          </Alert>
        ) : current.history && (
          <HistoryPlot history={current.history} title={title} />
        )}
      </CardContent>
    </Card>
  );
}

function HistoryPlot({ history, title }: { history: MetricHistory; title: string }) {
  const labelId = useId();
  if (!history.points.length) {
    return (
      <Stack spacing={1} justifyContent="center" sx={{ minHeight: 180 }}>
        <Typography variant="h6">NO DATA</Typography>
        <Typography variant="body2" color="text.secondary">
          {history.message || 'Reason: No stored samples are available in the requested range.'}
        </Typography>
        {history.missingFields?.length ? (
          <Typography variant="caption">Required fields: {history.missingFields.join(', ')}</Typography>
        ) : null}
      </Stack>
    );
  }

  const points = history.points.map(point => ({
    ...point, x: Number(point.virtualTimeNanoseconds) / 1e9, y: Number(point.value),
  })).filter(point => Number.isFinite(point.x) && Number.isFinite(point.y));
  if (!points.length) return <Alert severity="error">Recorded values cannot be plotted.</Alert>;
  const minX = Math.min(...points.map(point => point.x));
  const maxX = Math.max(...points.map(point => point.x));
  const minY = Math.min(0, ...points.map(point => point.y));
  const maxY = Math.max(...points.map(point => point.y));
  const x = (value: number) => maxX === minX ? 300 : 38 + (value - minX) / (maxX - minX) * 524;
  const y = (value: number) => maxY === minY ? 140 : 140 - (value - minY) / (maxY - minY) * 118;
  const coordinates = new Intl.NumberFormat('en-US', { maximumSignificantDigits: 4 });

  return (
    <Box sx={{ mt: 1 }}>
      <Box component="svg" viewBox="0 0 600 180" role="img" aria-labelledby={labelId}
        sx={{ width: '100%', display: 'block', color: 'primary.main' }}
      >
        <title id={labelId}>{title}: {points.length} recorded points; {history.unit}</title>
        <path d="M38 16 V140 H562" fill="none" stroke="currentColor" opacity={0.3} />
        <text x="38" y="173" fill="currentColor" fontSize="11">≈ {coordinates.format(minX)} s</text>
        <text x="562" y="173" textAnchor="end" fill="currentColor" fontSize="11">
          ≈ {coordinates.format(maxX)} s
        </text>
        <text x="40" y="14" fill="currentColor" fontSize="11">
          ≈ {coordinates.format(maxY)} {history.unit}
        </text>
        {points.map((point, index) => (
          <circle key={`${point.virtualTimeNanoseconds}:${index}`}
            cx={x(point.x)} cy={y(point.y)} r={2.5} fill="currentColor"
          >
            <title>{virtualSeconds(point.virtualTimeNanoseconds)}: {point.value} {history.unit}</title>
          </circle>
        ))}
      </Box>
      <Typography variant="caption" color="text.secondary" component="p">
        {count(history.sampleCount)} samples · {history.aggregation} · recorded points only.
        Axes are approximate; point tooltips and exports retain exact values.
      </Typography>
      <Typography variant="caption" color="text.secondary" component="p">
        Recorded range: {virtualSeconds(history.points[0].virtualTimeNanoseconds)}
        {' – '}{virtualSeconds(history.points[history.points.length - 1].virtualTimeNanoseconds)}.
      </Typography>
    </Box>
  );
}
