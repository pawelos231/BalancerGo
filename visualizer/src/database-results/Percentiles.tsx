import { useEffect, useState } from 'react';
import {
  Alert, Button, MenuItem, Skeleton, Stack, Table, TableBody, TableCell,
  TableContainer, TableHead, TableRow, TextField, Typography,
} from '@mui/material';
import { databaseResultsApi } from './runtime';
import { count, historyCoverage, validateWindow } from './format';
import type { PercentileQuery, PercentileSummary, TransferPhase } from './types';

const phases: Record<TransferPhase, string> = {
  handshake: 'Handshake',
  payload: 'Payload',
  transfer: 'Complete transfer',
  lifetime: 'Connection lifetime',
};

interface PercentilesProps {
  runId: string;
  onLoaded: (query: PercentileQuery, summary: PercentileSummary) => void;
}

export default function Percentiles({ runId, onLoaded }: PercentilesProps) {
  const [draft, setDraft] = useState<PercentileQuery>({
    phase: 'handshake',
    fromNanoseconds: '0',
    toNanoseconds: '0',
  });
  const [query, setQuery] = useState(draft);
  const [attempt, setAttempt] = useState(0);
  const [inputError, setInputError] = useState<string | null>(null);
  const [state, setState] = useState<{
    key: string;
    loading: boolean;
    data: PercentileSummary | null;
    error: string | null;
  }>({ key: '', loading: true, data: null, error: null });
  const serialized = JSON.stringify(query);
  const key = `${runId}:${serialized}`;
  const current = state.key === key ? state : { loading: true, data: null, error: null };

  useEffect(() => {
    const controller = new AbortController();
    const request = JSON.parse(serialized) as PercentileQuery;
    const requestKey = `${runId}:${serialized}`;
    setState({ key: requestKey, loading: true, data: null, error: null });
    databaseResultsApi.percentiles(runId, request, controller.signal).then(data => {
      if (controller.signal.aborted) return;
      setState({ key: requestKey, loading: false, data, error: null });
      onLoaded(request, data);
    }).catch((failure: unknown) => {
      if (!controller.signal.aborted) setState({
        key: requestKey, loading: false, data: null,
        error: failure instanceof Error ? failure.message : 'Percentile request failed.',
      });
    });
    return () => controller.abort();
  }, [runId, serialized, attempt, onLoaded]);

  function change(patch: Partial<PercentileQuery>) {
    setDraft(value => ({ ...value, ...patch }));
    setInputError(null);
  }

  function apply() {
    try {
      validateWindow(draft.fromNanoseconds, draft.toNanoseconds);
      setQuery({
        ...draft, backendId: draft.backendId?.trim(),
        clientGroupId: draft.clientGroupId?.trim(), clientId: draft.clientId?.trim(),
      });
      setInputError(null);
    } catch (failure) {
      setInputError(failure instanceof Error ? failure.message : 'Invalid time window.');
    }
  }

  const coverage = historyCoverage(current.data?.historyManifest);
  return (
    <Stack spacing={2}>
      <Typography variant="body2" color="text.secondary">
        Percentiles use stored completed phase measurements, with one observation per transfer.
        They cover the recorded cohort; missing measurements are not reconstructed from charts.
        The time window selects each phase by its completion timestamp.
      </Typography>
      <Stack direction="row" flexWrap="wrap" gap={1.5}>
        <TextField select size="small" label="Transfer phase" value={draft.phase}
          sx={{ minWidth: 200 }} onChange={event => change({ phase: event.target.value as TransferPhase })}
        >
          {Object.entries(phases).map(([value, label]) => <MenuItem key={value} value={value}>{label}</MenuItem>)}
        </TextField>
        <TextField size="small" label="Backend ID (optional)" value={draft.backendId ?? ''}
          onChange={event => change({ backendId: event.target.value })} />
        <TextField size="small" label="Client group (optional)" value={draft.clientGroupId ?? ''}
          onChange={event => change({ clientGroupId: event.target.value })} />
        <TextField size="small" label="Client ID (optional)" value={draft.clientId ?? ''}
          onChange={event => change({ clientId: event.target.value })} />
        <TextField size="small" label="From virtual ns" value={draft.fromNanoseconds}
          onChange={event => change({ fromNanoseconds: event.target.value })} />
        <TextField size="small" label="To virtual ns (0 = open)" value={draft.toNanoseconds}
          onChange={event => change({ toNanoseconds: event.target.value })} />
      </Stack>
      <Button variant="outlined" onClick={apply} sx={{ alignSelf: 'flex-start' }}>Load selected percentiles</Button>
      {inputError && <Alert severity="error">{inputError}</Alert>}
      {current.data && (coverage.possiblyIncomplete || coverage.unknown) && (
        <Alert severity="warning">
          <strong>{coverage.possiblyIncomplete ? 'History may be incomplete.' : 'Recording coverage unknown.'}</strong>
          {' '}Stored measurements for this phase and selection: {count(current.data.count)}.
          {current.data.count === '0'
            ? ' A phase may have completed without being recorded.'
            : ' Missing measurements can change the mean, p95 and p99.'}
        </Alert>
      )}
      {current.loading ? (
        <Skeleton variant="rectangular" height={100} role="status" aria-label="Loading percentiles" />
      ) : current.error ? (
        <Alert severity="error" action={
          <Button color="inherit" onClick={() => setAttempt(value => value + 1)}>Retry</Button>
        }>
          {current.error}
        </Alert>
      ) : current.data && current.data.count === '0' ? (
        <Stack spacing={1}>
          <Typography variant="h6">NO DATA</Typography>
          <Typography variant="body2">
            {current.data.message || 'Reason: No completed phase measurements are available.'}
          </Typography>
        </Stack>
      ) : current.data && (
        <TableContainer>
          <Table size="small" aria-label="Recorded phase percentiles">
            <TableHead>
              <TableRow>
                {['Phase', 'Recorded count', 'Minimum ns', 'Mean ns', 'p95 ns', 'p99 ns', 'Maximum ns'].map(label => (
                  <TableCell key={label}>{label}</TableCell>
                ))}
              </TableRow>
            </TableHead>
            <TableBody>
              <TableRow>
                <TableCell>{phases[current.data.phase]}</TableCell>
                <TableCell>{count(current.data.count)}</TableCell>
                {[
                  current.data.min, current.data.mean, current.data.p95, current.data.p99, current.data.max,
                ].map((value, index) => (
                  <TableCell key={index}>{value ?? 'Unavailable'}</TableCell>
                ))}
              </TableRow>
            </TableBody>
          </Table>
        </TableContainer>
      )}
      <Typography variant="caption" color="text.secondary">
        Handshake ends at the accepted SYN-ACK. Payload ends at the final data ACK;
        complete transfer includes the handshake. Connection lifetime also includes TCP teardown.
        Incomplete phases have no duration. A measured zero remains zero.
      </Typography>
    </Stack>
  );
}
