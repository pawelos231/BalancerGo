import { validateID } from './identity.ts';
import type { RandomProfile, RandomUnit } from './randomness.ts';
import type {
  ExactInteger, ScenarioBackendAvailability, ScenarioEndpointNetwork, ScenarioHostPatch,
  ScenarioLinkConfig, ScenarioNetworkConfig, ScenarioSourceActivity, ScenarioStream,
} from './types.ts';
import { INT64_MAX } from './values.ts';

export type RandomDefinitions = Readonly<Record<string, RandomProfile>>;

// Validate the whole support, rather than hoping an invalid outcome is never drawn.
export function validateRandomBinding(
  name: string | null | undefined,
  unit: RandomUnit,
  minimum: bigint,
  maximum: bigint,
  definitions: RandomDefinitions,
  path: string,
): void {
  if (name == null || name === '') return;
  validateID(name, path);
  if (!Object.prototype.hasOwnProperty.call(definitions, name)) {
    throw new Error(`${path}: unknown random profile ${JSON.stringify(name)}`);
  }
  const definition = definitions[name];
  if (definition.unit !== unit) throw new Error(`${path}: random profile must use ${unit}`);

  const bounds = integerBounds(definition);
  if (bounds.minimum < minimum || bounds.maximum > maximum) {
    throw new Error(`${path}: sampled values must be in ${minimum}..${maximum}`);
  }
}

// A scalar and a profile are two forms of the same setting. Scalar zero is the
// omitted Go value, so a profile can coexist with zero in a complete DTO.
export function validateDurationChoice(
  scalar: ExactInteger | null | undefined,
  reference: string | null | undefined,
  definitions: RandomDefinitions,
  path: string,
  minimum = 0n,
): void {
  const value = BigInt(scalar ?? 0);
  if (reference) {
    if (value !== 0n) throw new Error(`${path}: choose a scalar duration or a random profile`);
    validateRandomBinding(reference, 'nanoseconds', minimum, INT64_MAX, definitions, `${path}Profile`);
  } else if (value < minimum) {
    throw new Error(`${path}: must be at least ${minimum} nanoseconds`);
  }
}

export function validateLinkRandomness(config: ScenarioLinkConfig, definitions: RandomDefinitions, path: string): void {
  validateDurationChoice(config.packetTravelTimeNanoseconds, config.packetTravelTimeProfile, definitions,
    `${path}.packetTravelTime`, 0n);

  const bandwidth = config.bandwidthProcess;
  if (bandwidth && !emptyProcess(bandwidth)) {
    validateRandomBinding(bandwidth.valueProfile, 'bitsPerSecond', 1n, BigInt(config.bandwidthBitsPerSecond),
      definitions, `${path}.bandwidthProcess.valueProfile`);
    if (!bandwidth.valueProfile) throw new Error(`${path}.bandwidthProcess.valueProfile: is required`);
    validateDurationChoice(bandwidth.intervalNanoseconds, bandwidth.intervalProfile, definitions,
      `${path}.bandwidthProcess.interval`, 1n);
  }

  const loss = config.lossProcess;
  if (loss && !emptyProcess(loss)) {
    fraction(loss.goodLossRate, `${path}.lossProcess.goodLossRate`);
    fraction(loss.badLossRate, `${path}.lossProcess.badLossRate`);
    validateDurationChoice(loss.goodDurationNanoseconds, loss.goodDurationProfile, definitions,
      `${path}.lossProcess.goodDuration`, 1n);
    validateDurationChoice(loss.badDurationNanoseconds, loss.badDurationProfile, definitions,
      `${path}.lossProcess.badDuration`, 1n);
  }

  const duplication = config.duplication;
  if (duplication) {
    fraction(duplication.probability, `${path}.duplication.probability`);
    validateDurationChoice(duplication.delayNanoseconds, duplication.delayProfile, definitions,
      `${path}.duplication.delay`);
  }
}

export function validateHostAvailability(config: ScenarioHostPatch, definitions: RandomDefinitions, path: string): void {
  const availability = config.availability;
  if (!availability) return;
  const limitedCores = BigInt(availability.limitedCores);
  if (limitedCores < 0n || limitedCores > BigInt(config.cores ?? 1)) {
    throw new Error(`${path}.availability.limitedCores: must be in 0..cores`);
  }
  validateDurationChoice(availability.availableForNanoseconds, availability.availableForProfile, definitions,
    `${path}.availability.availableFor`, 1n);
  validateDurationChoice(availability.limitedForNanoseconds, availability.limitedForProfile, definitions,
    `${path}.availability.limitedFor`, 1n);
}

export function validateBackendAvailability(
  availability: ScenarioBackendAvailability | null | undefined,
  definitions: RandomDefinitions,
  path: string,
): void {
  if (!availability) return;
  if (availability.group) validateID(availability.group, `${path}.group`);
  validateDurationChoice(availability.upForNanoseconds, availability.upForProfile, definitions, `${path}.upFor`, 1n);
  validateDurationChoice(availability.downForNanoseconds, availability.downForProfile, definitions, `${path}.downFor`, 1n);
}

export function validateStreamRandomness(config: ScenarioStream, definitions: RandomDefinitions, path: string): void {
  if (config.bytesProfile) {
    if (BigInt(config.bytes) !== 0n && BigInt(config.bytes) !== -1n) {
      throw new Error(`${path}.bytesProfile: choose a scalar payload or a random profile`);
    }
    validateRandomBinding(config.bytesProfile, 'bytes', 0n, INT64_MAX - 40n, definitions, `${path}.bytesProfile`);
  }
  validateDurationChoice(config.packetGapNanoseconds, config.packetGapProfile, definitions, `${path}.packetGap`);
  validateDurationChoice(config.holdOpenNanoseconds, config.holdOpenProfile, definitions, `${path}.holdOpen`);
  validateDurationChoice(config.disconnectAfterNanoseconds, config.disconnectAfterProfile, definitions,
    `${path}.disconnectAfter`, config.disconnectAfterProfile ? 1n : 0n);
  validateActivity(config.activity, definitions, `${path}.activity`);
}

function validateActivity(activity: ScenarioSourceActivity | null | undefined, definitions: RandomDefinitions, path: string) {
  if (!activity) return;
  const enabled = !!activity.activeTimeProfile || BigInt(activity.activeTimeNanoseconds ?? 0) > 0n;
  if (!enabled && (activity.idleTimeProfile || BigInt(activity.idleTimeNanoseconds ?? 0) > 0n)) {
    throw new Error(`${path}: idle periods require an active source period`);
  }
  validateDurationChoice(activity.activeTimeNanoseconds, activity.activeTimeProfile, definitions,
    `${path}.activeTime`, enabled ? 1n : 0n);
  validateDurationChoice(activity.idleTimeNanoseconds, activity.idleTimeProfile, definitions, `${path}.idleTime`);
}

// Class choices are declarations. This check never chooses or previews a realization.
export function validateInitialProfileSelection(
  network: ScenarioEndpointNetwork,
  profiles: ScenarioNetworkConfig['profiles'],
  definitions: RandomDefinitions,
  path: string,
): void {
  const selection = network.initialProfileSelection;
  if (!selection) return;
  if (network.profile) throw new Error(`${path}: choose a fixed profile or an initial profile selection`);
  if (!selection.profiles.length || selection.profiles.length > 4096) {
    throw new Error(`${path}.initialProfileSelection.profiles: must contain 1 to 4096 choices`);
  }
  const known = new Set(profiles.map(profile => profile.id));
  const seen = new Set<string>();
  for (const name of selection.profiles) {
    if (!known.has(name)) throw new Error(`${path}.initialProfileSelection.profiles: unknown profile ${JSON.stringify(name)}`);
    if (seen.has(name)) throw new Error(`${path}.initialProfileSelection.profiles: duplicate profile ${JSON.stringify(name)}`);
    seen.add(name);
  }
  validateRandomBinding(selection.distribution, 'number', 0n, BigInt(selection.profiles.length - 1),
    definitions, `${path}.initialProfileSelection.distribution`);
  if (!selection.distribution) throw new Error(`${path}.initialProfileSelection.distribution: is required`);
}

// Integer samplers floor continuous outcomes. Their upper bound remains exclusive.
function integerBounds(profile: RandomProfile): { minimum: bigint; maximum: bigint } {
  if (profile.kind === 'constant') {
    const value = floor(profile.value);
    return { minimum: value, maximum: value };
  }
  if (profile.kind === 'bernoulli') {
    return {
      minimum: profile.probability === '1' ? 1n : 0n,
      maximum: profile.probability === '0' ? 0n : 1n,
    };
  }
  if (profile.kind === 'discreteWeighted' || profile.kind === 'empirical') {
    const values = profile.kind === 'empirical' ? profile.observations
      : profile.entries.filter(entry => entry.weight !== '0').map(entry => entry.value);
    const whole = values.map(floor);
    return {
      minimum: whole.reduce((a, b) => a < b ? a : b),
      maximum: whole.reduce((a, b) => a > b ? a : b),
    };
  }
  if (profile.kind === 'poisson' && profile.mean === '0') return { minimum: 0n, maximum: 0n };
  const maximum = floor(profile.max) - (profile.max.includes('.') ? 0n : 1n);
  return { minimum: floor(profile.min), maximum };
}

function floor(value: string): bigint {
  return BigInt(value.split('.')[0]);
}

function fraction(value: number, path: string): void {
  if (!Number.isFinite(value) || value < 0 || value > 1) throw new Error(`${path}: must be finite and in 0..1`);
}

function emptyProcess(value: object): boolean {
  return Object.values(value).every(field => field == null || field === '' || field === 0 || field === '0');
}

// Admit each binding only after its runtime integration is present.
// This temporary gate disappears after the last integration in E5.27.
export function validateImplementedRuntimeBindings(input: unknown): void {
  const implementedStage = 15;
  const fields: Record<string, number> = {
    clientGapProfile: 16,
    bytesProfile: 17,
    packetGapProfile: 18,
    activity: 18,
    packetTravelTimeProfile: 19,
    initialProfileSelection: 20,
    bandwidthProcess: 22,
    lossProcess: 23,
    holdOpenNanoseconds: 25,
    holdOpenProfile: 25,
    disconnectAfterNanoseconds: 26,
    disconnectAfterProfile: 26,
    duplication: 27,
  };

  const active = (value: unknown): boolean => {
    if (value == null || value === '' || value === 0 || value === '0') return false;
    if (Array.isArray(value)) return value.some(active);
    if (typeof value === 'object') return Object.values(value).some(active);
    return true;
  };

  const visit = (value: unknown, path: string): void => {
    if (Array.isArray(value)) {
      value.forEach((item, index) => visit(item, `${path}[${index}]`));
      return;
    }
    if (!value || typeof value !== 'object') return;
    for (const [key, child] of Object.entries(value)) {
      if (path === 'fixed' && key === 'randomProfiles') continue;
      const location = path ? `${path}.${key}` : key;
      const required = key === 'availability' ? (path.endsWith('.host') ? 21 : 24) : fields[key];
      if (required > implementedStage && active(child)) {
        throw new Error(`${location}: runtime binding is not available until E5.${required}.`);
      }
      visit(child, location);
    }
  };
  visit(input, '');
}
