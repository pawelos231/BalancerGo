import {
  Accordion, AccordionDetails, AccordionSummary, Box, Stack, Table, TableBody,
  TableCell, TableContainer, TableHead, TableRow, Typography,
} from '@mui/material';
import ExpandMoreIcon from '@mui/icons-material/ExpandMore';
import { useEffect, useMemo } from 'react';
import {
  algorithmExample, algorithmExampleGraph, algorithmExampleMeasurement, algorithmLinkRows,
} from '../docs/algorithmExamples';
import type { AlgorithmExamplePage } from '../docs/algorithmExamples';
import TopologyCanvas from '../topology/TopologyCanvas';
import { formatBandwidth, formatBytes } from '../topology/format';
import DocumentationExample from './DocumentationExample';

const ignoreSelection = () => {};

interface DocumentationAlgorithmExampleProps {
  page: AlgorithmExamplePage;
  onReady: () => void;
}

// Display one saved experiment, with no Start button or dependency on a running backend.
export default function DocumentationAlgorithmExample({ page, onReady }: DocumentationAlgorithmExampleProps) {
  const example = useMemo(() => algorithmExample(page), [page]);
  const graph = useMemo(() => algorithmExampleGraph(example), [example]);
  const rows = useMemo(() => algorithmLinkRows(example), [example]);

  useEffect(() => onReady(), [onReady]);

  return (
    <Stack spacing={2} sx={{ my: 2 }}>
      <Typography variant="body2">
        Simulator-verified run: {example.clientCount} clients send {formatBytes(example.payloadBytesPerClient)} each.
        {' '}Duration: {algorithmExampleMeasurement.windowSeconds} virtual second · Seed: {example.seed}.
      </Typography>
      <Box sx={{ border: 1, borderColor: 'divider', borderRadius: 2, overflow: 'hidden' }}>
        <TopologyCanvas
          graph={graph} mode="planned" staticView
          selection={null} onSelect={ignoreSelection} viewKey={`documentation:${page}`}
        />
      </Box>
      <Typography variant="caption" color="text.secondary">
        Each endpoint link allows {formatBandwidth(algorithmExampleMeasurement.network.endpointBandwidthBitsPerSecond)}.
        {' '}The LB shares {formatBandwidth(algorithmExampleMeasurement.network.sharedBandwidthBitsPerSecond)} on ingress
        {' '}and the same budget on egress. Cards show assigned clients and received payload; arrows show limits.
        {' '}The client bundle represents {example.clientCount} independent links in each direction.
      </Typography>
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
        Totals over {algorithmExampleMeasurement.windowSeconds} virtual second.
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
