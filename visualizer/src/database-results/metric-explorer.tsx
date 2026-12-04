import { useState } from 'react';
import { Alert, Button, MenuItem, Stack, TextField, Typography } from '@mui/material';
import { fieldsForScope, METRIC_FIELDS } from '../metrics/config';
import type { MetricField, MetricsScope } from '../metrics/config';
import { validateWindow } from './format';
import { defaultQuery } from './queries';
import MetricChart from './metric-chart';
import type { EndpointKind, MetricHistory, MetricQuery } from './types';

const scope: Record<EndpointKind, MetricsScope> = {
  loadBalancer: 'loadBalancer', backend: 'backends', client: 'clients',
};

export default function MetricExplorer({ runId, onLoaded }: {
  runId: string;
  onLoaded: (query: MetricQuery, history: MetricHistory) => void;
}) {
  const [draft, setDraft] = useState(defaultQuery('queuePackets'));
  const [query, setQuery] = useState(draft);
  const [error, setError] = useState<string | null>(null);
  const fields = [...fieldsForScope(scope[draft.endpointKind]), 'networkDropPercent'];
  if (draft.endpointKind !== 'client') fields.push('cpuDropPercent');
  const counter = draft.field in METRIC_FIELDS
    && METRIC_FIELDS[draft.field as MetricField].kind === 'counter';

  function change(patch: Partial<MetricQuery>) {
    setDraft(value => ({ ...value, ...patch }));
    setError(null);
  }

  function apply() {
    try {
      validateWindow(draft.fromNanoseconds, draft.toNanoseconds);
      setQuery({ ...draft, endpointId: draft.endpointId?.trim(), clientGroupId: draft.clientGroupId?.trim() });
      setError(null);
    } catch (failure) {
      setError(failure instanceof Error ? failure.message : 'Invalid query.');
    }
  }

  return (
    <Stack spacing={2}>
      <Stack direction="row" flexWrap="wrap" gap={1.5}>
        <TextField select size="small" label="Endpoint kind" value={draft.endpointKind}
          sx={{ minWidth: 170 }} onChange={event => change({
            endpointKind: event.target.value as EndpointKind,
            field: 'queuePackets', mode: 'value', endpointId: '', clientGroupId: '',
          })}
        >
          <MenuItem value="loadBalancer">Load balancer</MenuItem>
          <MenuItem value="backend">Backend</MenuItem>
          <MenuItem value="client">Client</MenuItem>
        </TextField>
        <TextField select size="small" label="Metric field" value={draft.field}
          sx={{ minWidth: 230 }} onChange={event => change({ field: event.target.value, mode: 'value' })}
        >
          {fields.map(field => <MenuItem key={field} value={field}>{field}</MenuItem>)}
        </TextField>
        <TextField select size="small" label="Display" value={draft.mode}
          sx={{ minWidth: 160 }} onChange={event => change({ mode: event.target.value as MetricQuery['mode'] })}
        >
          <MenuItem value="value">Recorded value</MenuItem>
          <MenuItem value="rate" disabled={!counter}>Rate per second</MenuItem>
        </TextField>
        <TextField size="small" label="Endpoint ID (optional)" value={draft.endpointId ?? ''}
          onChange={event => change({ endpointId: event.target.value })} />
        {draft.endpointKind === 'client' && (
          <TextField size="small" label="Client group (optional)" value={draft.clientGroupId ?? ''}
            onChange={event => change({ clientGroupId: event.target.value })} />
        )}
        <TextField size="small" label="From virtual ns" value={draft.fromNanoseconds}
          onChange={event => change({ fromNanoseconds: event.target.value })} />
        <TextField size="small" label="To virtual ns (0 = open)" value={draft.toNanoseconds}
          onChange={event => change({ toNanoseconds: event.target.value })} />
      </Stack>
      <Button variant="outlined" onClick={apply} sx={{ alignSelf: 'flex-start' }}>Load selected metric</Button>
      {error && <Alert severity="error">{error}</Alert>}
      <Typography variant="body2" color="text.secondary">
        Value queries report the mean recorded sample, rather than a sum across endpoints.
        Rates use actual observation intervals. Each query returns up to 500 points.
        Time windows include the lower bound and exclude the upper bound.
      </Typography>
      <MetricChart runId={runId} query={query} title={`${query.field} · ${query.endpointKind}`} onLoaded={onLoaded} />
    </Stack>
  );
}
