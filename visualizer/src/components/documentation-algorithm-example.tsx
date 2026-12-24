import {
  Accordion, AccordionDetails, AccordionSummary, Box, Stack, Table, TableBody,
  TableCell, TableContainer, TableHead, TableRow, Typography,
} from '@mui/material';
import ExpandMoreIcon from '@mui/icons-material/ExpandMore';
import { useEffect, useMemo } from 'react';
import {
  algorithmExample, algorithmExampleGraph, algorithmLinkRows,
} from '../docs/algorithm-examples';
import type { AlgorithmExamplePage, AlgorithmExampleVariant } from '../docs/algorithm-examples';
import TopologyCanvas from '../topology/topology-canvas';
import { formatBandwidth, formatBytes, formatNumber } from '../topology/format';
import { formatRoutingWeight } from '../topology/capacity-format';
import DocumentationExample from './documentation-example';

const ignoreSelection = () => {};

interface DocumentationAlgorithmExampleProps {
  page: AlgorithmExamplePage;
  variant?: AlgorithmExampleVariant;
  onReady: () => void;
}

// Display one saved experiment, with no Start button or dependency on a running backend.
export default function DocumentationAlgorithmExample({
  page, variant = 'basic', onReady,
}: DocumentationAlgorithmExampleProps) {
  const example = useMemo(() => algorithmExample(page, variant), [page, variant]);
  const graph = useMemo(() => algorithmExampleGraph(example), [example]);
  const rows = useMemo(() => algorithmLinkRows(example), [example]);
  const measurement = example.measurement;

  useEffect(() => onReady(), [onReady]);

  return (
    <Stack spacing={2} sx={{ my: 2 }}>
      <Typography variant="body2">
        Simulator-verified run: {example.clientCount} clients send {formatBytes(example.payloadBytesPerClient)} each.
        {' '}Duration: {measurement.windowSeconds} virtual second · Seed: {example.seed}.
      </Typography>
      <Typography variant="body2" color="text.secondary">
        These saved measurements used a 200 ms minimum RTO. The current example configuration
        {' '}uses the 1 s default; the measurements have not been rerun with that setting.
      </Typography>
      <Box sx={{ border: 1, borderColor: 'divider', borderRadius: 2, overflow: 'hidden' }}>
        <TopologyCanvas
          graph={graph} mode="planned" staticView
          staticHeight={variant === 'capacity' ? 1100 : undefined}
          selection={null} onSelect={ignoreSelection} viewKey={`documentation:${page}:${variant}`}
        />
      </Box>
      <Typography variant="caption" color="text.secondary">
        Each endpoint link allows {formatBandwidth(measurement.network.endpointBandwidthBitsPerSecond)}.
        {' '}The LB shares {formatBandwidth(measurement.network.sharedBandwidthBitsPerSecond)} on ingress
        {' '}and the same budget on egress. Cards show assigned clients and received payload; arrows show limits.
        {' '}The client bundle represents {example.clientCount} independent links in each direction.
      </Typography>
      {example.weightPolicy === 'auto' && (
        <Stack spacing={1}>
          <Typography variant="body2">
            No backend declares a weight. Fast links leave CPU as the capacity limit;
            the policy divides each capacity estimate by the largest one.
            These estimates are not measured throughput.
          </Typography>
          <TableContainer>
            <Table size="small" aria-label="CPU resources and automatically applied weights">
              <TableHead>
                <TableRow>
                  <TableCell>Backend</TableCell>
                  <TableCell>CPU</TableCell>
                  <TableCell align="right">Estimated capacity</TableCell>
                  <TableCell align="right">Applied weight</TableCell>
                  <TableCell align="right">Connections</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {example.backends.map(backend => (
                  <TableRow key={backend.id}>
                    <TableCell component="th" scope="row">{backend.name}</TableCell>
                    <TableCell>
                      {backend.cpuCores} {backend.cpuCores === 1 ? 'core' : 'cores'}
                      {' · '}{formatNumber(Number(backend.cpuPacketTimeNanoseconds) / 1000)} µs / packet
                    </TableCell>
                    <TableCell align="right">
                      {formatNumber(Number(backend.estimatedSegmentsPerSecond), 0)} segments/s
                    </TableCell>
                    <TableCell align="right">{formatRoutingWeight(Number(backend.effectiveWeight))}</TableCell>
                    <TableCell align="right">{backend.assignedClients}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
        </Stack>
      )}
      <TableContainer>
        <Table size="small" aria-label="Verified traffic on each link">
          <TableHead>
            <TableRow>
              <TableCell>Path</TableCell>
              <TableCell align="right">Connections</TableCell>
              <TableCell align="right">Payload</TableCell>
              <TableCell align="right">All bytes</TableCell>
              <TableCell>Why</TableCell>
            </TableRow>
          </TableHead>
          <TableBody>
            {rows.map(row => (
              <TableRow key={row.path}>
                <TableCell component="th" scope="row">{row.path}</TableCell>
                <TableCell align="right">{row.connections}</TableCell>
                <TableCell align="right">{formatBytes(row.payloadBytes)}</TableCell>
                <TableCell align="right">{formatBytes(row.wireBytes)}</TableCell>
                <TableCell>{row.reason}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </TableContainer>
      <Typography variant="body2" color="text.secondary">
        Totals over {measurement.windowSeconds} virtual second.
        {' '}“All bytes” includes payload, TCP/IP headers and connection control.
        {' '}The shared LB ingress carried {formatBytes(example.wireBytes.sharedIngressTotal)};
        {' '}egress forwarded {formatBytes(example.wireBytes.sharedEgressTotal)}. All transfers completed without packet loss or retransmissions.
      </Typography>
      <Accordion disableGutters variant="outlined">
        <AccordionSummary expandIcon={<ExpandMoreIcon />}>
          <Typography variant="body2">Example configuration</Typography>
        </AccordionSummary>
        <AccordionDetails>
          <DocumentationExample source={example.source} fieldsOnly={false} />
        </AccordionDetails>
      </Accordion>
    </Stack>
  );
}
