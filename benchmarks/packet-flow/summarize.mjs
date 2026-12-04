import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const scriptDirectory = path.dirname(fileURLToPath(import.meta.url));
const repository = path.resolve(scriptDirectory, '../..');
const [mode, output] = process.argv.slice(2);
assert(['prepare', 'verify', 'runtime', 'cpu', 'cold'].includes(mode) && output,
  'Usage: node benchmarks/packet-flow/summarize.mjs prepare|verify|runtime|cpu|cold OUTPUT');
const directory = path.resolve(output);
const read = file => JSON.parse(fs.readFileSync(path.join(directory, file), 'utf8').replace(/^\uFEFF/, ''));
const write = (file, value) => fs.writeFileSync(path.join(directory, file), `${JSON.stringify(value, null, 2)}\n`, { flag: 'wx' });
const sha256 = file => createHash('sha256').update(fs.readFileSync(file)).digest('hex');
const relative = file => path.relative(repository, file).replaceAll('\\', '/');

function sourceInventory() {
  const simulator = path.join(repository, 'simulator');
  function walk(current) {
    return fs.readdirSync(current, { withFileTypes: true }).flatMap(entry => {
      if (current === simulator && entry.name === 'bin') return [];
      const file = path.join(current, entry.name);
      if (entry.isDirectory()) return walk(file);
      return /\.(go|sql|json)$/.test(entry.name) || /^go\.(mod|sum)$/.test(entry.name)
        ? [{ path: relative(file), sha256: sha256(file) }] : [];
    });
  }
  return walk(simulator).sort((a, b) => a.path.localeCompare(b.path));
}

function captureSources() {
  write('source-sha256.json', sourceInventory());
  const sources = path.join(directory, 'sources');
  fs.mkdirSync(sources);
  const files = [
    'simulator/internal/experiment/simulation/packet-flow-benchmark_windows_test.go',
    'simulator/internal/experiment/simulation/packet-runtime_windows_test.go',
    'simulator/internal/experiment/simulation/packet-cpu-profile_windows_test.go',
    'simulator/internal/experiment/simulation/fixtures_test.go',
    'simulator/internal/experiment/simulation/scenario-runtime_test.go',
    'benchmarks/packet-flow/run.ps1',
    'benchmarks/packet-flow/summarize.mjs',
  ];
  const inputs = files.map(file => {
    const source = path.join(repository, file);
    const destination = path.join(sources, path.basename(file));
    fs.copyFileSync(source, destination, fs.constants.COPYFILE_EXCL);
    return { path: file, copy: relative(destination), sha256: sha256(source) };
  });
  write('inputs-sha256.json', inputs);
  for (const [file, args] of [
    ['git-head.txt', ['rev-parse', 'HEAD']],
    ['git-status.txt', ['status', '--short', '--', 'simulator', 'benchmarks/packet-flow']],
    ['git-diff.patch', ['diff', '--no-ext-diff', '--binary', '--', 'simulator', 'benchmarks/packet-flow']],
  ]) {
    // Keep subprocess bytes intact, including binary patches and UTF-8 paths.
    fs.writeFileSync(path.join(directory, file), execFileSync('git', args, { cwd: repository }), { flag: 'wx' });
  }
}

function verifySources() {
  assert.deepEqual(sourceInventory(), read('source-sha256.json'), 'Simulator sources changed since capture.');
  for (const input of read('inputs-sha256.json')) {
    assert.equal(sha256(path.join(repository, input.path)), input.sha256, `Changed input: ${input.path}`);
    assert.equal(sha256(path.join(directory, 'sources', path.basename(input.path))), input.sha256,
      `Changed source copy: ${input.path}`);
  }
}

function runtimeSummary() {
  const report = read('runtime.json');
  assert.equal(report.complete, true, 'Runtime did not complete.');
  assert.equal(report.collectorAllocationsPerRead, 0, 'Runtime collector allocated.');
  assert.equal(report.points?.length, 21, 'Runtime requires all 21 counter points.');
  assert(report.qpcFrequency > 0, 'Missing QPC frequency.');
  const counters = ['forwardedPackets', 'events', 'allocatedBytes', 'allocatedObjects', 'tinyObjects',
    'gcCycles', 'gcForcedCycles', 'gcPauses', 'gcPauseNanoseconds', 'markAssistCPUSeconds'];
  for (const [index, point] of report.points.entries()) {
    assert.equal(point.index, index, 'Runtime point index mismatch.');
    assert(Number.isSafeInteger(point.qpc), 'QPC value is not an exact integer.');
    for (const name of counters) {
      assert(Number.isFinite(point[name]) && point[name] >= 0, `Invalid ${name} counter.`);
      if (name !== 'markAssistCPUSeconds') assert(Number.isSafeInteger(point[name]), `Inexact ${name} counter.`);
      if (index) assert(point[name] >= report.points[index - 1][name], `Decreasing ${name} counter.`);
    }
    if (index) assert(point.qpc > report.points[index - 1].qpc, 'QPC did not advance.');
  }
  function window(name, first, last) {
    const start = report.points[first], end = report.points[last];
    const seconds = (end.qpc - start.qpc) / report.qpcFrequency;
    assert(seconds > 0, 'Runtime window has no elapsed time.');
    const delta = Object.fromEntries(counters.map(key => [key, end[key] - start[key]]));
    assert(delta.forwardedPackets > 0 && delta.events > 0, `${name} has no packet flow.`);
    const logicalAllocations = delta.allocatedObjects + delta.tinyObjects;
    return {
      name, firstPoint: first, lastPoint: last, seconds, ...delta, logicalAllocations,
      forwardedPacketsPerWallSecond: delta.forwardedPackets / seconds,
      eventsPerWallSecond: delta.events / seconds,
      allocatedBytesPerPacket: delta.allocatedBytes / delta.forwardedPackets,
      logicalAllocationsPerPacket: logicalAllocations / delta.forwardedPackets,
      allocatedMiBPerWallSecond: delta.allocatedBytes / seconds / (1024 * 1024),
      logicalAllocationsPerWallSecond: logicalAllocations / seconds,
      gcCyclesPerWallSecond: delta.gcCycles / seconds,
      gcPauseMillisecondsPerWallSecond: delta.gcPauseNanoseconds / seconds / 1e6,
      markAssistCPUMillisecondsPerWallSecond: delta.markAssistCPUSeconds / seconds * 1000,
    };
  }
  assert(report.points[20].elapsedSeconds >= 20, 'Runtime ended before 20 real seconds.');
  return {
    mode: 'runtime', windows: [window('startup', 0, 10), window('warm', 10, 20), window('all', 0, 20)],
    definitions: {
      seconds: 'Actual QPC counter delta / QPC frequency, including the zero-allocation collector.',
      forwardedPackets: 'LB egress transmission starts in both directions, including ACK/control/retransmitted packets and packets later lost.',
      logicalAllocations: 'Runtime allocated-object delta plus tiny-allocation delta; stack allocations are excluded.',
      startup: 'First 10 real seconds after world and collector setup; subsequent 10 seconds are warm execution.',
      gc: 'Natural Go GC remains enabled; mark-assist CPU seconds and completed-cycle pause totals may lag interval boundaries.',
    },
    notes: report.notes,
  };
}

function cpuSummary() {
  const report = read('cpu-profile-windows.json');
  assert.equal(report.windows?.length, 2, 'Expected startup and warm CPU profiles.');
  const profiles = report.windows.map((window, index) => {
    assert.equal(window.name, index === 0 ? 'startup-10s' : 'warm-10s');
    assert(window.seconds >= 10 && window.forwardedPackets > 0 && window.events > 0,
      'Incomplete CPU profile window.');
    const file = `${window.name}.cpu.pprof`;
    assert(fs.statSync(path.join(directory, file)).size > 0, `Missing profile: ${file}`);
    return { ...window, file, sha256: sha256(path.join(directory, file)) };
  });

  // Merge raw samples, not percentages; keep the two original windows as well.
  const combinedFile = 'full-20s.cpu.pprof';
  const combined = execFileSync('go', [
    'tool', 'pprof', '-proto', path.join(directory, 'packet.test.exe'),
    ...profiles.map(profile => path.join(directory, profile.file)),
  ], { windowsHide: true, maxBuffer: 32 * 1024 * 1024 });
  assert(combined.length > 0, 'Merged CPU profile is empty.');
  fs.writeFileSync(path.join(directory, combinedFile), combined, { flag: 'wx' });

  return {
    mode: 'cpu', profiles,
    combinedProfile: {
      file: combinedFile,
      sha256: sha256(path.join(directory, combinedFile)),
      modelWallSeconds: profiles.reduce((sum, profile) => sum + profile.seconds, 0),
      forwardedPackets: profiles.reduce((sum, profile) => sum + profile.forwardedPackets, 0),
      events: profiles.reduce((sum, profile) => sum + profile.events, 0),
    },
    definition: 'Separate profiled execution for CPU attribution. Profiled packet counts and elapsed durations are diagnostics; use runtime mode for throughput comparisons.',
    notes: report.notes,
  };
}

function coldSummary(metadata) {
  const bytes = fs.readFileSync(path.join(directory, 'run.log'));
  const encoding = bytes[0] === 0xff && bytes[1] === 0xfe ? 'utf16le' : 'utf8';
  const log = bytes.toString(encoding).replace(/^\uFEFF/, '');
  const rows = [...log.matchAll(/^BenchmarkPacketFlowColdCache(?:-\d+)?\s+(\d+)\s+([^\r\n]+)$/gm)];
  assert.equal(rows.length, 1, 'Expected one completed cold benchmark row.');
  const iterations = Number(rows[0][1]);
  assert.equal(iterations, metadata.fixedIterations, 'Cold iteration count mismatch.');
  const cells = rows[0][2].trim().split(/\s+/);
  assert.equal(cells.length % 2, 0, 'Unrecognized cold benchmark metrics.');
  const metrics = {};
  for (let index = 0; index < cells.length; index += 2) {
    const value = Number(cells[index]);
    assert(Number.isFinite(value) && value >= 0, 'Invalid cold benchmark metric.');
    metrics[cells[index + 1]] = value;
  }
  for (const unit of ['ns/op', 'B/op', 'allocs/op', 'MB/s']) assert(Number.isFinite(metrics[unit]), `Missing ${unit}.`);
  assert.equal(metrics['DATA/op'], 1);
  assert.equal(metrics['ACK/op'], 1);
  return {
    mode: 'cold', iterations, metrics, benchmarkRow: rows[0][0],
    definition: 'One 1024-byte DATA packet and its returning ACK through an established connection. Setup, handshake, validation and the prefaulted native 256 MiB data-cache displacement sweep are untimed. The sweep approximates cold data caches; it does not flush instruction caches.',
  };
}

if (mode === 'prepare') captureSources();
else if (mode === 'verify') verifySources();
else {
  const metadata = read('metadata.json');
  assert.equal(metadata.mode, mode, 'Metadata mode mismatch.');
  assert.equal(metadata.buildExitCode, 0, 'Build did not succeed.');
  assert.equal(metadata.runExitCode, 0, 'Measurement did not exit successfully.');
  if (mode !== 'cold') {
    const report = read(mode === 'runtime' ? 'runtime.json' : 'cpu-profile-windows.json');
    assert.equal(report.gomaxprocs, metadata.gomaxprocs, 'Actual GOMAXPROCS differs from the requested value.');
  }
  assert.equal(sha256(path.join(directory, 'packet.test.exe')), metadata.binarySHA256, 'Binary hash mismatch.');
  if (mode !== 'cold') assert.equal(sha256(path.join(directory, 'scenario.json')), metadata.scenarioSHA256, 'Scenario hash mismatch.');
  const summary = mode === 'runtime' ? runtimeSummary() : mode === 'cpu' ? cpuSummary() : coldSummary(metadata);
  summary.binarySHA256 = metadata.binarySHA256;
  summary.scenarioSHA256 = metadata.scenarioSHA256;
  summary.gomaxprocs = metadata.gomaxprocs;
  write('summary.json', summary);
  console.log(JSON.stringify(summary, null, 2));
}
