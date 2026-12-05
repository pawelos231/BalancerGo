import { Alert, Box, Button, LinearProgress, Paper, Stack, TextField, Typography } from '@mui/material';
import { useEffect, useState } from 'react';
import type { InspectionState, InspectionTarget } from '../telemetry/inspection';
import type { TopologyGraph } from './types';
import { formatNumber } from './format';
import TopologyInspector from './topology-inspector';
import ControlPlaneDetails from '../components/control-plane-details';

interface InspectionPanelProps {
  inspection: InspectionState;
  topology: TopologyGraph;
  connected: boolean;
  running: boolean;
  onInspect: (target: InspectionTarget | null) => void;
  onRetry: () => void;
}

// Only the open panel receives detail data. A new target clears the previous reply.
export default function InspectionPanel({
  inspection, topology, connected, running, onInspect, onRetry,
}: InspectionPanelProps) {
  const appliedSearch = inspection.target?.search ?? '';
  const [search, setSearch] = useState(appliedSearch);
  // Returning to the same backend may clear its previous filter.
  useEffect(() => setSearch(appliedSearch), [appliedSearch]);
  const { target, snapshot } = inspection;
  if (!target) return null;

  const details = snapshot?.data;
  const node = details?.node ?? null;
  const link = details?.link ?? null;
  const nodes = node
    ? [...topology.nodes.filter(item => item.id !== node.id), node]
    : topology.nodes;
  const detailGraph = {
    nodes,
    links: details?.links ?? topology.links,
    ingress: details?.ingress ?? topology.ingress,
    interfaces: details?.interfaces ?? topology.interfaces,
  };
  const labels = new Map(nodes.map(item => [item.id, item.label]));
  const showsClients = target.kind === 'backend' || target.kind === 'clientGroup';
  const offset = details?.offset ?? target.offset ?? 0;
  const limit = details?.limit || 50;

  return (
    <Paper variant="outlined" sx={{ p: 2 }} aria-label="Selected resource details">
      <Stack spacing={2}>
        <Stack direction="row" justifyContent="space-between" alignItems="center" spacing={2}>
          <Box sx={{ minWidth: 0 }}>
            <Typography variant="h6" sx={{ overflowWrap: 'anywhere' }}>
              Details · {target.id}
            </Typography>
            {snapshot && <Typography variant="caption" color="text.secondary">
              Sample {snapshot.sampleSequence} · {formatNumber(snapshot.virtualTimeSeconds, 6)} s virtual
            </Typography>}
          </Box>
          <Button onClick={() => onInspect(null)}>Close details</Button>
        </Stack>

        {inspection.status === 'loading' && <>
          <LinearProgress aria-label="Loading selected resource details" />
          <Typography variant="body2">
            {connected ? 'Waiting for details at the next publication…' : 'Reconnecting before requesting details…'}
          </Typography>
        </>}
        {inspection.status === 'unavailable' && <Alert severity="info">
          {inspection.error || 'This resource is no longer available in the current run.'}
        </Alert>}
        {inspection.status === 'error' && <Alert severity="error"
          action={<Button onClick={onRetry}>Retry details</Button>}>
          {inspection.error || 'Cannot load resource details.'}
        </Alert>}

        {inspection.status === 'ready' && details && <>
          <TopologyInspector node={node} link={link} nodeLabels={labels}
            running={running} topology={detailGraph} />
          {details.controlPlane && <ControlPlaneDetails diagnostics={details.controlPlane} />}

          {(details.links?.length ?? 0) > 0 && <Stack direction="row" spacing={1} flexWrap="wrap" useFlexGap>
            {details.links!.map(item => <Button key={item.id} size="small" variant="outlined"
              onClick={() => onInspect({ kind: 'link', id: item.id })}>
              Inspect {item.label || item.id}
            </Button>)}
          </Stack>}

          {showsClients && <Stack spacing={1.5}>
            <Typography variant="subtitle1">Clients · {formatNumber(details.totalClients)} matching</Typography>
            <Stack component="form" direction={{ xs: 'column', sm: 'row' }} spacing={1}
              onSubmit={event => {
                event.preventDefault();
                onInspect({ ...target, offset: 0, limit: 50, search: search.trim() });
              }}>
              <TextField label="Find client by ID or address" size="small"
                value={search} onChange={event => setSearch(event.target.value)}
                slotProps={{ htmlInput: { maxLength: 256 } }} sx={{ flex: 1 }} />
              <Button type="submit" variant="outlined">Search clients</Button>
            </Stack>
            {(details.clients ?? []).map(client => <Button key={client.id}
              variant="outlined" sx={{ justifyContent: 'flex-start', textTransform: 'none' }}
              onClick={() => onInspect({ kind: 'client', id: client.id })}>
              {client.id} · {client.key.SrcIP}:{client.key.SrcPort}
              {' · '}{client.sourceMode === 'syn-only' ? 'SYN-only source' : client.active ? 'Active' : 'Closed'}
            </Button>)}
            {(details.clients?.length ?? 0) === 0 && <Typography variant="body2" color="text.secondary">
              No clients match this request.
            </Typography>}
            <Stack direction="row" spacing={1} alignItems="center">
              <Button disabled={offset === 0} onClick={() => onInspect({
                ...target, offset: Math.max(0, offset - limit), limit,
              })}>Previous clients</Button>
              <Typography variant="body2">Page {Math.floor(offset / limit) + 1}</Typography>
              <Button disabled={!details.hasMore} onClick={() => onInspect({
                ...target, offset: offset + limit, limit,
              })}>Next clients</Button>
            </Stack>
          </Stack>}
        </>}
      </Stack>
    </Paper>
  );
}
