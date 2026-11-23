#!/usr/bin/env node
// Model behavior comparison. Build the existing simulator separately; keep its full reports.
import { spawn } from 'node:child_process';
import { createHash } from 'node:crypto';
import {
  closeSync,
  existsSync,
  mkdirSync,
  openSync,
  readFileSync,
  writeFileSync,
} from 'node:fs';
import { dirname, isAbsolute, relative, resolve, sep } from 'node:path';
import { fileURLToPath } from 'node:url';
import { isDeepStrictEqual } from 'node:util';

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const cases = [
  {
    id: 'routing-weighted-backends',
    path: 'examples/comparisons/routing-weighted-backends.json',
  },
  {
    id: 'routing-capacity-backends',
    path: 'examples/comparisons/routing-capacity-backends.json',
  },
  {
    id: 'routing-weight-transition',
    path: 'examples/comparisons/routing-weight-transition.json',
  },
  {
    id: 'lvs-gridftp-burst-scaleout',
    path: 'examples/reference/lvs-gridftp-burst-scaleout.json',
  },
  {
    id: 'ipvs-rolling-update',
    path: 'examples/reference/ipvs-rolling-update.json',
  },
  {
    id: 'knapsacklb-noisy-neighbor',
    path: 'examples/reference/knapsacklb-noisy-neighbor.json',
  },
];
const defaultCases = cases.slice(0, 3).map(({ id }) => id);

// Keep these algorithm IDs in sync with World.newRoutingAlgorithm in world.go.
const algorithms = [
  'roundRobin',
  'random',
  'weightedRoundRobin',
  'leastConnections',
  'weightedLeastConnections',
  'powerOfTwoChoices',
  'sourceHashing',
  'flowHashing',
  'consistentHashing',
  'maglev',
  'shortestExpectedDelay',
  'neverQueue',
];

const help = `Usage: node scripts/compare-routing.mjs --simulator <executable> --output <new directory>
       [--seeds 2333,2334,2335] [--cases <id,id,...|all>]

Runs selected canonical scenarios with all twelve routing algorithms.
Default cases: ${defaultCases.join(', ')}.
Additional cases: ${cases.slice(3).map(({ id }) => id).join(', ')}.
--cases all selects all ${cases.length} registered cases; --cases id,id selects only those IDs in that order.
Paths are relative to the repository root. Output must not already exist.
Seeds are signed decimal int64 values, kept in order (including duplicates).
Writes summary.json, runs.csv, backends.csv, inputs/, runs/ and logs/.
Rates use configured virtual duration; wall time is not a comparison metric.
Three default seeds provide descriptive observations, not confidence intervals.`;

const json = path => JSON.parse(readFileSync(path, 'utf8'));
const sha = bytes => createHash('sha256').update(bytes).digest('hex');
const save = (path, data) => writeFileSync(path, `${JSON.stringify(data, null, 2)}\n`);

function options(args) {
  const parsed = {
    seeds: '2333,2334,2335',
    cases: defaultCases.join(','),
  };

  for (let i = 0; i < args.length; i++) {
    if (args[i] === '--help' || args[i] === '-h') {
      return null;
    }

    const key = args[i].slice(2);
    const knownOption = ['simulator', 'output', 'seeds', 'cases'].includes(key);
    if (!knownOption || !args[i].startsWith('--') || !args[i + 1]) {
      throw new Error(`Unknown option or missing value: ${args[i]}. Use --help.`);
    }

    parsed[key] = args[++i];
  }

  if (!parsed.simulator || !parsed.output) {
    throw new Error('--simulator and --output are required. Use --help.');
  }

  const selected = parsed.cases.trim() === 'all'
    ? cases.map(({ id }) => id)
    : parsed.cases.split(',').map(id => id.trim());
  if (new Set(selected).size !== selected.length) {
    throw new Error('--cases requires unique case IDs. Use --help.');
  }

  parsed.cases = selected.map(id => {
    const found = cases.find(item => item.id === id);
    if (!found) {
      throw new Error(`Unknown case ID: ${id || '(empty)'}. Use --help for available cases.`);
    }
    return found;
  });

  parsed.seeds = parsed.seeds.split(',').map(part => {
    if (!/^[+-]?\d+$/.test(part.trim())) {
      throw new Error(`Invalid decimal int64 seed: ${part}`);
    }

    const seed = BigInt(part.trim());
    if (seed < -(1n << 63n) || seed > (1n << 63n) - 1n) {
      throw new Error(`Seed outside int64 range: ${part}`);
    }
    return seed.toString();
  });

  parsed.simulator = resolve(root, parsed.simulator);
  parsed.output = resolve(root, parsed.output);
  return parsed;
}

// Go duration strings retain the exact nanosecond end time without a float conversion.
function durationNanoseconds(value) {
  const units = {
    h: 3600000000000n,
    m: 60000000000n,
    s: 1000000000n,
    ms: 1000000n,
    'µs': 1000n,
    ns: 1n,
  };
  let total = 0n;
  let consumed = '';

  for (const match of value.matchAll(/(\d+)(?:\.(\d+))?(ns|µs|ms|s|m|h)/g)) {
    const fraction = match[2] ?? '';
    total += BigInt(match[1]) * units[match[3]] +
      BigInt(fraction || '0') * units[match[3]] / (10n ** BigInt(fraction.length));
    consumed += match[0];
  }

  if (!consumed || consumed !== value) {
    throw new Error(`Unrecognized virtual duration: ${value}`);
  }
  return total;
}

async function execute(simulator, input, directory, logBase, seeds) {
  const stdout = openSync(`${logBase}.stdout.txt`, 'wx');
  const stderr = openSync(`${logBase}.stderr.txt`, 'wx');

  try {
    return await new Promise(resolveExit => {
      const child = spawn(
        simulator,
        ['-scenario', input, '-seeds', seeds.join(','), '-output-dir', directory],
        {
          cwd: root,
          stdio: ['ignore', stdout, stderr],
          windowsHide: true,
        },
      );
      child.once('error', error => resolveExit({ error: error.message }));
      child.once('close', (code, signal) => resolveExit({ code, signal }));
    });
  } finally {
    closeSync(stdout);
    closeSync(stderr);
  }
}

function hostMetrics(host) {
  const enabled = host?.enabled === true;

  return {
    cpuEnabled: enabled,
    cpuUtilization: enabled ? host.utilization : null,
    cpuQueueDroppedPackets: enabled ? host.queueDroppedPackets : 0,
    busyTimeSeconds: enabled ? host.busyTimeSeconds : null,
    availableCoreTimeSeconds: enabled ? host.availableCoreTimeSeconds : null,
    observedTimeSeconds: enabled ? host.observedTimeSeconds : null,
    meanQueueWaitSeconds: enabled ? host.meanQueueWaitSeconds : null,
    maxQueueWaitSeconds: enabled ? host.maxQueueWaitSeconds : null,
    maxQueuedPackets: enabled ? host.maxQueuedPackets : null,
    finalQueuedPackets: enabled ? host.queuedPackets : null,
  };
}

// Match Go's omission of these optional empty fields; retain every other input value.
function comparable(scenario) {
  return JSON.parse(JSON.stringify(scenario, (key, value) => {
    if (key === 'seed') {
      return String(value);
    }
    if (['name', 'profile'].includes(key) && value === '') {
      return undefined;
    }
    if (['profiles', 'overrides'].includes(key) && Array.isArray(value) && value.length === 0) {
      return undefined;
    }
    return value;
  }));
}

function summarize(report, entry, series, scenario, reportPath, output) {
  const result = report.result;
  const transfers = result.Transfers;
  const seconds = scenario.fixed.execution.durationNanoseconds / 1e9;
  const validationErrors = [];

  if (entry.status !== 'finished' || report.status !== 'finished') {
    validationErrors.push('run did not finish');
  }
  if (durationNanoseconds(result.VirtualTime) !== BigInt(scenario.fixed.execution.durationNanoseconds)) {
    validationErrors.push('run did not reach configured virtual duration');
  }

  const recorded = report.manifest.scenario;
  // EncodeDocument emits unsafe integers as decimal strings; result.Seed may be rounded by JS.
  const seed = recorded.fixed.execution.seed;
  if ((typeof seed === 'number' && !Number.isSafeInteger(seed)) || BigInt(seed).toString() !== entry.seed) {
    validationErrors.push('manifest seed differs from series seed');
  }

  const expected = structuredClone(scenario);
  expected.fixed.execution.seed = entry.seed;
  if (!isDeepStrictEqual(comparable(recorded), comparable(expected))) {
    validationErrors.push('manifest scenario differs from seeded algorithm variant');
  }

  const outcomes = transfers.succeeded + transfers.failed + transfers.inProgress;
  const plannedClients = transfers.started + transfers.notStarted;
  if (result.CreatedClients !== transfers.started ||
      result.ScheduledClients !== plannedClients ||
      transfers.started !== outcomes) {
    validationErrors.push('client/transfer counts are inconsistent');
  }

  const identity = {
    case: series.case,
    algorithm: series.algorithm,
    seed: entry.seed,
    runId: `${series.case}/${series.algorithm}/${entry.id}`,
  };
  const backends = result.State.servers.map(({ server, clients }) => ({
    ...identity,
    backendId: server.ID,
    receivedPayloadBytes: server.ReceivedPayloadBytes,
    retainedMappings: clients.length,
    activeConnections: server.ActiveConnections,
    ...hostMetrics(server.Host),
  }));
  const network = [result.Ingress, ...result.Links];
  const row = {
    ...identity,
    status: report.status,
    report: relative(output, reportPath).split(sep).join('/'),
    scenarioSha256: report.manifest.scenarioSha256,
    configuredDurationSeconds: seconds,
    virtualTimeSeconds: Number(durationNanoseconds(result.VirtualTime)) / 1e9,
    receivedPayloadBytes: result.ReceivedPayloadBytes,
    acknowledgedPayloadBytes: result.AcknowledgedPayloadBytes,
    receivedGoodputBytesPerVirtualSecond: result.ReceivedPayloadBytes / seconds,
    acknowledgedGoodputBytesPerVirtualSecond: result.AcknowledgedPayloadBytes / seconds,
    scheduledClients: result.ScheduledClients,
    createdClients: result.CreatedClients,
    started: transfers.started,
    notStarted: transfers.notStarted,
    succeeded: transfers.succeeded,
    failed: transfers.failed,
    inProgress: transfers.inProgress,
    synRetries: transfers.synRetransmissions,
    dataRetries: transfers.dataRetransmissions,
    networkQueueDroppedPackets: network.reduce((sum, link) => sum + link.QueueDroppedPackets, 0),
    networkLostPackets: network.reduce((sum, link) => sum + link.LostPackets, 0),
    networkFinalQueuedPackets: network.reduce((sum, link) => sum + link.QueuedPackets, 0),
    cpuQueueDroppedPackets: hostMetrics(result.loadBalancerHost).cpuQueueDroppedPackets +
      backends.reduce((sum, backend) => sum + backend.cpuQueueDroppedPackets, 0),
    lbCpuUtilization: hostMetrics(result.loadBalancerHost).cpuUtilization,
    backends,
    loadBalancerHost: hostMetrics(result.loadBalancerHost),
    validationErrors,
  };

  for (const kind of ['handshake', 'payload', 'completion']) {
    for (const [key, value] of Object.entries(transfers[kind])) {
      const column = `${kind}${key[0].toUpperCase()}${key.slice(1)}`;
      const available = key === 'samples' || transfers[kind].samples > 0;
      row[column] = available ? value : null;
    }
  }
  return row;
}

function aggregate(rows) {
  if (!rows.length) {
    return {};
  }

  const metrics = {};
  for (const key of Object.keys(rows[0])) {
    const values = rows
      .map(row => row[key])
      .filter(value => typeof value === 'number' && Number.isFinite(value));
    if (values.length) {
      metrics[key] = {
        count: values.length,
        mean: values.reduce((a, b) => a + b, 0) / values.length,
        min: Math.min(...values),
        max: Math.max(...values),
      };
    }
  }
  return metrics;
}

function csv(path, rows) {
  const scalarKeys = rows.flatMap(row =>
    Object.keys(row).filter(key => typeof row[key] !== 'object' || row[key] === null));
  const keys = [...new Set(scalarKeys)];
  const quote = value => `"${String(value ?? '').replaceAll('"', '""')}"`;
  const table = [keys, ...rows.map(row => keys.map(key => row[key]))];
  const contents = table.map(row => row.map(quote).join(',')).join('\n');

  writeFileSync(path, `${contents}\n`);
}

function checkpoint(output, summary) {
  summary.groups = summary.series.map(series => {
    const rows = summary.runs.filter(row =>
      row.case === series.case &&
      row.algorithm === series.algorithm &&
      !row.validationErrors.length);
    const backendRows = rows.flatMap(row => row.backends);
    const backendIds = [...new Set(backendRows.map(row => row.backendId))];

    return {
      case: series.case,
      algorithm: series.algorithm,
      seeds: rows.map(row => row.seed),
      metrics: aggregate(rows),
      backends: backendIds.map(backendId => ({
        backendId,
        metrics: aggregate(backendRows.filter(row => row.backendId === backendId)),
      })),
    };
  });

  save(resolve(output, 'summary.json'), summary);
  csv(resolve(output, 'runs.csv'), summary.runs);
  csv(resolve(output, 'backends.csv'), summary.runs.flatMap(row => row.backends));
}

async function main() {
  const opts = options(process.argv.slice(2));
  if (!opts) {
    console.log(help);
    return;
  }
  if (existsSync(opts.output)) {
    throw new Error(`Output already exists; choose a new directory: ${opts.output}`);
  }
  if (!existsSync(opts.simulator)) {
    throw new Error(`Simulator executable not found: ${opts.simulator}`);
  }

  // Read every input before claiming output, so missing fixtures do not leave an empty experiment.
  const sources = opts.cases.map(({ id, path }) => {
    const bytes = readFileSync(resolve(root, path));
    const scenario = JSON.parse(bytes);
    if (!(scenario.fixed.execution.durationNanoseconds > 0)) {
      throw new Error(`${path}: positive virtual duration required`);
    }
    return { id, path, sha256: sha(bytes), scenario };
  });

  mkdirSync(opts.output); // Intentionally non-recursive and exclusive; never reuse a prior experiment.
  const summary = {
    summaryVersion: 1,
    status: 'running',
    seeds: opts.seeds,
    algorithms,
    simulator: opts.simulator,
    sources: sources.map(({ scenario, ...source }) => source),
    definitions: {
      goodput: 'Unique payload bytes / configured virtual seconds; received and ACKed shown separately',
      networkQueueDrops: 'Ingress.QueueDroppedPackets + sum(Links.QueueDroppedPackets); Forwarding and IngressQueues overlap; congestion drops are a subset',
      cpuQueueDrops: 'Queue drops of enabled load balancer and backend CPU models',
      retainedMappings: 'Final State.servers[].clients.length; retained routing mappings, not all historical assignments',
      aggregation: 'Descriptive mean/min/max across valid finished runs; no confidence interval or performance claim',
    },
    series: [],
    runs: [],
    groups: [],
  };

  try {
    for (const source of sources) {
      for (const algorithm of algorithms) {
        console.log(`${source.id} / ${algorithm} (${opts.seeds.length} seeds)`);

        // Save the exact algorithm variant before starting the existing series runner.
        const scenario = structuredClone(source.scenario);
        for (const state of Object.values(scenario.states)) {
          state.resources.loadBalancer.algorithm = algorithm;
        }

        const input = resolve(opts.output, 'inputs', source.id, `${algorithm}.json`);
        const directory = resolve(opts.output, 'runs', source.id, algorithm);
        const logBase = resolve(opts.output, 'logs', source.id, algorithm);
        for (const path of [input, directory, logBase]) {
          mkdirSync(dirname(path), { recursive: true });
        }
        save(input, scenario);

        const series = {
          case: source.id,
          algorithm,
          status: 'running',
          directory: relative(opts.output, directory).split(sep).join('/'),
          input: relative(opts.output, input).split(sep).join('/'),
          inputSha256: sha(readFileSync(input)),
        };
        summary.series.push(series);
        checkpoint(opts.output, summary);

        const execution = await execute(opts.simulator, input, directory, logBase, opts.seeds);

        // Read saved reports even when the CLI failed, preserving partial results.
        const indexPath = resolve(directory, 'index.json');
        if (existsSync(indexPath)) {
          const index = json(indexPath);
          series.status = index.status;

          for (const [position, entry] of index.runs.entries()) {
            if (entry.seed !== opts.seeds[position]) {
              throw new Error(`${series.directory}: series seed/order differs`);
            }
            if (!entry.report) {
              continue;
            }

            const reportPath = resolve(directory, entry.report);
            const within = relative(directory, reportPath);
            if (within.startsWith('..') || isAbsolute(within)) {
              throw new Error('Report reference escapes its series directory');
            }

            const row = summarize(json(reportPath), entry, series, scenario, reportPath, opts.output);
            summary.runs.push(row);
          }

          const incomplete = index.runs.length !== opts.seeds.length ||
            index.runs.some(run => !run.report);
          if (incomplete) {
            series.status = 'incomplete';
          }
        }

        if (execution.error || execution.code !== 0 || series.status !== 'finished') {
          series.status = 'failed';
          const reason = execution.error ?? `exit ${execution.code}, status ${series.status}`;
          throw new Error(`${source.id}/${algorithm}: CLI ${reason}; see ${logBase}.stderr.txt`);
        }

        const invalidReports = summary.runs.some(row => row.validationErrors.length);
        if (invalidReports) {
          throw new Error(`${source.id}/${algorithm}: report validation failed; see summary.json`);
        }
        checkpoint(opts.output, summary);
      }
    }

    summary.status = 'finished';
  } catch (error) {
    summary.status = 'failed';
    summary.error = error.message;
    throw error;
  } finally {
    checkpoint(opts.output, summary);
  }

  console.log(`Saved ${summary.runs.length} runs to ${opts.output}`);
}

main().catch(error => {
  console.error(`compare-routing: ${error.message}`);
  process.exitCode = 1;
});
