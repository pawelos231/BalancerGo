import { useState } from 'react';
import {
  Accordion, AccordionDetails, AccordionSummary, Alert, Box, Stack, Table,
  TableBody, TableCell, TableContainer, TableHead, TablePagination, TableRow, Typography,
} from '@mui/material';
import ExpandMoreIcon from '@mui/icons-material/ExpandMore';
import type { ControlPlaneHistory, ControlPlaneView, ControlProbeDetails } from '../telemetry/control-plane';
import { controlCounter, controlNumber, controlReason, controlSource, controlTime } from './control-plane-presentation';

function History({ history }: { history: ControlPlaneHistory }) {
  const [page, setPage] = useState(0);
  const rows = [...history.records].reverse();
  const currentPage = Math.min(page, Math.max(0, Math.ceil(rows.length / 10) - 1));
  const visibleRows = rows.slice(currentPage * 10, currentPage * 10 + 10);
  return (
    <Stack spacing={1.5}>
      <Typography variant="body2" color="text.secondary">
        Latest {rows.length} retained records, newest first. Capacity {history.capacity}.
        {' '}Older records replaced across the run: {controlCounter(history.droppedRecordCount)}.
        {' '}Unchanged decisions do not add rows.
      </Typography>
      {rows.length === 0 ? <Typography variant="body2">No retained records for this selection.</Typography> : <>
        <TableContainer>
          <Table size="small" aria-label="Control plane decision history" sx={{ minWidth: 700 }}>
            <TableHead><TableRow>
              <TableCell>Virtual time</TableCell>
              <TableCell>Backend</TableCell>
              <TableCell>Decision and source</TableCell>
              <TableCell>Base → proposed → applied</TableCell>
            </TableRow></TableHead>
            <TableBody>{visibleRows.map(record => <TableRow key={record.sequence}>
              <TableCell sx={{ verticalAlign: 'top' }}>
                {controlTime(record.virtualTimeSeconds)}
                <Typography variant="caption" display="block">Record {record.sequence}</Typography>
              </TableCell>
              <TableCell sx={{ verticalAlign: 'top', overflowWrap: 'anywhere' }}>
                {record.backendId ?? 'Controller'}
                {record.nodeLifetime !== undefined && <Typography variant="caption" display="block">
                  Lifetime {record.nodeLifetime} · base revision {record.baseRevision}
                </Typography>}
              </TableCell>
              <TableCell sx={{ verticalAlign: 'top' }}>
                <Typography variant="body2" title={record.reason}>{controlReason(record.reason)}</Typography>
                <Typography variant="caption" display="block">{controlSource(record.source)}</Typography>
                <Typography variant="caption" color="text.secondary">
                  {record.policy} · configuration {record.configurationRevision}
                </Typography>
              </TableCell>
              <TableCell sx={{ verticalAlign: 'top', fontVariantNumeric: 'tabular-nums' }}>
                {record.weights
                  ? [record.weights.base, record.weights.proposed, record.weights.applied].map(controlNumber).join(' → ')
                  : 'Not backend-specific'}
              </TableCell>
            </TableRow>)}</TableBody>
          </Table>
        </TableContainer>
        <TablePagination component="div" count={rows.length} page={currentPage} rowsPerPage={10}
          rowsPerPageOptions={[10]} onPageChange={(_, next) => setPage(next)} />
      </>}
    </Stack>
  );
}

function ProbeDetails({ label, probe }: { label: string; probe: ControlProbeDetails }) {
  return <Typography variant="body2">
    {label}: {probe.hasResult
      ? `${probe.lastResultSucceeded ? 'reply' : 'timeout'} · ${probe.fresh ? 'fresh' : 'stale'}`
      : 'no delivered result'}.
    {' '}Replies {controlCounter(probe.replyCount)} / timeouts {controlCounter(probe.timeoutCount)}.
    {probe.lastResponseTimeSeconds !== undefined
      && ` Last RTT ${controlNumber(probe.lastResponseTimeSeconds * 1_000)} ms.`}
    {probe.ageSeconds !== undefined && ` Result age ${controlTime(probe.ageSeconds)}.`}
  </Typography>;
}

// The same compact view serves terminal Results and an on-demand resource inspection.
export default function ControlPlaneDetails({ diagnostics }: { diagnostics?: ControlPlaneView }) {
  const [historyOpen, setHistoryOpen] = useState(false);
  if (!diagnostics) return <Typography variant="body2">Controller diagnostics were not recorded.</Typography>;
  const { summary, history, backend } = diagnostics;
  const facts = [
    ['Completed decisions', controlCounter(summary.completedDecisions)],
    ['Decisions changing weights', controlCounter(summary.changedDecisions)],
    ['Rejected proposal batches', controlCounter(summary.rejectedBatches)],
    ['CPU admission drops', controlCounter(summary.cpuAdmissionDrops)],
    ['Observed health transitions', controlCounter(summary.healthTransitions)],
    ['Drain transitions', controlCounter(summary.drainTransitions)],
  ];
  const reportFacts = backend ? ([
    ['CPU utilization', backend.report.cpuUtilization],
    ['CPU queue average', backend.report.cpuQueueOccupancy],
    ['Return queue at measurement', backend.report.returnQueueOccupancy],
    ['CPU queue rejection', backend.report.cpuQueueRejectionFraction],
    ['Return queue rejection', backend.report.returnQueueRejectionFraction],
  ] as const).flatMap(([label, value]) => value === undefined
    ? [] : [`${label} ${controlNumber(value * 100)}%`]) : [];
  return (
    <Stack spacing={2}>
      <Typography variant="body2">
        Policy: <strong>{summary.policy}</strong> · {summary.decisionClock} decision clock.
        {' '}Decision interval: {summary.decisionIntervalSeconds === 0
          ? 'Fresh observations' : controlTime(summary.decisionIntervalSeconds)};
        {' '}measurement interval: {controlTime(summary.reportIntervalSeconds)};
        {' '}freshness window: {controlTime(summary.freshnessWindowSeconds)}.
      </Typography>
      <Box component="dl" sx={{
        display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(170px, 1fr))', gap: 1.5, m: 0,
      }}>
        {facts.map(([label, value]) => <Box key={label}>
          <Typography component="dt" variant="caption" color="text.secondary">{label}</Typography>
          <Typography component="dd" sx={{ m: 0 }}>{value}</Typography>
        </Box>)}
      </Box>
      <Typography variant="caption" color="text.secondary">
        Last read: {controlTime(summary.lastReadAtSeconds)} · last application: {controlTime(summary.lastApplyAtSeconds)}.
        {' '}Summary counters cover the run, including when inspecting one backend.
      </Typography>
      {backend && <Stack spacing={0.5}>
        <Typography variant="body2">
          {backend.backendId} · lifetime {backend.nodeLifetime} · base revision {backend.baseRevision}
          {' · '}observed {backend.observedHealthy ? 'healthy' : 'unhealthy'}{backend.draining ? ' · draining' : ''}.
          {' '}Base {controlNumber(backend.weights.base)} → proposed {controlNumber(backend.weights.proposed)}
          {' → '}applied {controlNumber(backend.weights.applied)}.
        </Typography>
        <ProbeDetails label="Health probe" probe={backend.probe} />
        {backend.latencyProbe && <ProbeDetails label="Latency probe" probe={backend.latencyProbe} />}
        <Typography variant="body2">
          Resource report: {backend.report.hasReport
            ? `${backend.report.fresh ? 'fresh' : 'stale'} · sequence ${backend.report.sequence}` : 'not delivered'}.
          {backend.report.loadPressure !== undefined
            && ` Pressure ${controlNumber(backend.report.loadPressure * 100)}%.`}
          {backend.report.ageSeconds !== undefined && ` Measurement age ${controlTime(backend.report.ageSeconds)}.`}
        </Typography>
        {reportFacts.length > 0 && <Typography variant="caption" color="text.secondary">
          {reportFacts.join(' · ')}
        </Typography>}
      </Stack>}
      {!history ? <Alert severity="info">Terminal controller history is unavailable in this saved observation.</Alert> :
        <Accordion disableGutters variant="outlined" expanded={historyOpen}
          onChange={(_, expanded) => setHistoryOpen(expanded)} sx={{ '&:before': { display: 'none' } }}>
          <AccordionSummary expandIcon={<ExpandMoreIcon />}>
            <Typography component="h4">Decision history · {history.records.length} records</Typography>
          </AccordionSummary>
          <AccordionDetails>{historyOpen && <History history={history} />}</AccordionDetails>
        </Accordion>}
    </Stack>
  );
}
