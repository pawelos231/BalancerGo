import { Alert, Box, Chip, Paper, Stack, Typography } from '@mui/material';
import { useEffect } from 'react';
import type { SimulationMetadata } from '../types';
import type { InspectionState, InspectionTarget } from '../telemetry/inspection';
import TopologyCanvas from '../topology/topology-canvas';
import TopologySearch from '../topology/topology-search';
import InspectionPanel from '../topology/inspection-panel';
import { formatNumber } from '../topology/format';
import type { TopologyGraph, TopologySelection } from '../topology/types';
import useTopologyView from './use-topology-view';

interface TopologyPageProps {
  topology: TopologyGraph | null;
  simulation: SimulationMetadata | null;
  connected: boolean;
  inspection: InspectionState;
  onInspect: (target: InspectionTarget | null) => void;
  onRetryInspection: () => void;
}

// The diagram uses aggregates. Opening one panel subscribes only to that resource.
export default function TopologyPage({
  topology, simulation, connected, inspection, onInspect, onRetryInspection,
}: TopologyPageProps) {
  const { selection, onSelect, options, selectedOption, graph, viewKey } = useTopologyView(topology);

  // Leaving this page stops detail updates; Results continues collecting aggregates.
  useEffect(() => () => onInspect(null), [onInspect]);

  function select(next: TopologySelection) {
    onSelect(next);
    if (!next) {
      onInspect(null);
      return;
    }
    if (next.kind === 'link') {
      onInspect({ kind: 'link', id: next.id });
      return;
    }
    const node = topology?.nodes.find(item => item.id === next.id);
    if (!node) return;
    if (node.kind === 'networkAggregator') {
      const lb = topology?.nodes.find(item => item.kind === 'loadBalancer');
      if (lb) onInspect({ kind: 'loadBalancer', id: lb.id });
      return;
    }
    const kinds = ['loadBalancer', 'backend', 'clientGroup', 'client'];
    if (kinds.includes(node.kind)) {
      onInspect({ kind: node.kind as InspectionTarget['kind'], id: node.id, limit: 50 });
    }
  }

  const empty = !graph || graph.nodes.length === 0;
  return (
    <Stack spacing={2.5} sx={{ py: 3 }}>
      <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}
        justifyContent="space-between" alignItems={{ sm: 'center' }}>
        <Box>
          <Typography variant="h5" component="h1" fontWeight={700}>Live network topology</Typography>
          <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5 }}>
            The graph summarizes client groups. Select a resource to request its details below.
          </Typography>
        </Box>
        {simulation && <Chip variant="outlined"
          color={simulation.status === 'running' ? 'primary' : 'default'}
          label={`${simulation.status} · ${formatNumber(simulation.virtualTimeSeconds, 3)} s virtual`} />}
      </Stack>
      {!connected && <Alert severity="warning">
        Disconnected. The graph shows the last received aggregates.
      </Alert>}

      {empty ? <Paper variant="outlined" sx={{ p: 5, textAlign: 'center' }}>
        <Typography variant="h6">No topology to display</Typography>
        <Typography color="text.secondary">Start a simulation to build its topology.</Typography>
      </Paper> : graph && topology && <>
        <TopologySearch options={options} value={selectedOption} onSelect={select}
          label="Find a group, backend, load balancer or link"
          helperText="Select a group or backend to search its clients in the details panel." />
        <Paper variant="outlined" sx={{ overflow: 'hidden' }}>
          <TopologyCanvas graph={graph} selection={selection} onSelect={select} viewKey={viewKey} />
        </Paper>
        <Typography variant="caption" color="text.secondary">
          Pan to move · Scroll to zoom · Select a node or directed arrow for details.
          Client-group arrows represent independent physical links sharing the LB limits.
        </Typography>
        {inspection.target && <InspectionPanel key={`${inspection.target.kind}/${inspection.target.id}`}
          inspection={inspection} topology={topology} connected={connected}
          running={simulation?.status === 'running' && connected}
          onInspect={onInspect} onRetry={onRetryInspection} />}
      </>}
    </Stack>
  );
}
