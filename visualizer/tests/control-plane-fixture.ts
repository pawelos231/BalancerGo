import type {
  ControlPlaneDiagnostics, ControlPlaneHistory, ControlPlaneSummary,
} from '../src/telemetry/control-plane.ts';

export function controlSummary(): ControlPlaneSummary {
  return {
    policy: 'load-feedback', decisionClock: 'virtual', decisionIntervalSeconds: 0,
    reportIntervalSeconds: 0.5, freshnessWindowSeconds: 5,
    completedDecisions: '9007199254740993', changedDecisions: '2', rejectedBatches: '0',
    cpuAdmissionDrops: '0', healthTransitions: '0', drainTransitions: '1',
    lastReadAtSeconds: 2.1, lastApplyAtSeconds: 2.1,
  };
}

// Two chronological records show a configured base followed by a delivered load correction.
export function controlHistory(): ControlPlaneHistory {
  return {
    capacity: 256, droppedRecordCount: '0',
    records: [
      {
        sequence: '1', virtualTimeSeconds: 0, configurationRevision: '1', policy: 'load-feedback',
        reason: 'initial', source: { kind: 'configuration' },
        backendId: 'srv', nodeLifetime: '7', baseRevision: '1', weights: { base: 1, proposed: 1, applied: 1 },
      },
      {
        sequence: '2', virtualTimeSeconds: 2.1, configurationRevision: '3', policy: 'load-feedback',
        reason: 'load-feedback',
        source: {
          kind: 'resourceReport', reportSequence: '9007199254740993',
          measuredAtSeconds: 2, ageSeconds: 0.1, loadPressure: 0.9,
        },
        backendId: 'srv', nodeLifetime: '7', baseRevision: '2', weights: { base: 1, proposed: 0.4, applied: 0 },
      },
    ],
  };
}

export function controlDiagnostics(): ControlPlaneDiagnostics {
  return {
    summary: controlSummary(), history: controlHistory(),
    backend: {
      backendId: 'srv', nodeLifetime: '7', baseRevision: '2', weights: { base: 1, proposed: 0.4, applied: 0 },
      observedHealthy: true, draining: true,
      probe: {
        attemptCount: '2', replyCount: '2', timeoutCount: '0', hasResult: true, hasResponse: true, fresh: true,
        lastAttemptAtSeconds: 2, lastResultAtSeconds: 2.002, lastReplyAtSeconds: 2.002,
        lastResponseTimeSeconds: 0, ageSeconds: 0.098, lastResultSucceeded: true,
      },
      report: {
        hasReport: true, fresh: true, sequence: '9007199254740993', windowStartSeconds: 1.5,
        measuredAtSeconds: 2, deliveredAtSeconds: 2.001, ageSeconds: 0.1, loadPressure: 0.9,
        cpuUtilization: 0.9, cpuQueueOccupancy: 0.2, returnQueueOccupancy: 0,
        cpuQueueRejectionFraction: 0, returnQueueRejectionFraction: 0,
      },
    },
  };
}
