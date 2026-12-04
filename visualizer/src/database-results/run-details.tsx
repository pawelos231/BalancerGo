import { useCallback, useState } from 'react';
import {
  Accordion, AccordionDetails, AccordionSummary, Alert, Box, Card, CardContent,
  Chip, Link, Stack, Typography,
} from '@mui/material';
import ExpandMoreIcon from '@mui/icons-material/ExpandMore';
import { Link as RouterLink } from 'react-router';
import { count, date, nested, virtualSeconds } from './format';
import MetricChart from './metric-chart';
import MetricExplorer from './metric-explorer';
import { defaultQuery } from './queries';
import Percentiles from './Percentiles';
import ReportExports from './report-exports';
import type {
  DatabaseRun, MetricHistory, MetricQuery, PercentileQuery, PercentileSummary, SelectedReport,
} from './types';

export default function RunDetails({ run }: { run: DatabaseRun }) {
  const [explorerOpen, setExplorerOpen] = useState(false);
  const [percentilesOpen, setPercentilesOpen] = useState(false);
  const [documentsOpen, setDocumentsOpen] = useState(false);
  const [metrics, setMetrics] = useState<Record<string, SelectedReport['metricQueries'][number]>>({});
  const [percentiles, setPercentiles] = useState<Record<string, SelectedReport['percentileQueries'][number]>>({});
  const rememberMetric = useCallback((query: MetricQuery, result: MetricHistory) => {
    setMetrics(previous => ({ ...previous, [JSON.stringify(query)]: { query, result } }));
  }, []);
  const rememberPercentiles = useCallback((query: PercentileQuery, result: PercentileSummary) => {
    setPercentiles(previous => ({ ...previous, [JSON.stringify(query)]: { query, result } }));
  }, []);
  const report: SelectedReport = {
    reportVersion: 1, scope: 'selectedQueries', exportedAt: new Date().toISOString(), run,
    metricQueries: Object.values(metrics), percentileQueries: Object.values(percentiles),
  };
  const saving = ['writing', 'saving'].includes(run.persistenceStatus);
  const summary = run.summary;
  const recording = nested(run.historyManifest, 'recording');
  const droppedRecords = nested(recording, 'droppedRecords');
  const uncertainRecords = nested(recording, 'uncertainRecords');
  const cutoff = nested(recording, 'cutoff') === true;
  const cutoffAt = nested(recording, 'cutoffAtNanoseconds');
  const cutoffReason = nested(recording, 'cutoffReason');
  const cutoffLabel = cutoffReason === 'sampleLimit' ? 'record limit'
    : cutoffReason === 'payloadLimit' ? 'payload byte limit' : String(cutoffReason ?? 'budget limit');
  const skippedClientSlots = nested(run.historyManifest, 'sampling.skippedClientSlots');
  const multiplier = nested(run.historyManifest, 'sampling.finalIntervalMultiplier');
  const thinned = nonzero(skippedClientSlots) || (typeof multiplier === 'number' && multiplier > 1);
  const partial = cutoff || nonzero(droppedRecords) || nonzero(uncertainRecords);

  return (
    <Stack spacing={2}>
      <Box>
        <Typography variant="h5" component="h2">{run.scenarioName || run.runId}</Typography>
        <Stack direction="row" spacing={1} flexWrap="wrap" useFlexGap sx={{ my: 1 }}>
          <Chip size="small" label={run.executionStatus} />
          <Chip size="small" label={`Recording: ${run.persistenceStatus}`}
            color={run.persistenceStatus === 'success' ? 'success' : saving ? 'default' : 'warning'} />
          {(partial || thinned) && <Chip size="small" color="warning" label="Partial history" />}
        </Stack>
        <Typography variant="body2" color="text.secondary">
          {virtualSeconds(run.observedUntilNanoseconds)} observed · seed {run.seed}
          {' · '}{count(run.savedSamples)} saved records · {count(run.savedPayloadBytes)} payload bytes
        </Typography>
        <Typography variant="caption" color="text.secondary">
          {run.runId} · started {date(run.startedAt)} · saved {date(run.savedAt)}
        </Typography>
      </Box>

      {saving && <Alert severity="info">
        Recording is still saving. Final charts and percentiles load after finalization.
      </Alert>}
      {run.persistenceStatus === 'error' && (
        <Alert severity="error">Recording failed. Available database records may cover only part of this run.</Alert>
      )}
      {partial && (
        <Alert severity="warning">
          History is partial: {count(droppedRecords)} records dropped, {count(uncertainRecords)} records uncertain.
          {cutoff && ` Recording stopped at the ${cutoffLabel}`}
          {cutoff && typeof cutoffAt === 'string' && ` at ${virtualSeconds(cutoffAt)}`}
          {cutoff && '.'}
          {' '}Charts show recorded points and do not extend missing tails.
          Final summary counters remain independent of history gaps.
        </Alert>
      )}
      {thinned && <Alert severity="warning">
        Client history sampling was thinned: {count(skippedClientSlots)} client slots skipped.
        {typeof multiplier === 'number' && multiplier > 1
          ? ` The final sampling interval was ${multiplier} times the configured interval.` : ''}
        {' '}Available samples retain their actual timestamps.
      </Alert>}

      <Box sx={{ display: 'grid', gap: 1.5, gridTemplateColumns: { xs: '1fr', md: 'repeat(3, minmax(0, 1fr))' } }}>
        <SummaryTile label="Sources created" value={nested(summary, 'sources.created')}
          detail={`${count(nested(summary, 'sources.active'))} active sources`} />
        <SummaryTile label="Packets forwarded"
          value={nested(summary, 'simulation.performance.forwardedPackets')} />
        <SummaryTile label="Successful TCP transfers"
          value={nested(summary, 'simulation.transfers.succeeded')}
          detail={`${count(nested(summary, 'simulation.transfers.failed'))} failed`} />
      </Box>
      <Box sx={{ display: 'grid', gap: 1.5, gridTemplateColumns: { xs: '1fr', sm: 'repeat(2, minmax(0, 1fr))' } }}>
        <DropTile label="Network packet drops" dropped={nested(summary, 'network.droppedPackets')}
          offered={nested(summary, 'network.offeredPackets')} />
        <DropTile label="CPU packet drops" dropped={nested(summary, 'cpu.droppedPackets')}
          offered={nested(summary, 'cpu.offeredPackets')} />
      </Box>
      <Typography variant="caption" color="text.secondary">
        CPU and network drops count attempts at their respective resources; their percentages are separate.
        Sources include SYN-only traffic; successful transfers count ordinary TCP payload transfers.
      </Typography>

      {!saving && (
        <Box sx={{ display: 'grid', gap: 2, gridTemplateColumns: { xs: '1fr', lg: 'repeat(2, minmax(0, 1fr))' } }}>
          <MetricChart runId={run.runId} title="Load balancer TX rate"
            query={defaultQuery('txBytes', 'rate')} onLoaded={rememberMetric} />
          <MetricChart runId={run.runId} title="Load balancer network drops (%)"
            query={defaultQuery('networkDropPercent')} onLoaded={rememberMetric} />
          <MetricChart runId={run.runId} title="Load balancer CPU drops (%)"
            query={defaultQuery('cpuDropPercent')} onLoaded={rememberMetric} />
          <MetricChart runId={run.runId} title="Active clients"
            query={defaultQuery('activeClients')} onLoaded={rememberMetric} />
        </Box>
      )}

      <Accordion expanded={explorerOpen} onChange={(_, open) => setExplorerOpen(open)} disableGutters>
        <AccordionSummary expandIcon={<ExpandMoreIcon />}>
          <Typography>Explore a metric or endpoint</Typography>
        </AccordionSummary>
        <AccordionDetails>
          {explorerOpen && (saving ? <Typography>Available after recording finishes saving.</Typography>
            : <MetricExplorer runId={run.runId} onLoaded={rememberMetric} />)}
        </AccordionDetails>
      </Accordion>
      <Accordion expanded={percentilesOpen} onChange={(_, open) => setPercentilesOpen(open)} disableGutters>
        <AccordionSummary expandIcon={<ExpandMoreIcon />}>
          <Typography>Transfer phase p95 / p99</Typography>
        </AccordionSummary>
        <AccordionDetails>
          {percentilesOpen && (run.persistenceStatus === 'success'
            ? <Percentiles runId={run.runId} onLoaded={rememberPercentiles} />
            : <Typography>Percentiles become available after successful recording finalization.</Typography>)}
        </AccordionDetails>
      </Accordion>
      <Accordion expanded={documentsOpen} onChange={(_, open) => setDocumentsOpen(open)} disableGutters>
        <AccordionSummary expandIcon={<ExpandMoreIcon />}>
          <Typography>Configuration, summary and coverage</Typography>
        </AccordionSummary>
        <AccordionDetails>
          {documentsOpen && <Stack spacing={2}>
            {[
              ['Scenario configuration', run.scenarioConfig], ['Sampler configuration', run.metricsConfig],
              ['Execution context', run.executionContext], ['Final summary', run.summary],
              ['History coverage manifest', run.historyManifest],
            ].map(([label, value]) => (
              <Box key={String(label)}>
                <Typography variant="subtitle2">{String(label)}</Typography>
                <Box component="pre" sx={{ m: 0, p: 1.5, overflow: 'auto', maxHeight: 360, fontSize: 12 }}>
                  {JSON.stringify(value, null, 2)}
                </Box>
              </Box>
            ))}
          </Stack>}
        </AccordionDetails>
      </Accordion>
      <ReportExports report={report} />
      <Link component={RouterLink} to="/docs/metrics">Recording, coverage and metric definitions</Link>
    </Stack>
  );
}

function SummaryTile({ label, value, detail }: { label: string; value: unknown; detail?: string }) {
  return (
    <Card variant="outlined">
      <CardContent>
        <Typography variant="body2" color="text.secondary">{label}</Typography>
        <Typography variant="h5" sx={{ overflowWrap: 'anywhere' }}>{count(value)}</Typography>
        {detail && <Typography variant="caption" color="text.secondary">{detail}</Typography>}
      </CardContent>
    </Card>
  );
}

function DropTile({ label, dropped, offered }: { label: string; dropped: unknown; offered: unknown }) {
  let ratio = 'NO DATA';
  const droppedText = typeof dropped === 'number' && Number.isSafeInteger(dropped) ? String(dropped) : dropped;
  const offeredText = typeof offered === 'number' && Number.isSafeInteger(offered) ? String(offered) : offered;
  if (typeof droppedText === 'string' && /^\d+$/.test(droppedText)
    && typeof offeredText === 'string' && /^\d+$/.test(offeredText) && BigInt(offeredText) > 0n) {
    const hundredths = (BigInt(droppedText) * 10_000n + BigInt(offeredText) / 2n) / BigInt(offeredText);
    ratio = `${hundredths / 100n}.${(hundredths % 100n).toString().padStart(2, '0')}%`;
  }
  return <SummaryTile label={label} value={dropped} detail={`${ratio} · ${count(offered)} offered attempts`} />;
}

function nonzero(value: unknown): boolean {
  return typeof value === 'string' && /^\d+$/.test(value) && BigInt(value) > 0n;
}
