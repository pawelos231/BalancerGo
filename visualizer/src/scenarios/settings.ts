import type {
  ResolvedLinks,
  ScenarioExecution,
  ScenarioLinkConfig,
  ScenarioStream,
  NullablePatch,
  ScenarioEndpointNetwork,
  ScenarioHostPatch,
  ScenarioLinkPatch,
  ScenarioNetworkConfig,
  ScenarioStreamPatch,
} from './types.ts';
import { validateID } from './identity.ts';
import { INT64_MAX } from './values.ts';
import type { RandomProfile } from './randomness.ts';
import {
  validateHostAvailability, validateLinkRandomness, validateStreamRandomness,
  validateInitialProfileSelection,
  type RandomDefinitions,
} from './runtime-randomness.ts';

// Check virtual run limits separately from real-time playback and UI refreshes.
export function validateExecution(config: ScenarioExecution, path: string): void {
  if (BigInt(config.durationNanoseconds) <= 0n) {
    throw new Error(`${path}.durationNanoseconds: must be positive`);
  }
  if (BigInt(config.snapshotIntervalNanoseconds) <= 0n) {
    throw new Error(`${path}.snapshotIntervalNanoseconds: must be positive`);
  }
  if (!Number.isFinite(config.speed) || config.speed < 0) {
    throw new Error(`${path}.speed: must be finite and nonnegative`);
  }
  if (BigInt(config.maxEvents) <= 0n) {
    throw new Error(`${path}.maxEvents: must be positive`);
  }

  // Go also uses floating-point arithmetic for playback duration, not event timestamps.
  const pacedDuration = Number(config.durationNanoseconds) / config.speed;
  if (config.speed > 0 && pacedDuration >= Number(INT64_MAX)) {
    throw new Error(`${path}: paced duration exceeds time.Duration range`);
  }
}

// A link's limits apply to one direction; zero queue slots still permit active transmission.
export function validateLink(config: ScenarioLinkConfig, path: string, definitions: RandomDefinitions = {}): void {
  if (BigInt(config.bandwidthBitsPerSecond) <= 0n) {
    throw new Error(`${path}.bandwidthBitsPerSecond: must be positive`);
  }
  if (BigInt(config.packetTravelTimeNanoseconds) < 0n) {
    throw new Error(`${path}.packetTravelTimeNanoseconds: must be nonnegative`);
  }
  if (BigInt(config.queueCapacity) < 0n) {
    throw new Error(`${path}.queueCapacity: must be nonnegative`);
  }

  validateFraction(config.lossRate, 1, `${path}.lossRate`);
  const policy = config.queuePolicy ?? '';
  if (policy !== '' && policy !== 'tailDrop' && policy !== 'threshold' && policy !== 'sojournThreshold') {
    throw new Error(`${path}.queuePolicy: must be tailDrop, threshold or sojournThreshold`);
  }
  const sojournThreshold = BigInt(config.congestionSojournThresholdNanoseconds ?? 0);
  if (sojournThreshold < 0n || (policy === 'sojournThreshold' && sojournThreshold === 0n)) {
    throw new Error(`${path}.congestionSojournThresholdNanoseconds: must be nonnegative and positive for sojournThreshold`);
  }
  validateFraction(config.congestionThresholdPercent ?? 0, 100, `${path}.congestionThresholdPercent`);
  validateFraction(config.congestionSignalProbability ?? 0, 1, `${path}.congestionSignalProbability`);
  validateLinkRandomness(config, definitions, path);
}

// Configured capacity accrues at zero cost; positive cost also bounds waiting time.
export function validateHost(
  config: ScenarioHostPatch | undefined,
  duration: bigint,
  path: string,
  profiles: Record<string, RandomProfile> = {},
): void {
  const cores = BigInt(config?.cores ?? 1);
  const cost = BigInt(config?.packetProcessingTimeNanoseconds ?? 0);
  const queue = BigInt(config?.queueCapacity ?? 1024);
  const reference = config?.packetProcessingTimeProfile;

  if (reference != null) {
    const referencePath = `${path}.packetProcessingTimeProfile`;
    if (config?.packetProcessingTimeNanoseconds != null) {
      throw new Error(`${referencePath}: choose either a scalar processing time or a profile`);
    }
    if (!Object.prototype.hasOwnProperty.call(profiles, reference)) {
      throw new Error(`${referencePath}: unknown random profile ${JSON.stringify(reference)}`);
    }
    if (profiles[reference].unit !== 'nanoseconds') {
      throw new Error(`${referencePath}: CPU processing profile must use nanoseconds`);
    }
  }

  if (cores < 1n || cores > 1024n) {
    throw new Error(`${path}.cores: must be in 1..1024`);
  }
  if (cost < 0n) {
    throw new Error(`${path}.packetProcessingTimeNanoseconds: must be nonnegative`);
  }
  if (queue < 0n || queue > 1_000_000n) {
    throw new Error(`${path}.queueCapacity: must be in 0..1000000`);
  }

  // Availability limits can queue packets even when processing itself takes 0ns.
  const hasQueue = cost > 0n || reference != null || config?.availability != null;
  const maximumParallelWork = hasQueue && queue > cores ? queue : cores;
  if (duration > 0n && maximumParallelWork > INT64_MAX / duration) {
    throw new Error(`${path}: cores or queue capacity are too large for this duration`);
  }
  validateHostAvailability(config ?? {}, profiles, path);
}

// Validate named patches even when no endpoint currently selects them.
export function validateProfiles(
  config: ScenarioNetworkConfig,
  path: string,
  definitions: RandomDefinitions = {},
): Map<string, ScenarioLinkPatch> {
  const profiles = new Map<string, ScenarioLinkPatch>();

  config.profiles.forEach((profile, index) => {
    const profilePath = `${path}.profiles[${index}]`;
    validateID(profile.id, `${profilePath}.id`);
    if (profiles.has(profile.id)) {
      throw new Error(`${profilePath}.id: duplicate profile ${JSON.stringify(profile.id)}`);
    }

    validateLink(applyLinkPatch(config.defaults, profile.config), `${profilePath}.config`, definitions);
    profiles.set(profile.id, profile.config);
  });
  return profiles;
}

// Inherit both directions, apply a selected profile, then apply directional patches.
export function resolveNetwork(
  base: ResolvedLinks,
  input: ScenarioEndpointNetwork,
  profiles: Map<string, ScenarioLinkPatch>,
  path: string,
  definitions: RandomDefinitions = {},
): ResolvedLinks {
  let toLoadBalancer = { ...base.toLoadBalancer };
  let fromLoadBalancer = { ...base.fromLoadBalancer };

  if (input.profile) {
    const profile = profiles.get(input.profile);
    if (profile === undefined) {
      throw new Error(`${path}.profile: unknown profile ${JSON.stringify(input.profile)}`);
    }
    toLoadBalancer = applyLinkPatch(toLoadBalancer, profile);
    fromLoadBalancer = applyLinkPatch(fromLoadBalancer, profile);
  }

  const selection = input.profile ? undefined : input.initialProfileSelection ?? base.initialProfileSelection;
  let candidates: ResolvedLinks['initialProfileCandidates'];

  // An override must validate inherited classes too, preserving the group's patches.
  if (selection) {
    validateInitialProfileSelection({ ...input, initialProfileSelection: selection },
      [...profiles].map(([id, config]) => ({ id, config })), definitions, path);
    const inherited = !input.initialProfileSelection && base.initialProfileCandidates;
    candidates = selection.profiles.map((name, index) => {
      const selected = profiles.get(name)!;
      const prior = inherited ? inherited[index] : {
        toLoadBalancer: applyLinkPatch(toLoadBalancer, selected),
        fromLoadBalancer: applyLinkPatch(fromLoadBalancer, selected),
      };
      const candidate = {
        toLoadBalancer: applyLinkPatch(prior.toLoadBalancer, input.toLoadBalancer),
        fromLoadBalancer: applyLinkPatch(prior.fromLoadBalancer, input.fromLoadBalancer),
      };
      validateLink(candidate.toLoadBalancer,
        `${path}.initialProfileSelection.${name}.toLoadBalancer`, definitions);
      validateLink(candidate.fromLoadBalancer,
        `${path}.initialProfileSelection.${name}.fromLoadBalancer`, definitions);
      return candidate;
    });
  }

  toLoadBalancer = applyLinkPatch(toLoadBalancer, input.toLoadBalancer);
  fromLoadBalancer = applyLinkPatch(fromLoadBalancer, input.fromLoadBalancer);
  validateLink(toLoadBalancer, `${path}.toLoadBalancer`, definitions);
  validateLink(fromLoadBalancer, `${path}.fromLoadBalancer`, definitions);
  return {
    toLoadBalancer, fromLoadBalancer,
    ...(selection ? {
      initialProfileSelection: { ...selection, profiles: [...selection.profiles] },
      initialProfileCandidates: candidates,
    } : {}),
  };
}

// Null and omitted fields inherit; an explicit zero replaces the inherited value.
export function applyLinkPatch(base: ScenarioLinkConfig, patch: ScenarioLinkPatch): ScenarioLinkConfig {
  if (patch.packetTravelTimeProfile != null) {
    validateID(patch.packetTravelTimeProfile, 'packetTravelTimeProfile');
    if (patch.packetTravelTimeNanoseconds != null) {
      throw new Error('packetTravelTimeProfile: cannot be combined with a scalar travel time');
    }
  }
  const result = { ...base, ...suppliedValues(patch) };
  if (patch.packetTravelTimeProfile != null) result.packetTravelTimeNanoseconds = 0;
  else if (patch.packetTravelTimeNanoseconds != null) delete result.packetTravelTimeProfile;
  return result;
}

// Keep bytes=-1 until the final client patch, so its packet count still determines its payload.
export function applyStreamPatch(base: ScenarioStream, patch: ScenarioStreamPatch, path = 'stream'): ScenarioStream {
  const result = { ...base, ...suppliedValues(patch) };
  // A newly selected scalar/profile replaces the inherited form, not just its value.
  const pairs = [
    ['bytes', 'bytesProfile'],
    ['packetGapNanoseconds', 'packetGapProfile'],
    ['holdOpenNanoseconds', 'holdOpenProfile'],
    ['disconnectAfterNanoseconds', 'disconnectAfterProfile'],
  ] as const;
  for (const [scalar, profile] of pairs) {
    if (patch[profile] != null) validateID(patch[profile], `${path}.${profile}`);
    if (patch[scalar] != null && patch[profile] != null) {
      throw new Error(`${path}.${profile}: cannot be combined with ${scalar}`);
    }
    if (patch[profile] != null) result[scalar] = 0;
    else if (patch[scalar] != null) delete result[profile];
  }
  return result;
}

// Packet count is a 1024-byte payload unit, independent of the configured MSS.
export function validateStream(
  config: ScenarioStream,
  path: string,
  profiles: RandomDefinitions = {},
  bindProfiles = true,
): void {
  const packets = BigInt(config.packets);
  let bytes = BigInt(config.bytes);

  if (packets < 0n) {
    throw new Error(`${path}.packets: must be nonnegative`);
  }
  if (bytes < -1n) {
    throw new Error(`${path}.bytes: must be -1 or nonnegative`);
  }
  if (BigInt(config.packetGapNanoseconds) < 0n) {
    throw new Error(`${path}.packetGapNanoseconds: must be nonnegative`);
  }

  if (bytes === -1n) {
    if (packets > INT64_MAX / 1024n) {
      throw new Error(`${path}.packets: stream size overflows int`);
    }
    bytes = packets * 1024n;
  }
  if (bytes > INT64_MAX - 40n) {
    throw new Error(`${path}.bytes: stream exceeds the simplified transport's range`);
  }
  validateStreamRandomness(config, profiles, path, bindProfiles);
}

// Dropping nulls matches Go pointer patches without changing the supplied object.
function suppliedValues<T>(patch: NullablePatch<T>): Partial<T> {
  return Object.fromEntries(Object.entries(patch).filter(([, value]) => value != null)) as Partial<T>;
}

function validateFraction(value: number, maximum: number, path: string): void {
  if (!Number.isFinite(value) || value < 0 || value > maximum) {
    throw new Error(`${path}: must be finite and in 0..${maximum}`);
  }
}
