import {
  Accordion, AccordionDetails, AccordionSummary, Alert, Box, Button, Card, CardContent,
  CardHeader, Chip, Link, MenuItem, Stack, Table, TableBody, TableCell, TableContainer,
  TableHead, TableRow, TextField, Typography,
} from '@mui/material';
import ExpandMoreIcon from '@mui/icons-material/ExpandMore';
import { useMemo, useState } from 'react';
import { Link as RouterLink } from 'react-router';
import {
  defaultMetricsConfig, estimateMetricsHistory, fieldsForScope, getMetricsConfig,
  METRIC_FIELDS, parseMetricsConfig, setMetricsConfig, validateMetricsConfig,
} from '../metrics/config';
import type { MetricField, MetricsScope } from '../metrics/config';
import type { Scenario } from '../scenarios/types';

interface MetricsConfigurationProps {
  scenario: Scenario | null;
  disabled?: boolean;
}

const scopeNames: Record<MetricsScope, string> = {
  loadBalancer: 'Load balancer',
  backends: 'Backends',
  clients: 'Clients',
};

export default function MetricsConfiguration({ scenario, disabled = false }: MetricsConfigurationProps) {
  const [applied, setApplied] = useState(getMetricsConfig);
  const [document, setDocument] = useState(() => JSON.stringify(getMetricsConfig(), null, 2));
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [example, setExample] = useState('');
  const appliedDocument = useMemo(() => JSON.stringify(applied, null, 2), [applied]);
  const dirty = document !== appliedDocument;
  const preview = useMemo(() => {
    try {
      return parseMetricsConfig(document, scenario);
    } catch {
      return null;
    }
  }, [document, scenario]);
  const appliedScenarioError = useMemo(() => {
    try {
      validateMetricsConfig(applied, scenario);
      return null;
    } catch (failure) {
      return message(failure);
    }
  }, [applied, scenario]);
  const estimate = useMemo(() => estimateMetricsHistory(
    preview ?? applied,
    preview || !appliedScenarioError ? scenario : null,
  ), [preview, applied, appliedScenarioError, scenario]);

  function changeDocument(value: string) {
    setDocument(value);
    setError(null);
    setNotice(null);
  }

  function apply() {
    try {
      const value: unknown = JSON.parse(document);
      const checked = setMetricsConfig(value, scenario);
      setApplied(checked);
      setDocument(JSON.stringify(checked, null, 2));
      setError(null);
      setNotice('Applied sampler configuration for the next run.');
    } catch (failure) {
      setNotice(null);
      setError(message(failure));
    }
  }

  function loadExample(name: string) {
    const config = defaultMetricsConfig();
    if (name === 'clients') {
      config.history.clients = {
        everyVirtualSeconds: 1,
        fields: fieldsForScope('clients'),
        select: { all: true },
      };
      config.history.loadBalancer!.fields.push(
        'cpuQueueWaitNanoseconds', 'networkQueueWaitNanoseconds', 'egressBandwidthBlockedNanoseconds',
      );
      config.history.backends!.fields.push(
        'cpuQueueWaitNanoseconds', 'networkQueueWaitNanoseconds',
        'baseWeight', 'proposedWeight', 'appliedWeight',
      );
    } else if (name === 'none') {
      config.history = {};
    }
    setExample(name);
    changeDocument(JSON.stringify(config, null, 2));
  }

  return (
    <Card variant="outlined">
      <CardHeader title="Metrics sampler configuration" subheader="Choose the history recorded with the next run." />
      <CardContent>
        <Stack spacing={2} sx={{ minWidth: 0 }}>
          <Typography variant="body2" color="text.secondary">
            This JSON configures recording separately from the scenario. Apply it before Start.
            Intervals use virtual seconds; data limits use records and MiB (1 MiB = 1,048,576 bytes).
            Omitted history sections are disabled. Transfer measurements share the same limits.
          </Typography>
          <TextField
            select label="Sampler example" value={example}
            onChange={event => loadExample(event.target.value)} disabled={disabled}
            helperText="Loading an example changes the draft. Apply it to use it for the next run."
            sx={{ maxWidth: 440 }}
          >
            <MenuItem value="" disabled>Choose an example</MenuItem>
            <MenuItem value="default">Default: load balancer and backends</MenuItem>
            <MenuItem value="clients">Include client and bottleneck diagnostics</MenuItem>
            <MenuItem value="none">Disable endpoint history</MenuItem>
          </TextField>
          <Chip
            label={dirty ? 'Unapplied sampler edits' : 'Applied sampler configuration'}
            color={dirty ? 'warning' : 'default'} size="small" sx={{ alignSelf: 'flex-start' }}
          />
          <TextField
            label="Metrics sampler JSON document" value={document}
            onChange={event => changeDocument(event.target.value)}
            disabled={disabled} error={error !== null} multiline fullWidth minRows={12} maxRows={24}
            slotProps={{
              htmlInput: { spellCheck: false, wrap: 'off' },
              input: { sx: { fontFamily: 'monospace', fontSize: 13 } },
            }}
            helperText="Only applied, validated sampler settings are used for a run. This browser saves the editor preference."
          />
          <Stack direction="row" spacing={1} flexWrap="wrap" useFlexGap>
            <Button variant="contained" disabled={disabled || !dirty} onClick={apply}>Apply sampler configuration</Button>
            <Button variant="outlined" disabled={disabled || !dirty} onClick={() => changeDocument(appliedDocument)}>
              Discard sampler edits
            </Button>
          </Stack>
          {error && <Alert severity="error">{error}</Alert>}
          {notice && <Alert severity="success">{notice}</Alert>}
          {appliedScenarioError && (
            <Alert severity="warning">
              The applied sampler selection does not match this scenario. Apply a matching selection before Start.
              {' '}{appliedScenarioError}
            </Alert>
          )}

          <Box>
            <Typography variant="subtitle1">Estimated recording size</Typography>
            <Typography variant="body2" color="text.secondary" sx={{ mb: 1 }}>
              {preview ? 'Updates from the valid JSON draft.' : 'Showing the last applied configuration while the draft is invalid.'}
              {' '}Totals are conservative estimates before budgets and sampling gaps.
            </Typography>
            {estimate.sections.length > 0 ? (
              <TableContainer>
                <Table size="small" aria-label="Sampler record size estimates" sx={{ minWidth: 620 }}>
                  <TableHead>
                    <TableRow>
                      <TableCell>Scope / interval</TableCell>
                      <TableCell>One endpoint record</TableCell>
                      <TableCell>Endpoints</TableCell>
                      <TableCell>One sampling round</TableCell>
                      <TableCell>Total records</TableCell>
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {estimate.sections.map(section => (
                      <TableRow key={section.scope}>
                        <TableCell>{scopeNames[section.scope]} / {section.everyVirtualSeconds} s</TableCell>
                        <TableCell>~{formatBytes(section.bytesPerEndpointRecord)}</TableCell>
                        <TableCell>{formatCount(section.endpointCount)}</TableCell>
                        <TableCell>
                          {section.bytesPerSamplingRound === null
                            ? 'Apply a scenario'
                            : `~${formatBytes(section.bytesPerSamplingRound)}`}
                        </TableCell>
                        <TableCell>{formatCount(section.totalRecords)}</TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </TableContainer>
            ) : <Typography variant="body2">Endpoint history is disabled.</Typography>}
            {estimate.totalRecords === null ? (
              <Typography variant="body2" sx={{ mt: 1 }}>Apply a scenario to estimate endpoint counts and total data.</Typography>
            ) : (
              <Typography variant="body2" sx={{ mt: 1 }}>
                Up to {formatCount(estimate.totalRecords)} records / ~{formatBytes(estimate.totalPayloadBytes!)} total,
                including up to {formatCount(estimate.transferRecords)} transfer records
                (~{formatBytes(estimate.bytesPerTransferRecord)} each).
                {' '}Budget: {appliedBudget(preview ?? applied)}.
              </Typography>
            )}
            <Typography variant="caption" color="text.secondary" component="p" sx={{ mt: 1 }}>
              Assumes uncompressed UTF-8 JSON with the complete record envelope, escaped IDs and selected fields,
              up to 20 decimal digits per integer, and all optional completed transfer phases. No database, index
              or compression overhead is included. Counts use every backend ID and maximum birth budget per
              group across the timeline, present for the full duration, plus two lifecycle samples per selected
              client and one transfer record per TCP client. SYN-only clients do not add transfer records.
              Actual lifetimes, early completion and sampling gaps reduce the amount recorded. Sampling rounds
              have separate intervals and do not imply one combined database batch.
            </Typography>
          </Box>
          {(estimate.exceedsSampleLimit || estimate.exceedsPayloadLimit) && (
            <Alert severity="warning">
              This estimate exceeds the {[
                estimate.exceedsSampleLimit && 'record limit', estimate.exceedsPayloadLimit && 'payload byte limit',
              ].filter(Boolean).join(' and ')}. Recording can end before the simulation finishes.
              Increase intervals, narrow endpoint selections or select fewer fields to reduce the estimate.
            </Alert>
          )}

          <Accordion disableGutters variant="outlined">
            <AccordionSummary expandIcon={<ExpandMoreIcon />}>
              <Typography>Sampler JSON reference and field catalogue</Typography>
            </AccordionSummary>
            <AccordionDetails>
              <Stack spacing={1.5}>
                <Typography variant="body2">
                  Keep <code>metricsConfigVersion: 1</code>. Limits must be positive integers.
                  Each enabled section needs a positive <code>everyVirtualSeconds</code> (at least 1 ns)
                  and a nonempty <code>fields</code> list. Unknown fields, duplicates and fields outside
                  their endpoint scope are rejected. The internal recording buffer is managed by the backend.
                </Typography>
                <Typography variant="body2">
                  Backends and clients may omit <code>select</code> to include all endpoints, or use exactly
                  one of <code>{'{ "all": true }'}</code>, <code>{'{ "ids": ["backend-1"] }'}</code>,
                  or, for clients, <code>{'{ "groups": ["clients"] }'}</code>. Client IDs follow
                  {' '}<code>client/&lt;group&gt;/&lt;zero-based index&gt;</code>. Selections may refer to any
                  state in the scenario timeline. The load balancer section has no <code>select</code>.
                </Typography>
                <Typography variant="body2">
                  Counters accumulate over virtual time. Rates need differences between real recorded timestamps.
                  Drop percentages require the matching <code>droppedPacketsCPU</code>/<code>offeredPacketsCPU</code>
                  {' '}or <code>droppedPacketsNetwork</code>/<code>offeredPacketsNetwork</code> pair for the same
                  resource; CPU and network percentages are separate. Unselected or missing values mean
                  {' '}<code>NO DATA</code>, never zero. Wait times may overlap and are not additive causes.
                </Typography>
                <TableContainer>
                  <Table size="small" aria-label="Sampler metric field catalogue" sx={{ minWidth: 640 }}>
                    <TableHead>
                      <TableRow>
                        <TableCell>Field / meaning</TableCell>
                        <TableCell>Unit / kind</TableCell>
                        <TableCell>Available for</TableCell>
                      </TableRow>
                    </TableHead>
                    <TableBody>
                      {(Object.keys(METRIC_FIELDS) as MetricField[]).map(field => {
                        const definition = METRIC_FIELDS[field];
                        return (
                          <TableRow key={field}>
                            <TableCell>
                              <code>{field}</code>
                              <Typography variant="caption" component="p">
                                {definition.description}
                              </Typography>
                            </TableCell>
                            <TableCell>{definition.unit} / {definition.kind}</TableCell>
                            <TableCell>{definition.scopes.map(scope => scopeNames[scope]).join(', ')}</TableCell>
                          </TableRow>
                        );
                      })}
                    </TableBody>
                  </Table>
                </TableContainer>
                <Link component={RouterLink} to="/docs/metrics">Metrics documentation</Link>
              </Stack>
            </AccordionDetails>
          </Accordion>
        </Stack>
      </CardContent>
    </Card>
  );
}

function message(failure: unknown): string {
  return failure instanceof Error ? failure.message : 'Invalid metrics configuration.';
}

function formatCount(value: bigint | null): string {
  return value === null ? 'Apply a scenario' : value.toLocaleString('en-US');
}

function formatBytes(value: number | bigint): string {
  const bytes = Number(value);
  if (bytes < 1024) return `${bytes.toLocaleString('en-US')} B`;

  const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB', 'PiB', 'EiB'];
  const power = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), 6);
  const amount = (bytes / 1024 ** power).toLocaleString('en-US', { maximumFractionDigits: 2 });
  return `${amount} ${units[power]}`;
}

function appliedBudget(config: ReturnType<typeof getMetricsConfig>): string {
  const records = config.limits.maxHistorySamples.toLocaleString('en-US');
  const payloadMiB = config.limits.maxHistoryPayloadMiB.toLocaleString('en-US');
  return `${records} records / ${payloadMiB} MiB`;
}
