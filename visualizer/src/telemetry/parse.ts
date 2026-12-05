import type { SimulationSnapshot } from './types.ts';
import type { RoutingWeight } from '../topology/types.ts';
import { isExperimentContext } from '../experiment.ts';
import { isControlPlaneHistory, isControlPlaneSummary } from './control-plane.ts';
import { isAdmissionStats, isHalfOpenGauge } from './admission.ts';
import { validInterfaces } from '../topology/interfaces.ts';
import { linkStats } from './network-resources.ts';

function record(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === 'object' && !Array.isArray(value);
}

function validPublicationSequence(value: unknown): boolean {
  return typeof value === 'string' && value.length <= 20 && /^[1-9]\d*$/.test(value)
    && !/\D/.test(value)
    && BigInt(value) <= 18446744073709551615n;
}

// Live stages are numeric fractions; old recorded nominal weights belong only to Results.
export function isWeightStages(value: unknown): value is Pick<RoutingWeight, 'base' | 'proposed' | 'applied'> {
  return record(value) && !('effective' in value) && ['base', 'proposed', 'applied'].every(key => {
    const weight = value[key];
    return typeof weight === 'number' && Number.isFinite(weight) && weight >= 0 && weight <= 1;
  });
}

// Validate the envelope before enabling controls; individual resources are checked at hydration.
export function parseSnapshot(value: unknown, terminal = false): SimulationSnapshot {
  if (!record(value) || value.type !== 'simulationSnapshot'
    || value.snapshotVersion !== 1 || 'version' in value) {
    throw new Error('The server sent an unsupported simulation snapshot.');
  }
  const { simulation, topology } = value;
  if (!record(simulation) || !record(topology)) throw new Error('The live snapshot is incomplete.');
  const statuses = ['idle', 'running', 'finished', 'failed'];
  const validStatus = typeof simulation.status === 'string' && statuses.includes(simulation.status);
  const validAlgorithm = simulation.algorithm === 'roundRobin' || simulation.algorithm === 'weightedRoundRobin'
    || simulation.algorithm === 'leastConnections' || simulation.algorithm === 'weightedLeastConnections'
    || simulation.algorithm === 'powerOfTwoChoices' || simulation.algorithm === 'sourceHashing'
    || simulation.algorithm === 'flowHashing' || simulation.algorithm === 'consistentHashing'
    || simulation.algorithm === 'maglev' || simulation.algorithm === 'shortestExpectedDelay'
    || simulation.algorithm === 'neverQueue' || simulation.algorithm === 'random';
  const validRevision = typeof topology.revision === 'string' && /^(0|[1-9]\d*)$/.test(topology.revision);
  const validTime = typeof simulation.virtualTimeSeconds === 'number'
    && Number.isFinite(simulation.virtualTimeSeconds) && simulation.virtualTimeSeconds >= 0;
  const hasResources = Array.isArray(value.servers)
    && value.servers.every(server => record(server) && (server.admission === undefined || isAdmissionStats(server.admission))
      && (server.maxHalfOpen === undefined || isHalfOpenGauge(server.maxHalfOpen))
      && (server.peakHalfOpenConnections === undefined || isHalfOpenGauge(server.peakHalfOpenConnections)))
    && Array.isArray(topology.nodes) && Array.isArray(topology.links)
    && (topology.interfaces === undefined || topology.ingress === undefined
      && validInterfaces(topology.interfaces, resource => record(resource) && linkStats(resource.stats)))
    && topology.nodes.every(node => record(node)
      && (node.routingWeight === undefined || isWeightStages(node.routingWeight)));
  const hasRun = simulation.status === 'idle'
    || (typeof simulation.runId === 'string' && simulation.runId.length > 0);
  const validExperiment = simulation.status === 'idle'
    ? !('experiment' in simulation)
    : isExperimentContext(simulation.experiment);
  const validPublication = simulation.status === 'idle'
    ? !('publicationSequence' in simulation)
    : validPublicationSequence(simulation.publicationSequence);
  const validControl = (simulation.controlPlane === undefined || isControlPlaneSummary(simulation.controlPlane))
    && (simulation.controlPlaneHistory === undefined || terminal && simulation.controlPlane !== undefined
      && isControlPlaneHistory(simulation.controlPlaneHistory));
  if (!validStatus || !validAlgorithm || !validRevision || !validTime
    || !hasResources || !hasRun || !validExperiment || !validPublication || !validControl) {
    throw new Error('The live snapshot is incomplete.');
  }
  return value as unknown as SimulationSnapshot;
}
