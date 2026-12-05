import type { Scenario, ScenarioBaseWeightConfig } from '../scenarios/types.ts';
import {
  balancerFields, controlPlaneFields, executionFields, healthCheckFields, linkFields, streamFields, tcpFields,
} from './bindings.ts';
import { LANGUAGE_VERSION, scenarioDefaults } from './defaults.ts';
import { defaultInitialWindowSegments } from '../scenarios/tcp.ts';
import { FieldWriter } from './fields.ts';
import { lowerEgress } from './egress.ts';
import { endpointName, prefixName } from './identity.ts';
import { parse } from './parser.ts';
import { compileProfiles } from './network.ts';
import { compileBackend, planBackends } from './resources.ts';
import { LanguageError } from './source.ts';
import type { Declaration, Program, Property } from './syntax.ts';
import { choice, countValue, timeValue } from './values.ts';
import { compileClientGroup, compileClientOverrides } from './workload.ts';
import { TimelineBuilder } from './timeline.ts';
import { applyTimelineCommands } from './timeline-commands.ts';
import { compileRandomProfiles } from './distributions.ts';

// Compile once before Start; the engine and Go CLI receive the same native JSON v2 document.
export function compileScenario(source: string): Scenario {
  const program = parse(source);
  checkSupported(program);
  const run = oneDeclaration(program, 'run');
  const balancer = oneDeclaration(program, 'balancer');
  checkLanguageVersion(program);

  const scenario = scenarioDefaults(timeValue(run.argument!, 1n));
  const writer = new FieldWriter();
  const randomProfiles = compileRandomProfiles(program, writer.locations);
  if (randomProfiles) scenario.fixed.randomProfiles = randomProfiles;
  writer.locations.set('fixed.execution', run.range);
  writer.locations.set('fixed.execution.durationNanoseconds', run.argument!.range);
  writer.apply(run.properties, executionFields, scenario.fixed.execution, 'fixed.execution');

  const baseWeights = optionalDeclaration(program, 'base-weights');
  if (baseWeights) {
    if (baseWeights.properties.length > 0) {
      throw new LanguageError('base-weights accepts only its policy name.', baseWeights.properties[0].key.range);
    }
    const policy = choice(baseWeights.argument!, {
      manual: 'manual',
      auto: 'auto',
    }) as ScenarioBaseWeightConfig['policy'];
    scenario.fixed.baseWeights = { policy };
    writer.locations.set('fixed.baseWeights.policy', baseWeights.argument!.range);
  }

  const healthChecks = optionalDeclaration(program, 'health_checks');
  if (healthChecks) {
    scenario.fixed.healthChecks = {};
    writer.locations.set('fixed.healthChecks', healthChecks.range);
    writer.apply(healthChecks.properties, healthCheckFields, scenario.fixed.healthChecks, 'fixed.healthChecks');
  }

  const controlPlane = optionalDeclaration(program, 'control_plane');
  if (controlPlane) {
    scenario.fixed.controlPlane = {};
    writer.locations.set('fixed.controlPlane', controlPlane.range);
    writer.apply(controlPlane.properties, controlPlaneFields, scenario.fixed.controlPlane, 'fixed.controlPlane');
  }

  const defaults = optionalDeclaration(program, 'defaults');
  if (defaults) {
    const network: Property[] = [];
    const stream: Property[] = [];
    for (const property of defaults.properties) {
      const isNetwork = Object.prototype.hasOwnProperty.call(linkFields, property.key.text);
      (isNetwork ? network : stream).push(property);
    }
    writer.apply(network, linkFields, scenario.fixed.network.defaults, 'fixed.network.defaults');
    writer.apply(stream, streamFields, scenario.fixed.workload.defaults, 'fixed.workload.defaults');
  }
  scenario.fixed.network.profiles = compileProfiles(
    program.declarations.filter(declaration => declaration.keyword.text === 'profile'), writer,
  );
  const tcp = optionalDeclaration(program, 'tcp');
  if (tcp) {
    writer.locations.set('fixed.tcp', tcp.range);
    writer.apply(tcp.properties, tcpFields, scenario.fixed.tcp, 'fixed.tcp');
  }

  // Defaults follow the selected MSS; explicitly written values (including null) stay intact.
  const congestion = scenario.fixed.tcp.congestionControl;
  const mssBytes = Number(scenario.fixed.tcp.mssBytes ?? 1024);
  if (congestion && !writer.hasWritten('fixed.tcp.congestionControl.initialWindowSegments')) {
    congestion.initialWindowSegments = defaultInitialWindowSegments(mssBytes);
  }
  if (congestion && !writer.hasWritten('fixed.tcp.congestionControl.initialSlowStartThresholdBytes')) {
    congestion.initialSlowStartThresholdBytes = Math.max(65_535, 2 * mssBytes);
  }
  const fastRetransmitWasSet = writer.hasWritten('fixed.tcp.congestionControl.fastRetransmit');
  if (scenario.fixed.tcp.congestionControl?.mode === 'none' && !fastRetransmitWasSet) {
    scenario.fixed.tcp.congestionControl.fastRetransmit = false;
  }

  scenario.fixed.loadBalancer.id = prefixName(balancer.argument!);
  writer.locations.set('fixed.loadBalancer.id', balancer.argument!.range);
  writer.locations.set('states["0"].resources.loadBalancer', balancer.range);
  const state = scenario.states['0'];
  const lb = state.resources.loadBalancer;
  // Network queues share defaults; ingress keeps separate travel and loss settings.
  lb.ingress.bandwidthBitsPerSecond = scenario.fixed.network.defaults.bandwidthBitsPerSecond;
  lb.ingress.queueCapacity = scenario.fixed.network.defaults.queueCapacity;
  lb.forwardingBitsPerSecond = scenario.fixed.network.defaults.bandwidthBitsPerSecond;
  if (balancer.profile) {
    throw new LanguageError('The balancer cannot select an endpoint profile.', balancer.profile.range);
  }
  const fixedNames = new Set(['forwarding-mode', 'interface-profile']);
  const fixedFields = balancer.properties.filter(property => fixedNames.has(property.key.text));
  writer.apply(fixedFields, {
    'forwarding-mode': {
      path: 'forwardingMode',
      read: token => choice(token, { nat: 'nat', dsr: 'dsr', tunnel: 'tunnel' }),
    },
    'interface-profile': {
      path: 'interfaceProfile',
      read: token => choice(token, { shared: 'shared', separate: 'separate' }),
    },
  }, scenario.fixed.loadBalancer, 'fixed.loadBalancer');
  const mutableFields = balancer.properties.filter(property => !fixedNames.has(property.key.text));
  const balancerProperties = lowerEgress(mutableFields, writer, scenario.fixed.loadBalancer);
  writer.apply(balancerProperties, balancerFields, lb, 'states["0"].resources.loadBalancer');

  const backendPlan = planBackends(program);
  const declarations = backendPlan.declarations;
  const ids = declarations.map(item => endpointName(item.argument!));
  state.resources.backends = backendPlan.initial.map((declaration, index) => {
    return compileBackend(
      declaration, backendPlan.addresses.get(endpointName(declaration.argument!))!,
      writer, `states["0"].resources.backends[${index}]`,
    );
  });
  const groups = program.declarations.filter(item => item.keyword.text === 'clients');
  state.workload.clientGroups = groups.map((declaration, index) => compileClientGroup(
    declaration, writer, `states["0"].workload.clientGroups[${index}]`,
  ));
  compileClientOverrides(
    program.declarations.filter(declaration => declaration.keyword.text === 'client'),
    state.workload.clientGroups, writer, 'states["0"].workload',
  );

  // A backend called regular-1 cannot also denote the second client in group regular.
  const timeline = new TimelineBuilder(scenario, writer.locations, program.range);
  for (const block of program.timeline) {
    timeline.append(block, (draft, changes, path, at) => {
      applyTimelineCommands(block.commands, draft, changes, path, { backends: backendPlan, at });
    });
  }
  const slots = new Map<string, bigint>();
  for (const snapshot of Object.values(scenario.states)) {
    for (const group of snapshot.workload.clientGroups) {
      const previous = slots.get(group.id) ?? 0n;
      if (BigInt(group.count) > previous) slots.set(group.id, BigInt(group.count));
    }
  }
  for (const [index, id] of ids.entries()) {
    const dash = id.lastIndexOf('-');
    const count = slots.get(id.slice(0, dash)) ?? 0n;
    if (BigInt(id.slice(dash + 1)) < count) {
      throw new LanguageError(`Backend ${id} collides with a client alias.`, declarations[index].argument!.range);
    }
  }

  return timeline.finish();
}

// Reject recognized future syntax explicitly instead of silently dropping it from the JSON.
function checkSupported(program: Program): void {
  const supported = [
    'language', 'run', 'defaults', 'tcp', 'balancer', 'backend', 'backends', 'clients', 'client', 'profile',
    'distribution', 'base-weights', 'health_checks', 'control_plane',
  ];
  for (const declaration of program.declarations) {
    if (!supported.includes(declaration.keyword.text)) {
      throw new LanguageError(
        `${declaration.keyword.text} compilation is not available yet.`, declaration.keyword.range,
      );
    }
  }
}

function optionalDeclaration(program: Program, keyword: string): Declaration | undefined {
  const declarations = program.declarations.filter(item => item.keyword.text === keyword);
  if (declarations.length > 1) {
    throw new LanguageError(`Only one ${keyword} declaration is allowed.`, declarations[1].keyword.range);
  }
  return declarations[0];
}

function oneDeclaration(program: Program, keyword: string): Declaration {
  const declaration = optionalDeclaration(program, keyword);
  if (!declaration) throw new LanguageError(`Exactly one ${keyword} declaration is required.`, program.range);
  return declaration;
}

function checkLanguageVersion(program: Program): void {
  const language = optionalDeclaration(program, 'language');
  if (!language) return;
  if (program.declarations[0] !== language || language.properties.length > 0) {
    throw new LanguageError('language must be the first declaration with only its version.', language.range);
  }
  countValue(language.argument!, BigInt(LANGUAGE_VERSION), BigInt(LANGUAGE_VERSION));
}
