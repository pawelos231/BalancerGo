// Run against an already started local Compose stack. Only runs created here
// are removed; existing Results and the database volume remain untouched.
import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { randomUUID } from 'node:crypto';

const base = (process.argv[2] || 'http://localhost:8081').replace(/\/$/, '');
const created = new Set();
const pause = milliseconds => new Promise(resolve => setTimeout(resolve, milliseconds));

async function request(path, method = 'GET', value) {
  const response = await fetch(`${base}${path}`, {
    method, signal: AbortSignal.timeout(30_000),
    headers: value === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: value === undefined ? undefined : JSON.stringify(value),
  });
  const text = await response.text();
  if (!response.ok) {
    const failure = new Error(`${method} ${path}: ${response.status} ${text}`);
    failure.status = response.status;
    throw failure;
  }
  return text ? JSON.parse(text) : null;
}

async function waitProgress(id, status) {
  const deadline = Date.now() + 30_000;
  while (Date.now() < deadline) {
    let progress;
    try {
      progress = await request(`/api/results/${id}/progress`);
    } catch (failure) {
      // HTTP admission can precede the model owner's recording Begin.
      if (failure.status !== 404) throw failure;
      await pause(30);
      continue;
    }
    if (progress.status === status) return progress;
    assert.notEqual(progress.status, 'error', progress.message);
    await pause(30);
  }
  throw new Error(`Timed out waiting for ${id}: ${status}`);
}

async function scenario(name) {
  const input = JSON.parse(await readFile(new URL(`../examples/scenarios/${name}.json`, import.meta.url), 'utf8'));
  input.fixed.execution.durationNanoseconds = 2_000_000_000;
  input.fixed.execution.speed = 0;
  input.fixed.execution.maxEvents = 1_000_000;
  // Keep smoke workloads short while retaining their different queue/CPU/loss
  // conditions. Capacity benchmarks use the unmodified preset configurations.
  input.fixed.workload.defaults.bytes = 32768;
  for (const state of Object.values(input.states)) {
    for (const group of state.workload.clientGroups) {
      group.count = Math.min(group.count, 32);
      group.stream = { ...group.stream, bytes: 32768 };
    }
  }
  return input;
}

const metrics = {
  limits: { maxHistorySamples: 5000, maxHistoryPayloadMiB: 8 },
  metricsConfigVersion: 1,
  history: {
    loadBalancer: {
      everyVirtualSeconds: 0.05,
      fields: ['txBytes', 'rxBytes', 'activeClients', 'droppedPacketsCPU', 'offeredPacketsCPU',
        'droppedPacketsNetwork', 'offeredPacketsNetwork'],
    },
  },
};

async function start(input, sampler = metrics) {
  const receipt = await request('/api/simulations', 'POST', { scenario: input, metricsConfig: sampler });
  created.add(receipt.runId);
  return receipt.runId;
}

async function stop(id, saveResults) {
  const url = new URL(base);
  url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:';
  url.pathname = '/ws';
  const socket = new WebSocket(url);
  const commandId = randomUUID();
  try {
    await new Promise((resolve, reject) => {
      const timer = setTimeout(() => reject(new Error('WebSocket open timed out')), 5000);
      socket.addEventListener('open', () => { clearTimeout(timer); resolve(); }, { once: true });
      socket.addEventListener('error', () => { clearTimeout(timer); reject(new Error('WebSocket failed')); }, { once: true });
      socket.addEventListener('close', () => { clearTimeout(timer); reject(new Error('WebSocket closed')); }, { once: true });
    });
    const acknowledgement = new Promise((resolve, reject) => {
      const timer = setTimeout(() => reject(new Error('Stop acknowledgement timed out')), 5000);
      socket.addEventListener('close', () => { clearTimeout(timer); reject(new Error('WebSocket closed before Stop acknowledgement')); }, { once: true });
      socket.addEventListener('message', event => {
        const frame = JSON.parse(event.data);
        if (frame.type !== 'commandResult' || frame.runId !== id || frame.commandId !== commandId) return;
        clearTimeout(timer);
        if (frame.status === 'applied') resolve();
        else reject(new Error(frame.error || 'Stop was rejected'));
      });
    });
    socket.send(JSON.stringify({ type: 'stopSimulation', runId: id, commandId, saveResults }));
    await acknowledgement;
    return await waitProgress(id, saveResults ? 'success' : 'cleared');
  } finally {
    socket.close();
  }
}

try {
  assert.equal((await request('/storage/status')).status, 'ready');
  for (const name of ['timeline-static', 'backend-cpu-bottleneck', 'lossy-access']) {
    const id = await start(await scenario(name));
    const progress = await waitProgress(id, 'success');
    const result = await request(`/api/results/${id}`);
    assert.equal(result.persistenceStatus, 'success');
    assert.equal(result.executionStatus, 'finished');
    assert.equal(typeof result.savedSamples, 'string');
    assert.ok(BigInt(result.savedSamples) > 0n);
    const rate = await request(`/api/results/${id}/metrics?endpointKind=loadBalancer&field=txBytes&mode=rate&maxPoints=20`);
    assert.ok(rate.points.length <= 20);
    assert.ok(rate.points.length > 0);
    const missing = await request(`/api/results/${id}/metrics?endpointKind=client&field=cwndBytes`);
    assert.equal(missing.reasonCode, 'endpointNotSelected');
    const phase = await request(`/api/results/${id}/percentiles?phase=payload`);
    assert.equal(typeof phase.count, 'string');
    console.log(`${name}: ${progress.savedSamples} records, ${result.executionStatus}, ${rate.points.length} rate points`);
  }

  // A budget reached below 1000 records must still flush its partial batch.
  const limited = structuredClone(metrics);
  limited.limits.maxHistorySamples = 10;
  limited.history.loadBalancer.everyVirtualSeconds = 0.001;
  const limitedID = await start(await scenario('timeline-static'), limited);
  const limitedProgress = await waitProgress(limitedID, 'success');
  assert.equal(limitedProgress.cutoff, true);
  assert.equal(limitedProgress.savedSamples, '10');
  assert.equal(limitedProgress.reservedSamples, '0');
  assert.equal(limitedProgress.bufferedBytes, '0');

  // The engine error remains a successfully persisted, visibly failed run.
  const failing = await scenario('timeline-static');
  failing.fixed.execution.maxEvents = 1;
  const failedID = await start(failing);
  await waitProgress(failedID, 'success');
  assert.equal((await request(`/api/results/${failedID}`)).executionStatus, 'failed');

  const running = await scenario('timeline-static');
  running.fixed.execution.durationNanoseconds = 60_000_000_000;
  running.fixed.execution.speed = 1;
  const savedID = await start(running);
  await waitProgress(savedID, 'writing');
  await stop(savedID, true);
  assert.equal((await request(`/api/results/${savedID}`)).executionStatus, 'stopped');
  const clearID = await start(running);
  await waitProgress(clearID, 'writing');
  await stop(clearID, false);
  const cleared = await fetch(`${base}/api/results/${clearID}`);
  assert.equal(cleared.status, 404);
  console.log('PASS: partial cutoff flush, controlled failure, Stop/save and Stop/clear');
} finally {
  const current = await fetch(`${base}/api/simulations/current`);
  if (current.ok) {
    const run = await current.json();
    if (created.has(run.runId)) await stop(run.runId, false);
  }
  for (const id of created) {
    const response = await fetch(`${base}/api/results/${id}`, { method: 'DELETE' });
    assert.ok(response.status === 204 || response.status === 404, `Cleanup failed for ${id}: ${response.status}`);
  }
}
