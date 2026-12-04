import type { BackendCapacity } from '../src/scenarios/capacity.ts';
import type { ResolvedScenario, Scenario } from '../src/scenarios/types.ts';
import { resolveControlPlane } from '../src/scenarios/control-plane.ts';
import { resolveBackendProtection } from '../src/scenarios/protection.ts';

export function capacityFixture(): BackendCapacity {
  return {
    referenceMSSBytes: 1460,
    segmentsPerACK: 2,
    cpu: { segmentsPerSecond: 100, unlimited: false },
    data: { segmentsPerSecond: 200, unlimited: false },
    ack: { segmentsPerSecond: 300, unlimited: false },
    capacity: { segmentsPerSecond: 100, unlimited: false },
    meanCPUCostNanoseconds: { mean: 5, absoluteError: 0, method: 'fixed' },
    meanFromLBBitsPerSecond: { mean: 2400, absoluteError: 0.01, method: 'exact' },
    meanToLBBitsPerSecond: { mean: 1200, absoluteError: 0.02, method: 'quantile' },
  };
}

export function resolvedCapacityFixture(scenario: Scenario): ResolvedScenario {
  return {
    scenarioVersion: 2,
    fixed: {
      execution: scenario.fixed.execution,
      tcp: {},
      loadBalancer: scenario.fixed.loadBalancer,
      baseWeights: { policy: 'auto' },
      controlPlane: resolveControlPlane(scenario.fixed.controlPlane),
      networkDefaults: scenario.fixed.network.defaults,
      defaultStream: scenario.fixed.workload.defaults,
    },
    states: Object.entries(scenario.states).map(([at, state]) => ({
      atNanoseconds: at,
      loadBalancer: {},
      backends: state.resources.backends.map(backend => ({
        id: backend.id,
        weight: backend.weight ?? 1,
        weightDeclared: backend.weight != null,
        baseWeight: 0.37,
        capacity: capacityFixture(),
        protection: resolveBackendProtection(backend.protection),
      })),
      clientGroups: [],
      totalClients: 0,
    })),
    totalClients: 0,
  };
}
