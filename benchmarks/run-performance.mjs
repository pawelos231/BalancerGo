#!/usr/bin/env node

// Run an already-built simulator sequentially; compilation is outside the clock.
// Example: node benchmarks/run-performance.mjs --binary simulator/bin/perf/simulator.exe
import { spawn, execFileSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { access, mkdir, readFile, readdir, writeFile } from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const repository = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const simulatorDirectory = path.join(repository, 'simulator');
let options;
let scenarioArchiveMetadata;

try {
  options = parseOptions(process.argv.slice(2));
  await main();
} catch (error) {
  console.error(error.message);
  process.exitCode = 1;
}

// A stable baseline isolates transport changes from changes to Go defaults.
function transportSettings() {
  return {
    receiveBufferBytes: 65_535,
    congestionControl: {
      mode: 'reno',
      initialWindowSegments: 4,
      initialSlowStartThresholdBytes: 65_535,
    },
    rto: {
      mode: 'adaptive',
      exponentialBackoff: true,
      initialTimeoutNanoseconds: 1_000_000_000,
      minimumTimeoutNanoseconds: 200_000_000,
      maximumTimeoutNanoseconds: 60_000_000_000,
    },
    clientIdleTimeoutNanoseconds: 20_000_000_000,
  };
}

function explicitScenario(input) {
  const scenario = structuredClone(input);
  scenario.fixed.tcp = transportSettings();
  scenario.fixed.execution.speed = 0;
  scenario.states["0"].resources.loadBalancer.mappingTimeouts.halfOpenIdleTimeoutNanoseconds = 5_000_000_000;
  scenario.states["0"].resources.loadBalancer.mappingTimeouts.establishedIdleTimeoutNanoseconds = 50_000_000_000;
  return scenario;
}

// Only the loss and scale cases change several settings; they are stress cases,
// not measurements of the isolated cost of one TCP mechanism.
async function benchmarkCases() {
  const cases = options.scenarioArchive ? await archivedCases() : await generatedCases();
  if (options.algorithms.length === 0) return cases;
  return cases.flatMap((entry) => options.algorithms.map((algorithm) => {
    const scenario = structuredClone(entry.scenario);
    scenario.fixed.tcp.congestionControl.mode = algorithm;
    scenario.fixed.tcp.congestionControl.fastRetransmit = algorithm !== 'none';
    scenario.fixed.tcp.congestionControl.cubicFastConvergence = true;
    return {
      ...entry,
      id: `${entry.id}--${algorithm}`,
      baseCase: entry.id,
      algorithm,
      scenario,
    };
  }));
}

// Frozen campaigns bypass every current preset/default transformation.
async function archivedCases() {
  const bytes = await readFile(options.scenarioArchive);
  const archive = JSON.parse(bytes.toString('utf8'));
  if (!Array.isArray(archive.scenarios) || archive.scenarios.length === 0) {
    throw new Error('--scenario-archive must contain a nonempty scenarios array.');
  }
  const seen = new Set();
  const cases = archive.scenarios.map((entry) => {
    if (!entry || typeof entry.id !== 'string' || !/^[a-zA-Z0-9_-]+$/.test(entry.id)) {
      throw new Error('Each archived scenario must have a filesystem-safe id.');
    }
    if (seen.has(entry.id)) throw new Error(`Duplicate archived case: ${entry.id}`);
    seen.add(entry.id);
    if (entry.scenario?.scenarioVersion !== 2) {
      throw new Error(`Archived case ${entry.id} requires scenarioVersion: 2; historical archives need their original simulator and tools.`);
    }
    if (!entry.scenario?.states?.["0"] || !entry.scenario?.fixed?.tcp?.congestionControl || !entry.scenario?.fixed?.execution) {
      throw new Error(`Archived case ${entry.id} is missing explicit TCP or execution settings.`);
    }
    return {
      id: entry.id,
      baseCase: entry.id,
      description: entry.description ?? `Frozen ${entry.id} scenario from ${path.basename(options.scenarioArchive)}.`,
      sourceCaseMetadata: Object.fromEntries(Object.entries(entry).filter(([key]) => key !== 'scenario')),
      scenario: structuredClone(entry.scenario),
    };
  });
  scenarioArchiveMetadata = {
    path: options.scenarioArchive,
    SHA256: sha256(bytes),
  };
  for (const id of options.cases) {
    if (!cases.some((entry) => entry.id === id)) throw new Error(`Unknown case: ${id}`);
  }
  return options.cases.length === 0 ? cases : cases.filter((entry) => options.cases.includes(entry.id));
}

async function generatedCases() {
  const basePath = path.join(repository, 'benchmarks/application/fixtures/baseline.json');
  const limitsPath = path.join(repository, 'benchmarks/application/fixtures/limits.json');
  const base = explicitScenario(JSON.parse(await readFile(basePath, 'utf8')));
  const cases = [];

  function add(id, description, configure = () => {}) {
    const scenario = structuredClone(base);
    configure(scenario);
    cases.push({ id, description, scenario });
  }

  add('baseline', '50 clients / 5 backends; Reno and adaptive RTO.');

  add('rwnd-only', 'Disable only congestion control; keep the receiver window.', (scenario) => {
    scenario.fixed.tcp.congestionControl.mode = 'none';
  });

  add('fixed-rto', 'Use fixed RTO while retaining RTT probes and exponential backoff.', (scenario) => {
    scenario.fixed.tcp.rto.mode = 'fixed';
  });

  add('small-rwnd', 'Reduce only the receiver window from 65535 to 4096 bytes.', (scenario) => {
    scenario.fixed.tcp.receiveBufferBytes = 4096;
  });

  add('scale-500', '500 clients / 50 backends; retain the baseline link settings.', (scenario) => {
    scaleEndpoints(scenario, 500, 50);
  });

  add('sparse-sampling', 'Sample once at the 5 ms horizon instead of every 50 us.', (scenario) => {
    scenario.fixed.execution.snapshotIntervalNanoseconds = scenario.fixed.execution.durationNanoseconds;
  });

  add('realistic-lossfree', '500 clients / 50 backends, 1 Gbit/s endpoints and 10 Gbit/s LB.', (scenario) => {
    realisticNetwork(scenario);
  });

  add('lossy-access', 'Same realistic network, with 1% client-to-LB access loss.', (scenario) => {
    realisticNetwork(scenario);
    scenario.states["0"].workload.clientGroups[0].network.toLoadBalancer.lossRate = 0.01;
  });

  cases.push({
    id: 'absolute-scale',
    description: '50000 clients / 100 backends; original absolute-limits preset with explicit TCP.',
    scenario: explicitScenario(JSON.parse(await readFile(limitsPath, 'utf8'))),
  });

  if (options.cases.length === 0) return cases;
  for (const id of options.cases) {
    if (!cases.some((entry) => entry.id === id)) throw new Error(`Unknown case: ${id}`);
  }
  return cases.filter((entry) => options.cases.includes(entry.id));
}

function scaleEndpoints(scenario, clients, backends) {
  scenario.states["0"].workload.clientGroups[0].count = clients;
  const backend = scenario.states["0"].resources.backends[0];
  scenario.states["0"].resources.backends = Array.from({ length: backends }, (_, index) => ({
    ...structuredClone(backend),
    id: `backend-${index + 1}`,
    name: `Backend ${index + 1}`,
    address: `10.0.0.${index + 1}`,
  }));
}

// The paired loss cases share every setting except access-link loss probability.
function realisticNetwork(scenario) {
  scaleEndpoints(scenario, 500, 50);
  scenario.fixed.execution.durationNanoseconds = 2_000_000_000;
  scenario.fixed.execution.snapshotIntervalNanoseconds = 20_000_000;
  scenario.fixed.network.defaults.bandwidthBitsPerSecond = 1_000_000_000;
  scenario.fixed.network.defaults.packetTravelTimeNanoseconds = 100_000;
  scenario.fixed.network.defaults.queueCapacity = 65_536;
  scenario.fixed.network.profiles[0].config.bandwidthBitsPerSecond = 1_000_000_000;
  scenario.states["0"].resources.loadBalancer.forwardingBitsPerSecond = 10_000_000_000;
  scenario.states["0"].resources.loadBalancer.ingress.bandwidthBitsPerSecond = 10_000_000_000;
  scenario.states["0"].resources.loadBalancer.ingress.packetTravelTimeNanoseconds = 100_000;
  scenario.states["0"].resources.loadBalancer.ingress.queueCapacity = 65_536;
}

async function main() {
  await access(options.binary);
  const cases = await benchmarkCases();
  await mkdir(path.dirname(options.output), { recursive: true });
  await mkdir(options.output); // Refuse an existing campaign directory.

  const metadata = await campaignMetadata(cases);
  await saveJSON('metadata.json', metadata);
  for (const entry of cases) {
    await mkdir(path.join(options.output, entry.id));
    await saveJSON(`${entry.id}/scenario.json`, entry.scenario);
  }

  const samples = [];
  const virtualSignatures = new Map();
  let sequence = 0;

  // Warm each case before collecting any samples. Preserve its report separately.
  for (const entry of cases) {
    for (let index = 1; index <= options.warmups; index++) {
      samples.push(await runSample(entry, 'warmup', index, ++sequence, virtualSignatures));
      await saveProgress(cases, samples, metadata);
    }
  }

  // Each round rotates the starting case and alternates direction to spread drift.
  for (let round = 0; round < options.repetitions; round++) {
    const offset = round % cases.length;
    const order = [...cases.slice(offset), ...cases.slice(0, offset)];
    if (round % 2 !== 0) order.reverse();
    for (const entry of order) {
      samples.push(await runSample(entry, 'measured', round + 1, ++sequence, virtualSignatures));
      await saveProgress(cases, samples, metadata);
    }
  }

  metadata.finishedAt = new Date().toISOString();
  await saveJSON('metadata.json', metadata);
  await saveProgress(cases, samples, metadata);
  if (samples.some((sample) => sample.error)) process.exitCode = 1;
  console.log(`Results: ${options.output}`);
}

// The outer clock includes process startup, validation, construction and JSON output.
// Model time is taken directly from the existing report's execution-only clock.
async function runSample(entry, phase, repetition, sequence, virtualSignatures) {
  const label = `${phase}-${String(repetition).padStart(2, '0')}`;
  const relativeReport = `${entry.id}/${label}.json`;
  const reportPath = path.join(options.output, relativeReport);
  const scenarioPath = path.join(options.output, entry.id, 'scenario.json');
  const sample = { case: entry.id, ...caseGrouping(entry), phase, repetition, sequence, report: relativeReport };

  const started = process.hrtime.bigint();
  const outcome = await execute(options.binary, ['-scenario', scenarioPath, '-output', reportPath]);
  sample.processWallSeconds = Number(process.hrtime.bigint() - started) / 1e9;
  sample.exitCode = outcome.exitCode;
  if (outcome.stderr) await writeFile(`${reportPath}.stderr.txt`, outcome.stderr);

  try {
    if (outcome.error) throw new Error(outcome.error);
    const report = JSON.parse(await readFile(reportPath, 'utf8'));
    if (report.reportVersion !== 1) throw new Error('Unsupported reportVersion.');
    const result = report.result;
    sample.status = report.status;
    if (outcome.exitCode !== 0 || report.status !== 'finished') {
      throw new Error(report.error || `Simulator exited with code ${outcome.exitCode}.`);
    }

    const modelSeconds = goDurationSeconds(result.WallTime);
    const virtualSeconds = goDurationSeconds(result.VirtualTime);
    const expectedSeconds = entry.scenario.fixed.execution.durationNanoseconds / 1e9;
    if (modelSeconds <= 0) throw new Error('Execution clock must be positive.');
    if (Math.abs(virtualSeconds - expectedSeconds) > 0.5e-9) {
      throw new Error('Simulation stopped before its configured virtual end time.');
    }
    if (result.EventsExecuted >= entry.scenario.fixed.execution.maxEvents) {
      throw new Error('Run reached the protective event cap; unsuitable as a baseline.');
    }

    sample.modelWallSeconds = modelSeconds;
    sample.outsideModelWallSeconds = sample.processWallSeconds - modelSeconds;
    sample.virtualSeconds = virtualSeconds;
    sample.forwardedPackets = result.Forwarding.ForwardedPackets;
    sample.eventsExecuted = result.EventsExecuted;
    sample.forwardedPacketsPerSecond = sample.forwardedPackets / modelSeconds;
    sample.eventsPerSecond = sample.eventsExecuted / modelSeconds;
    sample.processPacketsPerSecond = sample.forwardedPackets / sample.processWallSeconds;
    sample.acknowledgedPayloadBytes = result.AcknowledgedPayloadBytes;
    sample.acknowledgedBytesPerSecond = result.AcknowledgedPayloadBytes / modelSeconds;
    sample.receivedPayloadBytes = result.ReceivedPayloadBytes;
    sample.createdClients = result.CreatedClients;
    sample.completedStreams = result.CompletedStreams;
    sample.failedTransfers = result.Transfers.failed;
    sample.inProgressTransfers = result.Transfers.inProgress;
    sample.synRetransmissions = result.Transfers.synRetransmissions;
    sample.dataRetransmissions = result.Transfers.dataRetransmissions;

    // Branch reports already include NIC TX queue drops. Add RX once;
    // summing both the TX aggregate and branches would count the same drops twice.
    const receivers = result.Ingress
      ? [result.Ingress]
      : [result.interfaces.client.rx, result.interfaces.backend.rx];
    sample.ingressQueueDrops = sum(receivers.map((receiver) => receiver.QueueDroppedPackets));
    sample.endpointQueueDrops = sum(result.Links.map((link) => link.QueueDroppedPackets));
    sample.queueDrops = sample.ingressQueueDrops + sample.endpointQueueDrops;
    sample.randomLosses = sum(receivers.map((receiver) => receiver.LostPackets))
      + sum(result.Links.map((link) => link.LostPackets));

    const virtualResult = { ...result };
    delete virtualResult.WallTime;
    sample.virtualResultSHA256 = sha256(stableJSON(virtualResult));
    const expectedSignature = virtualSignatures.get(entry.id);
    if (expectedSignature && expectedSignature !== sample.virtualResultSHA256) {
      throw new Error('Virtual result differs from another run of this case and seed.');
    }
    virtualSignatures.set(entry.id, sample.virtualResultSHA256);
    sample.tcp = result.TCP;
    sample.model = report.manifest.model;
    sample.scenarioSHA256 = report.manifest.scenarioSha256;
  } catch (error) {
    sample.error = error.message;
  }

  await saveJSON(`${entry.id}/${label}.measurement.json`, sample);
  const description = sample.error
    ? `FAILED: ${sample.error}`
    : `${Math.round(sample.forwardedPacketsPerSecond).toLocaleString('en-US')} packets/s`
      + `; model ${sample.modelWallSeconds.toFixed(3)} s`
      + `; process ${sample.processWallSeconds.toFixed(3)} s`;
  console.log(`${sequence}. ${entry.id} ${label}: ${description}`);
  return sample;
}

async function saveProgress(cases, samples, metadata) {
  const summaries = cases.map((entry) => {
    const measured = samples.filter((sample) => sample.case === entry.id && sample.phase === 'measured');
    const valid = measured.filter((sample) => !sample.error);
    const metrics = [
      'modelWallSeconds', 'processWallSeconds', 'outsideModelWallSeconds', 'forwardedPacketsPerSecond',
      'eventsPerSecond', 'processPacketsPerSecond', 'acknowledgedBytesPerSecond',
    ];
    return {
      id: entry.id,
      ...caseGrouping(entry),
      description: entry.description,
      measuredRuns: measured.length,
      successfulRuns: valid.length,
      failedRuns: measured.filter((sample) => sample.error).length,
      effectiveTCP: valid[0]?.tcp ?? null,
      model: valid[0]?.model ?? null,
      deterministic: new Set(samples.filter((sample) => sample.case === entry.id)
        .map((sample) => sample.virtualResultSHA256).filter(Boolean)).size <= 1,
      aggregatePacketsPerSecond: valid.length
        ? sum(valid.map((sample) => sample.forwardedPackets))
          / sum(valid.map((sample) => sample.modelWallSeconds))
        : null,
      statistics: Object.fromEntries(metrics.map((metric) => [
        metric, statistics(valid.map((sample) => sample[metric])),
      ])),
    };
  });

  await saveJSON('summary.json', {
    version: 1,
    startedAt: metadata.startedAt,
    finishedAt: metadata.finishedAt ?? null,
    repetitionsRequested: options.repetitions,
    warmupsPerCase: options.warmups,
    status: samples.some((sample) => sample.error)
      ? 'failed' : metadata.finishedAt ? 'finished' : 'running',
    cases: summaries,
    samples,
  });

  const columns = [
    'sequence', 'case', 'phase', 'repetition', 'status', 'exitCode',
    'modelWallSeconds', 'processWallSeconds', 'outsideModelWallSeconds', 'forwardedPackets', 'eventsExecuted',
    'forwardedPacketsPerSecond', 'eventsPerSecond', 'processPacketsPerSecond',
    'acknowledgedPayloadBytes', 'receivedPayloadBytes', 'queueDrops', 'randomLosses',
    'synRetransmissions', 'dataRetransmissions', 'completedStreams', 'inProgressTransfers',
    'failedTransfers', 'virtualResultSHA256', 'report', 'error',
  ];
  if (cases.some((entry) => entry.baseCase)) columns.splice(2, 0, 'baseCase');
  if (cases.some((entry) => entry.algorithm)) columns.splice(3, 0, 'algorithm');
  const rows = [columns, ...samples.map((sample) => columns.map((column) => sample[column] ?? ''))];
  await writeFile(path.join(options.output, 'runs.csv'), rows.map((row) => row.map(csv).join(',')).join('\n') + '\n');
}

// Preserve enough build identity to distinguish an optimization from a new workload.
async function campaignMetadata(cases) {
  const sourceFiles = await sourceHashes(simulatorDirectory);
  const cpu = os.cpus();
  const environmentNames = ['GOMAXPROCS', 'GOGC', 'GOMEMLIMIT', 'GOAMD64', 'GOFLAGS'];
  return {
    version: 1,
    startedAt: new Date().toISOString(),
    command: [process.execPath, ...process.argv.slice(1)],
    binary: options.binary,
    binarySHA256: sha256(await readFile(options.binary)),
    harnessSHA256: sha256(await readFile(fileURLToPath(import.meta.url))),
    gitRevision: commandOutput('git', ['rev-parse', 'HEAD']),
    gitStatus: commandOutput('git', ['status', '--short']),
    goVersion: commandOutput('go', ['version']),
    goBuild: commandOutput('go', ['version', '-m', options.binary]),
    nodeVersion: process.version,
    platform: os.platform(),
    release: os.release(),
    osVersion: os.version(),
    architecture: os.arch(),
    cpuModels: [...new Set(cpu.map((entry) => entry.model))],
    logicalCPUs: cpu.length,
    totalMemoryBytes: os.totalmem(),
    freeMemoryBytesAtStart: os.freemem(),
    powerPlan: process.platform === 'win32' ? commandOutput('powercfg', ['/getactivescheme']) : null,
    environment: Object.fromEntries(environmentNames.map((name) => [name, process.env[name] ?? null])),
    sourceFiles,
    sourceManifestSHA256: sha256(stableJSON(sourceFiles)),
    ...(scenarioArchiveMetadata ? {
      scenarioArchive: scenarioArchiveMetadata,
      sourceCases: cases.filter((entry, index) => cases.findIndex((candidate) =>
        candidate.baseCase === entry.baseCase) === index).map((entry) => entry.sourceCaseMetadata),
    } : {}),
    options: {
      repetitions: options.repetitions,
      warmups: options.warmups,
      timeoutSeconds: options.timeoutSeconds,
      cases: cases.map((entry) => entry.id),
      ...(options.scenarioArchive ? { scenarioArchive: options.scenarioArchive } : {}),
      ...(options.algorithms.length ? { algorithms: options.algorithms } : {}),
    },
    measurement: {
      modelClock: 'Existing result.WallTime: runWorld only; initial world construction'
        + ' and report projection/encoding excluded. Lazy client creation inside DES is included.',
      processClock: 'Fresh binary process through exit; includes input, setup, simulation and writing raw JSON.',
      outsideModelClock: 'Process wall minus model wall; combines startup, validation,'
        + ' initial world construction and report output. Not an isolated setup measurement.',
      numerator: 'result.Forwarding.ForwardedPackets: LB output transmissions, including data, ACK, controls and retries.',
      execution: 'Sequential processes, no pacing, no browser, HTTP, WebSocket, trace or profiler.',
      seeds: 'Seed 1 repeated to measure timing variation, not independent random-network experiments.',
      drops: 'Shared ingress or separate RX drops plus endpoint/branch Link drops;'
        + ' mirrored NIC TX and Forwarding drops are not added again.',
    },
  };
}

async function sourceHashes(directory) {
  const hashes = {};
  for (const entry of (await readdir(directory, { withFileTypes: true })).sort((a, b) => a.name.localeCompare(b.name))) {
    if (entry.name === 'bin') continue;
    const filename = path.join(directory, entry.name);
    if (entry.isDirectory()) Object.assign(hashes, await sourceHashes(filename));
    else if (entry.name.endsWith('.go') || ['go.mod', 'go.sum'].includes(entry.name)) {
      hashes[path.relative(repository, filename).replaceAll(path.sep, '/')] = sha256(await readFile(filename));
    }
  }
  return hashes;
}

function execute(binary, arguments_) {
  return new Promise((resolve) => {
    const child = spawn(binary, arguments_, {
      cwd: simulatorDirectory,
      windowsHide: true,
      stdio: ['ignore', 'ignore', 'pipe'],
    });
    let stderr = '';
    let timedOut = false;
    const timeout = setTimeout(() => {
      timedOut = true;
      child.kill();
    }, options.timeoutSeconds * 1000);
    child.stderr.setEncoding('utf8');
    child.stderr.on('data', (chunk) => { stderr += chunk; });
    child.on('error', (error) => {
      clearTimeout(timeout);
      resolve({ exitCode: null, stderr, error: error.message });
    });
    child.on('close', (exitCode, signal) => {
      clearTimeout(timeout);
      const error = timedOut
        ? `Process exceeded the ${options.timeoutSeconds} s per-run limit.`
        : signal ? `Process terminated by ${signal}.` : null;
      resolve({ exitCode, stderr, error });
    });
  });
}

function commandOutput(binary, arguments_) {
  try {
    return execFileSync(binary, arguments_, {
      cwd: repository,
      windowsHide: true,
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'ignore'],
    }).trim();
  } catch {
    return null;
  }
}

function statistics(values) {
  if (values.length === 0) return null;
  const sorted = [...values].sort((a, b) => a - b);
  const mean = sum(values) / values.length;
  const middle = Math.floor(sorted.length / 2);
  const median = sorted.length % 2 ? sorted[middle] : (sorted[middle - 1] + sorted[middle]) / 2;
  const sampleStandardDeviation = values.length > 1
    ? Math.sqrt(sum(values.map((value) => (value - mean) ** 2)) / (values.length - 1))
    : null;
  return {
    count: values.length, mean, median, min: sorted[0], max: sorted.at(-1),
    sampleStandardDeviation,
    coefficientOfVariationPercent: sampleStandardDeviation === null || mean === 0
      ? null : sampleStandardDeviation / mean * 100,
  };
}

// Go durations can combine units: 1m2.5s, 300ms, 7.5µs and 1ns are all valid.
function goDurationSeconds(value) {
  const units = { h: 3600, m: 60, s: 1, ms: 1e-3, us: 1e-6, 'µs': 1e-6, 'μs': 1e-6, ns: 1e-9 };
  const matches = [...String(value).matchAll(/(\d+(?:\.\d+)?)(ns|us|µs|μs|ms|s|m|h)/g)];
  if (!matches.length || matches.map((match) => match[0]).join('') !== value) {
    throw new Error(`Unsupported Go duration: ${value}`);
  }
  return sum(matches.map((match) => Number(match[1]) * units[match[2]]));
}

function stableJSON(value) {
  return JSON.stringify(value, (_key, entry) => {
    if (entry && typeof entry === 'object' && !Array.isArray(entry)) {
      return Object.fromEntries(Object.keys(entry).sort().map((key) => [key, entry[key]]));
    }
    return entry;
  });
}

function sha256(value) { return createHash('sha256').update(value).digest('hex'); }
function caseGrouping(entry) {
  return {
    ...(entry.baseCase ? { baseCase: entry.baseCase } : {}),
    ...(entry.algorithm ? { algorithm: entry.algorithm } : {}),
  };
}
function sum(values) { return values.reduce((total, value) => total + value, 0); }
function csv(value) { return `"${String(value).replaceAll('"', '""')}"`; }
async function saveJSON(filename, value) {
  await writeFile(path.join(options.output, filename), JSON.stringify(value, null, 2) + '\n');
}

function parseOptions(arguments_) {
  const parsed = {
    binary: null, output: null, repetitions: 5, warmups: 1, timeoutSeconds: 180, cases: [],
    scenarioArchive: null, algorithms: [],
  };
  for (let index = 0; index < arguments_.length; index += 2) {
    const flag = arguments_[index];
    const value = arguments_[index + 1];
    if (!value) throw new Error(`Missing value for ${flag}.`);
    if (flag === '--binary') parsed.binary = path.resolve(value);
    else if (flag === '--output') parsed.output = path.resolve(value);
    else if (flag === '--repetitions') parsed.repetitions = Number(value);
    else if (flag === '--warmups') parsed.warmups = Number(value);
    else if (flag === '--timeout-seconds') parsed.timeoutSeconds = Number(value);
    else if (flag === '--cases') parsed.cases = value.split(',').map((entry) => entry.trim()).filter(Boolean);
    else if (flag === '--scenario-archive') parsed.scenarioArchive = path.resolve(value);
    else if (flag === '--algorithms') {
      parsed.algorithms = value.split(',').map((entry) => entry.trim());
      for (const algorithm of parsed.algorithms) {
        if (!['reno', 'tahoe', 'newReno', 'cubic', 'none'].includes(algorithm)) {
          throw new Error(`Unknown congestion algorithm: ${algorithm || '(empty)'}`);
        }
      }
      if (new Set(parsed.algorithms).size !== parsed.algorithms.length) {
        throw new Error('--algorithms must not contain duplicates.');
      }
    }
    else throw new Error(`Unknown option: ${flag}`);
  }
  if (!parsed.binary) throw new Error('Provide --binary PATH pointing to an already-built simulator.');
  if (!Number.isInteger(parsed.repetitions) || parsed.repetitions < 1) {
    throw new Error('--repetitions must be a positive integer.');
  }
  if (!Number.isInteger(parsed.warmups) || parsed.warmups < 0) throw new Error('--warmups must be a nonnegative integer.');
  if (!Number.isInteger(parsed.timeoutSeconds) || parsed.timeoutSeconds < 1) {
    throw new Error('--timeout-seconds must be a positive integer.');
  }
  const timestamp = new Date().toISOString().replaceAll(/[:.]/g, '-');
  parsed.output ??= path.join(repository, 'benchmarks', 'results', `${timestamp}-cli`);
  return parsed;
}
