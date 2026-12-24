import assert from 'node:assert/strict';
import test from 'node:test';
import {
  isControlPlaneDiagnostics, isControlPlaneHistory, isControlPlaneSummary,
} from '../../../src/telemetry/control-plane.ts';
import { parseSnapshot } from '../../../src/telemetry/parse.ts';
import { parseFinalSample } from '../../../src/telemetry/lifecycle-parse.ts';
import { parseInspection } from '../../../src/telemetry/inspection.ts';
import { controlSource, controlReason } from '../../../src/components/control-plane-presentation.ts';
import { controlDiagnostics, controlHistory, controlSummary, latencyDiagnostics } from '../../control-plane-fixture.ts';
import { telemetryFrame, topologyDefinition } from '../../telemetry-fixture.ts';

// Measured zero is usable; raw utilization/queue ratios can exceed one after a capacity change.
test('controller diagnostics preserve exact counters, missing values and overfull raw queue measurements', () => {
  const diagnostics = controlDiagnostics();
  diagnostics.backend!.report.cpuUtilization = 1.2;
  diagnostics.backend!.report.cpuQueueOccupancy = 2;
  diagnostics.backend!.report.returnQueueOccupancy = 1.5;
  assert.equal(isControlPlaneSummary(diagnostics.summary), true);
  assert.equal(isControlPlaneHistory(diagnostics.history), true);
  assert.equal(isControlPlaneDiagnostics(diagnostics), true);

  // Custom policy intent may be absent; the owner still records an accepted weight change.
  diagnostics.history.records[1].reason = 'proposal-changed';
  assert.equal(isControlPlaneDiagnostics(diagnostics), true);
  assert.equal(controlReason('proposal-changed'), 'Proposed weight changed');

  diagnostics.backend!.probe = {
    attemptCount: '1', replyCount: '0', timeoutCount: '0',
    hasResult: false, hasResponse: false, fresh: false,
  };
  diagnostics.backend!.report = { hasReport: false, fresh: false };
  assert.equal(isControlPlaneDiagnostics(diagnostics), true);
});

// Reject oversized/reordered histories and partial identities rather than displaying misleading rows.
test('controller validators reject malformed bounds, reasons, source fields and backend lifetimes', () => {
  const summary = controlSummary();
  for (const malformed of [
    { ...summary, completedDecisions: 3 }, { ...summary, completedDecisions: '01' },
    { ...summary, rejectedBatches: '18446744073709551616' },
    { ...summary, decisionClock: ['virtual'] }, { ...summary, records: [] },
  ]) assert.equal(isControlPlaneSummary(malformed), false);

  const history = controlHistory();
  for (const malformed of [
    { ...history, capacity: 512 },
    { ...history, records: Array(257).fill(history.records[0]) },
    { ...history, records: [...history.records].reverse() },
    { ...history, records: [history.records[0], history.records[0]] },
    { ...history, records: [{ ...history.records[0], weights: undefined }] },
    { ...history, records: [{ ...history.records[0], reason: 'invented' }] },
    { ...history, records: [{ ...history.records[0], source: { kind: 'configuration', ageSeconds: 0 } }] },
    { ...history, records: [{ ...history.records[0], source: { kind: 'probe', probeReplyCount: '1' } }] },
  ]) assert.equal(isControlPlaneHistory(malformed), false);

  for (const ratio of ['loadPressure', 'cpuQueueRejectionFraction', 'returnQueueRejectionFraction'] as const) {
    const diagnostics = controlDiagnostics();
    diagnostics.backend!.report[ratio] = 1.1;
    assert.equal(isControlPlaneDiagnostics(diagnostics), false, ratio);
  }
  const replaced = controlDiagnostics();
  replaced.backend!.nodeLifetime = '8';
  assert.equal(isControlPlaneDiagnostics(replaced), false);
});

// Ordinary frames contain scalars only; Stop's terminal sample may still have status running.
test('history is accepted only by terminal parsing or selected inspection, with old frames still valid', () => {
  const frame = telemetryFrame('1', 'run-1', 3, '2');
  frame.simulation.controlPlane = controlSummary();
  assert.equal(parseSnapshot(frame), frame);
  frame.simulation.controlPlaneHistory = controlHistory();
  assert.throws(() => parseSnapshot(frame), /incomplete/);
  assert.ok(parseFinalSample('run-1', frame, topologyDefinition()));

  const inspection = {
    type: 'inspectionSnapshot', runId: 'run-1', requestId: 'inspect-1', sampleSequence: '2',
    virtualTimeSeconds: 3, target: { kind: 'backend', id: 'srv' }, status: 'ready',
    data: { totalClients: 0, offset: 0, limit: 0, hasMore: false, controlPlane: controlDiagnostics() },
  };
  assert.ok(parseInspection(inspection));
  inspection.data.controlPlane.history.records[0].nodeLifetime = '8';
  assert.throws(() => parseInspection(inspection), /invalid inspection/);

  assert.ok(parseSnapshot(telemetryFrame()));
  assert.ok(parseFinalSample('run-1', telemetryFrame(), topologyDefinition()));
});

// A configured change has no fake zero RTT; an actual zero reply remains explicit.
test('controller source labels distinguish absent measurements, zero RTT and timeout feedback', () => {
  assert.equal(controlSource({ kind: 'configuration' }), 'Configuration');
  assert.match(controlSource({ kind: 'probe', probeReplyCount: '1', probeTimeoutCount: '0',
    measuredAtSeconds: 0, ageSeconds: 0, responseTimeSeconds: 0, timedOut: false }), /RTT 0 ms/);
  assert.match(controlSource({ kind: 'probe', probeReplyCount: '0', probeTimeoutCount: '1',
    measuredAtSeconds: 1, ageSeconds: 0.5, timedOut: true }), /timeout.*age 0.5 s/);
  assert.equal(controlSource({ kind: 'resourceReport' }), 'Resource pressure unavailable');
  assert.equal(controlReason('health-unhealthy'), 'Probe health excluded backend');
});

test('latency diagnostics keep health evidence separate and accept older inspections without a latency cache', () => {
  const diagnostics = latencyDiagnostics();
  assert.equal(isControlPlaneDiagnostics(diagnostics), true);
  assert.equal(diagnostics.backend!.observedHealthy, true);
  assert.equal(diagnostics.backend!.probe.timeoutCount, '0');
  assert.equal(diagnostics.backend!.latencyProbe!.timeoutCount, '1');
  assert.match(controlSource(diagnostics.history.records[1].source), /^Latency probe timeout/);
  assert.match(controlSource({ kind: 'probe', probeReplyCount: '1', probeTimeoutCount: '0',
    measuredAtSeconds: 0, ageSeconds: 0, responseTimeSeconds: 0, timedOut: false }), /^Health probe RTT 0 ms/);

  delete diagnostics.backend!.latencyProbe;
  assert.equal(isControlPlaneDiagnostics(diagnostics), true);
  assert.equal(isControlPlaneDiagnostics(controlDiagnostics()), true);

  for (const invalid of [null, {}, { ...latencyDiagnostics().backend!.latencyProbe!, timeoutCount: 1 }]) {
    const malformed = structuredClone(diagnostics);
    Object.assign(malformed.backend!, { latencyProbe: invalid });
    assert.equal(isControlPlaneDiagnostics(malformed), false);
  }
  for (const source of [
    { kind: 'latency-probe', probeReplyCount: '0' },
    { ...latencyDiagnostics().history.records[1].source, reportSequence: '1' },
    { ...latencyDiagnostics().history.records[1].source, responseTimeSeconds: 0 },
  ]) {
    const malformed = latencyDiagnostics();
    Object.assign(malformed.history.records[1], { source });
    assert.equal(isControlPlaneDiagnostics(malformed), false);
  }
});
