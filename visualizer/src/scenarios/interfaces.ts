import type {
  ResolvedInterfacesConfig,
  Scenario,
  ScenarioInterfaceResourcePatch,
  ScenarioLinkConfig,
  ScenarioLoadBalancerState,
} from './types.ts';

// Every full state starts from its ingress and fixed network defaults. Interfaces
// have no independent travel or loss settings, and TX has no random link process.
export function resolveInterfaces(
  fixed: Scenario['fixed'], lb: ScenarioLoadBalancerState, path = 'loadBalancer.interfaces',
): ResolvedInterfacesConfig | undefined {
  if (fixed.loadBalancer.interfaceProfile !== 'separate') {
    for (const endpoint of [lb.interfaces?.client, lb.interfaces?.backend]) {
      for (const resource of [endpoint?.rx, endpoint?.tx]) {
        if (resource?.bandwidthBitsPerSecond != null || resource?.queueCapacity != null) {
          throw new Error(`${path}: requires the separate interface profile`);
        }
      }
    }
    return undefined;
  }
  const defaults = fixed.network.defaults;
  const tx: ScenarioLinkConfig = {
    bandwidthBitsPerSecond: defaults.bandwidthBitsPerSecond,
    queueCapacity: defaults.queueCapacity,
    queuePolicy: defaults.queuePolicy,
    congestionSojournThresholdNanoseconds: defaults.congestionSojournThresholdNanoseconds,
    congestionThresholdPercent: defaults.congestionThresholdPercent,
    congestionSignalProbability: defaults.congestionSignalProbability,
    packetTravelTimeNanoseconds: 0,
    lossRate: 0,
  };
  return {
    client: {
      rx: applyResource(lb.ingress, lb.interfaces?.client?.rx, `${path}.client.rx`),
      tx: applyResource(tx, lb.interfaces?.client?.tx, `${path}.client.tx`),
    },
    backend: {
      rx: applyResource(lb.ingress, lb.interfaces?.backend?.rx, `${path}.backend.rx`),
      tx: applyResource(tx, lb.interfaces?.backend?.tx, `${path}.backend.tx`),
    },
  };
}

function applyResource(
  base: ScenarioLinkConfig, patch: ScenarioInterfaceResourcePatch | undefined, path: string,
): ScenarioLinkConfig {
  const rate = patch?.bandwidthBitsPerSecond ?? base.bandwidthBitsPerSecond;
  const queue = patch?.queueCapacity ?? base.queueCapacity;
  if (BigInt(rate) <= 0n) throw new Error(`${path}.bandwidthBitsPerSecond: must be positive`);
  if (BigInt(queue) < 0n) throw new Error(`${path}.queueCapacity: must be nonnegative`);
  return { ...base, bandwidthBitsPerSecond: rate, queueCapacity: queue };
}
