import assert from 'node:assert/strict';
import test from 'node:test';
import { ResultsCollection } from '../../../src/results/collection.ts';
import { ResultsSession } from '../../../src/results/session.ts';
import { resultControlPlane } from '../../../src/results/presentation.ts';
import { parseSimulationEnded } from '../../../src/telemetry/lifecycle-parse.ts';
import { createResultJSONExport } from '../../../src/results/export.ts';
import { parseRunResultJSON } from '../../../src/results/validation.ts';
import { assembleRunResult } from '../../../src/results/assembly.ts';
import { controlHistory, controlSummary, latencyDiagnostics } from '../../control-plane-fixture.ts';
import { telemetryFrame, topologyDefinition } from '../../telemetry-fixture.ts';
import type { SimulationEnded } from '../../../src/telemetry/types.ts';

async function settle() {
  for (let step = 0; step < 8; step++) await Promise.resolve();
}

function terminal(reason: 'finished' | 'stopped', commandId?: string): SimulationEnded {
  const frame = telemetryFrame('1', 'run-1', 3, '2');
  frame.simulation.status = reason === 'stopped' ? 'running' : 'finished';
  frame.simulation.controlPlane = controlSummary();
  frame.simulation.controlPlaneHistory = controlHistory();
  return { type: 'simulationEnded', runId: 'run-1', reason, commandId,
    finalSnapshot: frame, topologyDefinition: topologyDefinition() };
}

// Fast completion and Stop-save both retain one terminal history; replay must not duplicate it.
test('terminal-only natural completion and Stop-save preserve exact diagnostics through Results and JSON', async () => {
  for (const reason of ['finished', 'stopped'] as const) {
    const collection = new ResultsCollection();
    const session = new ResultsSession(collection, { newId: () => 'controller-result' });
    const event = terminal(reason, reason === 'stopped' ? 'stop-save' : undefined);
    if (reason === 'stopped') session.requestStop({ runId: 'run-1', commandId: 'stop-save' }, 'save');
    const parsed = parseSimulationEnded(event);
    collection.definition(parsed.sample!.definition, 100, true);
    collection.snapshot(parsed.sample!.snapshot, 100, true);
    session.receiveEnd(parsed.event, 100);
    session.receiveEnd(parsed.event, 101);
    await settle();

    const result = session.state.candidates[0];
    assert.ok(result, reason);
    assert.equal(result.collection.samples.length, 1);
    assert.deepEqual(resultControlPlane(result)?.history, controlHistory());
    const download = createResultJSONExport(result);
    const restored = parseRunResultJSON(await download.blob.text());
    assert.equal(resultControlPlane(restored)?.summary.completedDecisions, '9007199254740993');
    assert.equal(resultControlPlane(restored)?.history!.records[1].source.reportSequence, '9007199254740993');
    session.dispose();
  }
});

// A regular summary has its own publication; history is collected once at the later terminal identity.
test('terminal history does not duplicate into ordinary samples and Stop-clear discards it', async () => {
  const collection = new ResultsCollection();
  const session = new ResultsSession(collection);
  const regular = telemetryFrame();
  regular.simulation.controlPlane = controlSummary();
  collection.snapshot(regular, 90);
  const parsed = parseSimulationEnded(terminal('stopped', 'clear-1'));
  session.requestStop({ runId: 'run-1', commandId: 'clear-1' }, 'clear');
  collection.snapshot(parsed.sample!.snapshot, 100, true);
  assert.equal(collection.get('run-1')!.samples[0].snapshot.simulation.controlPlaneHistory, undefined);
  assert.equal(collection.get('run-1')!.samples[1].snapshot.simulation.controlPlaneHistory!.records.length, 2);
  session.receiveEnd(parsed.event, 100);
  await settle();
  assert.equal(collection.get('run-1'), undefined);
  assert.equal(session.state.candidates.length, 0);
  session.dispose();
});

// Reserved terminal capacity can save a full ring; exceeding the hard budget remains visible.
test('bounded diagnostic history obeys terminal collection reserve and hard-budget reporting', () => {
  const frame = terminal('finished').finalSnapshot!;
  const record = controlHistory().records[0];
  frame.simulation.controlPlaneHistory!.records = Array.from({ length: 256 }, (_, index) => ({
    ...record, sequence: String(index + 1), virtualTimeSeconds: index / 100,
    backendId: `backend-${'x'.repeat(200)}`,
  }));
  const reserved = new ResultsCollection({ byteBudget: 300_000, terminalReserveBytes: 250_000 });
  assert.equal(reserved.snapshot(frame, 100, true), true);
  assert.equal(reserved.get('run-1')!.limits.terminalSnapshotDropped, false);

  const limited = new ResultsCollection({ byteBudget: 12_000, terminalReserveBytes: 8_000 });
  assert.equal(limited.snapshot(frame, 100, true), false);
  assert.equal(limited.get('run-1')!.limits.terminalSnapshotDropped, true);
  assert.equal(limited.get('run-1')!.limits.droppedSamples, 1);
  assert.ok(limited.usage.serializedBytes <= limited.usage.byteBudget);
});

test('old Results omit diagnostics while malformed or nonterminal history is rejected', () => {
  const collection = new ResultsCollection();
  const frame = telemetryFrame();
  collection.snapshot(frame, 100, true);
  const old = assembleRunResult(collection.get('run-1')!, {
    id: 'old-result', completion: { reason: 'finished', receivedAt: 200 },
  });
  assert.equal(resultControlPlane(parseRunResultJSON(JSON.stringify(old))), undefined);

  const malformed = JSON.parse(JSON.stringify(old));
  malformed.collection.samples[0].snapshot.simulation.controlPlane = controlSummary();
  malformed.collection.samples[0].snapshot.simulation.controlPlaneHistory = controlHistory();
  malformed.collection.samples[0].snapshot.simulation.controlPlaneHistory.records.push(
    ...Array(256).fill(controlHistory().records[0]),
  );
  assert.throws(() => parseRunResultJSON(JSON.stringify(malformed)), /controlPlaneHistory/);
  malformed.collection.samples[0].snapshot.simulation.controlPlaneHistory = controlHistory();
  malformed.collection.terminalPublicationSequence = null;
  assert.throws(() => parseRunResultJSON(JSON.stringify(malformed)), /terminal control history/);
});

test('saved Results preserve a dedicated latency source without converting it to health evidence', async () => {
  const collection = new ResultsCollection();
  const frame = telemetryFrame();
  const diagnostics = latencyDiagnostics();
  frame.simulation.controlPlane = diagnostics.summary;
  frame.simulation.controlPlaneHistory = diagnostics.history;
  collection.snapshot(frame, 100, true);
  const result = assembleRunResult(collection.get('run-1')!, {
    id: 'latency-result', completion: { reason: 'finished', receivedAt: 200 },
  });
  const restored = parseRunResultJSON(await createResultJSONExport(result).blob.text());
  assert.deepEqual(resultControlPlane(restored)?.history, diagnostics.history);
  assert.equal(resultControlPlane(restored)?.history!.records[1].source.kind, 'latency-probe');
});
