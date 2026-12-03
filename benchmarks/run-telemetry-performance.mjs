// Measure the interactive backend with one WebSocket subscriber, without a browser.
// Use a prebuilt binary so compilation never enters the measured interval.
import { spawn } from 'node:child_process';
import { createHash } from 'node:crypto';
import { createWriteStream } from 'node:fs';
import { mkdir, readFile, writeFile } from 'node:fs/promises';
import { createServer } from 'node:net';
import { dirname, resolve } from 'node:path';
import { setTimeout as delay } from 'node:timers/promises';
import { fileURLToPath } from 'node:url';
import { parseArgs } from 'node:util';

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const { values } = parseArgs({ options: {
  binary: { type: 'string' }, output: { type: 'string' },
  scenario: { type: 'string', default: 'benchmarks/application/fixtures/baseline.json' },
  repetitions: { type: 'string', default: '5' }, warmups: { type: 'string', default: '1' },
} });
if (!values.binary || !values.output) {
  throw new Error('Usage: node benchmarks/run-telemetry-performance.mjs --binary PATH --output NEW_DIR');
}
const repetitions = Number(values.repetitions);
const warmups = Number(values.warmups);
if (!Number.isSafeInteger(repetitions) || repetitions < 1 || !Number.isSafeInteger(warmups) || warmups < 0) {
  throw new Error('Repetitions must be positive and warmups must be nonnegative integers.');
}
const binary = resolve(values.binary);
const output = resolve(values.output);
const scenario = JSON.parse(await readFile(resolve(values.scenario), 'utf8'));
if (scenario.scenarioVersion !== 2 || !scenario.fixed?.execution || !scenario.states?.["0"]) {
  throw new Error("Telemetry benchmarks require scenarioVersion: 2.");
}
scenario.fixed.execution.speed = 0;
const binarySha256 = hash(await readFile(binary));
await mkdir(output); // Refuse to overwrite any earlier benchmark directory.
await save('scenario.json', scenario);

// Release a temporary local listener immediately before starting our own child.
const temporary = createServer();
await new Promise((done, reject) => temporary.once('error', reject).listen(0, '127.0.0.1', done));
const port = temporary.address().port;
await new Promise((done, reject) => temporary.close(error => error ? reject(error) : done()));
const base = `http://127.0.0.1:${port}`;
const stdout = createWriteStream(resolve(output, 'server-stdout.jsonl'), { flags: 'wx' });
const stderr = createWriteStream(resolve(output, 'server-stderr.log'), { flags: 'wx' });
const startedAtISO = new Date().toISOString();
const startupAt = performance.now();
const child = spawn(binary, [], {
  cwd: root, windowsHide: true, env: { ...process.env, LB_HTTP_ADDR: `127.0.0.1:${port}` },
  stdio: ['ignore', 'pipe', 'pipe'],
});
child.stdout.pipe(stdout);
child.stderr.pipe(stderr);
let fatal;
let socket;
const exited = new Promise(done => child.once('exit', (code, signal) => {
  fatal ??= new Error(`Benchmark server exited: code=${code}, signal=${signal}`);
  done();
}));
child.once('error', error => { fatal = error; });
const interrupt = () => { fatal = new Error('Benchmark interrupted.'); child.kill(); };
process.once('SIGINT', interrupt);
process.once('SIGTERM', interrupt);

try {
  await waitUntil(async () => {
    try { await api('/api/scenarios/defaults'); return true; } catch { return false; }
  }, 30_000);
  const startupSeconds = (performance.now() - startupAt) / 1000;
  const validation = await api('/api/scenarios/validate', scenario);
  await save('validated-scenario.json', validation);

  // Keep only terminal snapshots, but count every received frame for each run.
  const finished = new Map();
  const traffic = new Map();
  socket = new WebSocket(`${base.replace('http:', 'ws:')}/ws`);
  socket.addEventListener('error', () => { fatal = new Error('Benchmark WebSocket failed.'); });
  socket.addEventListener('close', () => { fatal ??= new Error('Benchmark WebSocket closed.'); });
  socket.addEventListener('message', event => {
    const arrivedAt = performance.now();
    try {
      const message = JSON.parse(event.data);
      const frame = message.type === 'simulationEnded' ? message.finalSnapshot : message;
      if (frame?.type !== 'simulationSnapshot') return;
      if (frame.snapshotVersion !== 1) throw new Error('Unsupported snapshotVersion.');
      if (!frame.simulation?.runId) return;
      const id = frame.simulation.runId;
      if (message.type === 'simulationEnded' && message.runId !== id) {
        throw new Error('Terminal snapshot does not match its run.');
      }
      const received = traffic.get(id) ?? { frames: 0, bytes: 0 };
      received.frames++;
      received.bytes += Buffer.byteLength(event.data);
      traffic.set(id, received);
      if (message.type === 'simulationEnded' && ['finished', 'failed'].includes(message.reason)) {
        finished.set(id, { frame, arrivedAt });
      }
    } catch (error) { fatal = error; }
  });
  await waitUntil(() => socket.readyState === WebSocket.OPEN, 10_000);

  const runs = [];
  for (let index = 0; index < warmups + repetitions; index++) {
    const phase = index < warmups ? 'warmup' : 'measured';
    const label = `${phase}-${String(index + 1).padStart(2, '0')}`;
    const startedAt = performance.now();
    const receipt = await api('/api/simulations', scenario);
    if (!receipt.runId || receipt.status !== 'accepted') throw new Error('Invalid Start receipt.');
    await waitUntil(() => finished.has(receipt.runId), 120_000);
    const { frame, arrivedAt } = finished.get(receipt.runId);
    await save(`${label}-receipt.json`, receipt);
    await save(`${label}-snapshot.json`, frame);
    if (index === 0) await save('accepted-scenario.json', await api('/api/simulations/current'));
    if (frame.simulation.status !== 'finished') {
      throw new Error(`Run ${receipt.runId} failed: ${frame.simulation.error}`);
    }
    const server = frame.simulation.performance;
    if (!(server?.wallTimeSeconds > 0) || !(server.forwardedPackets > 0)) {
      throw new Error('Finished run has no usable performance measurement.');
    }
    const normalized = structuredClone(frame);
    delete normalized.simulation.runId;
    delete normalized.simulation.publicationSequence;
    delete normalized.topology.revision;
    // Sample publication cadence follows wall time; cumulative virtual counters remain comparable.
    for (const node of normalized.topology.nodes) delete node.traffic;
    normalized.simulation.performance = {
      eventsExecuted: server.eventsExecuted, forwardedPackets: server.forwardedPackets,
    };
    const run = {
      label, phase, runId: receipt.runId, server,
      requestToFinalSnapshotSeconds: (arrivedAt - startedAt) / 1000,
      websocket: traffic.get(receipt.runId),
      virtualFingerprint: hash(JSON.stringify(normalized)),
      receiptFile: `${label}-receipt.json`, snapshotFile: `${label}-snapshot.json`,
    };
    runs.push(run);
    await save('runs.json', runs);
    console.log(`${label}: ${Math.round(server.forwardedPacketsPerWallSecond)} LB packets/s`);
  }
  const measured = runs.filter(run => run.phase === 'measured');
  const summary = {
    mode: 'http-websocket-no-browser', startedAt: startedAtISO,
    binary, binarySha256, node: process.version, platform: process.platform, architecture: process.arch,
    scenarioSha256: hash(JSON.stringify(scenario)), repetitions, warmups, startupSeconds,
    boundaries: {
      server: 'World construction + initial and periodic projection/publication; before final report and finished frame.',
      outer: 'Before HTTP Start until matching finished WebSocket frame arrives; excludes server startup.',
      excludes: 'No browser, React, DOM rendering, or physical-network throughput measurement.',
      virtualFingerprint: 'Excludes run ID, publication sequence, topology revision, measured wall time/rates and node traffic sampling windows; retains cumulative virtual counters.',
    },
    identicalVirtualSnapshots: new Set(measured.map(run => run.virtualFingerprint)).size === 1,
    packetsPerWallSecond: statistics(measured.map(run => run.server.forwardedPacketsPerWallSecond)),
    eventsPerWallSecond: statistics(measured.map(run => run.server.eventsPerWallSecond)),
    serverWallSeconds: statistics(measured.map(run => run.server.wallTimeSeconds)),
    requestToFinalSnapshotSeconds: statistics(measured.map(run => run.requestToFinalSnapshotSeconds)),
    weightedPacketsPerWallSecond: measured.reduce((sum, run) => sum + run.server.forwardedPackets, 0)
      / measured.reduce((sum, run) => sum + run.server.wallTimeSeconds, 0),
  };
  await save('summary.json', summary);
  if (!summary.identicalVirtualSnapshots) throw new Error('Repeated virtual snapshots differ; inspect raw runs.');
  console.log(JSON.stringify(summary, null, 2));
} finally {
  socket?.close();
  if (child.exitCode === null && child.signalCode === null) child.kill();
  await Promise.race([exited, delay(3000)]);
  if (child.exitCode === null && child.signalCode === null) child.kill('SIGKILL');
  process.removeListener('SIGINT', interrupt);
  process.removeListener('SIGTERM', interrupt);
}

function hash(value) { return createHash('sha256').update(value).digest('hex'); }
function save(name, value) {
  return writeFile(resolve(output, name), `${JSON.stringify(value, null, 2)}\n`);
}
async function api(path, body) {
  const response = await fetch(`${base}${path}`, {
    method: body === undefined ? 'GET' : 'POST', signal: AbortSignal.timeout(10_000),
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!response.ok) throw new Error(`${path}: HTTP ${response.status}: ${await response.text()}`);
  return response.json();
}
async function waitUntil(check, timeoutMilliseconds) {
  const deadline = performance.now() + timeoutMilliseconds;
  while (performance.now() < deadline) {
    if (fatal) throw fatal;
    if (await check()) return;
    await delay(20);
  }
  throw new Error(`Timed out after ${timeoutMilliseconds} ms.`);
}
function statistics(values) {
  const sorted = [...values].sort((left, right) => left - right);
  const mean = values.reduce((sum, value) => sum + value, 0) / values.length;
  const middle = Math.floor(sorted.length / 2);
  return {
    count: values.length, mean, median: (sorted[middle] + sorted[Math.ceil(sorted.length / 2) - 1]) / 2,
    sampleStandardDeviation: values.length > 1
      ? Math.sqrt(values.reduce((sum, value) => sum + (value - mean) ** 2, 0) / (values.length - 1)) : 0,
    min: sorted[0], max: sorted.at(-1),
  };
}
