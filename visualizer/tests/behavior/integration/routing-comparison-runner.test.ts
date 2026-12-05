import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import {
  existsSync,
  mkdtempSync,
  readFileSync,
  readdirSync,
  rmSync,
  writeFileSync,
} from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';

const runner = fileURLToPath(new URL('../../../../scripts/compare-routing.mjs', import.meta.url));
// Every tracks this optional root tool; a clean main checkout intentionally omits it.
const runnerOptions = { skip: !existsSync(runner) && 'Root scripts are tracked only on every.' };
const run = (...args: string[]) => spawnSync(process.execPath, [runner, ...args], {
  encoding: 'utf8',
});

test('routing comparison documents its standalone CLI without requiring a build', runnerOptions, () => {
  const result = run('--help');

  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /--simulator <executable> --output <new directory>/);
  assert.match(result.stdout, /2333,2334,2335/);
  assert.match(result.stdout, /virtual duration/);
  assert.match(result.stdout, /--cases <id,id,...\|all>/);
  assert.match(result.stdout, /lvs-gridftp-burst-scaleout/);
  assert.match(result.stdout, /ipvs-rolling-update/);
  assert.match(result.stdout, /knapsacklb-noisy-neighbor/);
});

test('routing comparison refuses an existing result directory, including valid int64 boundary seeds', runnerOptions, t => {
  const directory = mkdtempSync(join(tmpdir(), 'routing-comparison-existing-'));
  t.after(() => rmSync(directory, { recursive: true, force: true }));

  const sentinel = join(directory, 'previous-experiment.txt');
  writeFileSync(sentinel, 'keep original results');

  const result = run(
    '--simulator', process.execPath,
    '--output', directory,
    '--seeds', '9223372036854775807,-9223372036854775808',
  );

  assert.equal(result.status, 1);
  assert.match(result.stderr, /Output already exists/);
  assert.equal(readFileSync(sentinel, 'utf8'), 'keep original results');
  assert.deepEqual(readdirSync(directory), ['previous-experiment.txt']);
});

test('routing comparison rejects malformed and overflowing seeds before writing artifacts', runnerOptions, t => {
  const directory = mkdtempSync(join(tmpdir(), 'routing-comparison-invalid-'));
  t.after(() => rmSync(directory, { recursive: true, force: true }));

  for (const seeds of ['', '2333,', '1.5', '1e3', '9223372036854775808', '-9223372036854775809']) {
    const result = run(
      '--simulator', process.execPath,
      '--output', join(directory, 'new'),
      '--seeds', seeds,
    );

    assert.equal(result.status, 1, seeds);
    assert.match(result.stderr, /seed|missing value/i, seeds);
  }

  assert.deepEqual(readdirSync(directory), []);
});

test('routing comparison rejects an unknown case before writing artifacts', runnerOptions, t => {
  const directory = mkdtempSync(join(tmpdir(), 'routing-comparison-case-'));
  t.after(() => rmSync(directory, { recursive: true, force: true }));

  const result = run(
    '--simulator', process.execPath,
    '--output', join(directory, 'new'),
    '--cases', 'missing-case',
  );

  assert.equal(result.status, 1);
  assert.match(result.stderr, /Unknown case ID: missing-case/);
  assert.deepEqual(readdirSync(directory), []);
});

test('routing comparison preserves partial artifacts and a failed summary when the executable rejects CLI arguments', runnerOptions, t => {
  const directory = mkdtempSync(join(tmpdir(), 'routing-comparison-failure-'));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  const output = join(directory, 'results');

  // Node is a real executable that rejects the simulator's -scenario flag.
  const result = run('--simulator', process.execPath, '--output', output);

  assert.equal(result.status, 1);
  assert.match(result.stderr, /CLI exit/);

  const summary = JSON.parse(readFileSync(join(output, 'summary.json'), 'utf8'));
  assert.equal(summary.status, 'failed');
  assert.equal(summary.series.length, 1);
  assert.equal(summary.series[0].status, 'failed');
  assert.deepEqual(summary.runs, []);
  assert.ok(readFileSync(join(output, summary.series[0].input), 'utf8').length > 0);

  const logs = readdirSync(join(output, 'logs'), { recursive: true });
  const stderr = logs.find(path => path.toString().endsWith('.stderr.txt'));
  assert.ok(stderr);
  assert.ok(readFileSync(join(output, 'logs', stderr.toString()), 'utf8').length > 0);
});
