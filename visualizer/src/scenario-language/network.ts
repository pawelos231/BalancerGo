import type { ScenarioEndpointNetwork, ScenarioNetworkConfig } from '../scenarios/types.ts';
import { FieldWriter } from './fields.ts';
import { linkFields, linkPatchFields } from './bindings.ts';
import type { Declaration, Property } from './syntax.ts';
import type { Token } from './lexer.ts';
import { prefixName } from './identity.ts';
import { LanguageError } from './source.ts';
import { textValue } from './values.ts';

// For example, "slow, fast" selects the two declared link-profile names.
function readProfileChoices(token: Token): string[] {
  const names = textValue(token).split(',').map(name => name.trim());
  if (names.some(name => name === '')) {
    throw new LanguageError('Profile choices must contain nonempty comma-separated names.', token.range);
  }

  for (const name of names) prefixName({ ...token, kind: 'word', text: name });
  return names;
}

const selectionFields = {
  use: { path: 'profile', read: prefixName },
  'initial-profile': {
    path: 'initialProfileSelection',
    nullable: true,
    replaceWhenEmpty: true,
    fields: {
      distribution: { path: 'distribution', read: prefixName },
      choices: { path: 'profiles', read: readProfileChoices },
    },
  },
};

// Apply shared endpoint settings first, then directional overrides, regardless of source order.
export function writeEndpointNetwork(
  properties: Property[],
  network: ScenarioEndpointNetwork,
  writer: FieldWriter,
  path: string,
  options: { allowDirectionalOverrides?: boolean } = {},
): Property[] {
  const shared: Property[] = [];
  const directions: Property[] = [];
  const selection: Property[] = [];
  const other: Property[] = [];
  for (const property of properties) {
    const name = property.key.text;
    if (Object.prototype.hasOwnProperty.call(linkFields, name)) shared.push(property);
    else if (name === 'to-lb' || name === 'from-lb') directions.push(property);
    else if (name === 'use' || name === 'initial-profile') selection.push(property);
    else other.push(property);
  }

  const explicitProfile = writer.hasWritten(`${path}.profile`) ||
    selection.some(property => property.key.text === 'use');
  // Earlier commands in this timestamp count too; inherited states use a fresh writer.
  const choicePath = `${path}.initialProfileSelection`;
  const priorChoice = ['', '.distribution', '.profiles']
    .some(suffix => writer.hasWritten(choicePath + suffix));
  const explicitChoice = priorChoice || selection.some(property => property.key.text === 'initial-profile');
  if (explicitProfile && explicitChoice) {
    const conflicting = selection.find(property => property.key.text === 'initial-profile') ??
      selection.find(property => property.key.text === 'use')!;
    throw new LanguageError('Choose a fixed profile or an initial profile selection.', conflicting.key.range);
  }
  writer.apply(selection, selectionFields, network, path);
  if (explicitProfile) delete network.initialProfileSelection;
  else if (explicitChoice) network.profile = '';
  writer.apply(shared, linkPatchFields, network.toLoadBalancer, `${path}.toLoadBalancer`);
  writer.apply(shared, linkPatchFields, network.fromLoadBalancer, `${path}.fromLoadBalancer`);

  // A directional setting intentionally replaces its shared shorthand, rather than conflicting.
  const directionalWriter = options.allowDirectionalOverrides === false ? writer : new FieldWriter(writer.locations);
  directionalWriter.apply(directions, {
    'to-lb': { path: 'toLoadBalancer', fields: linkPatchFields },
    'from-lb': { path: 'fromLoadBalancer', fields: linkPatchFields },
  }, network, path);
  return other;
}

// A header's "use mobile" and a body selection share one native destination and conflict checks.
export function selectEndpointProfile(
  profile: Token | undefined,
  network: ScenarioEndpointNetwork,
  writer: FieldWriter,
  path: string,
): void {
  if (!profile) return;
  const key = { ...profile, text: 'use' };
  writer.apply([{ key, value: profile }], selectionFields, network, path);
}

// Collect all definitions before endpoints, so forward references are independent of source order.
export function compileProfiles(
  declarations: Declaration[],
  writer: FieldWriter,
): ScenarioNetworkConfig['profiles'] {
  const used = new Set<string>();
  return declarations.map((declaration, index) => {
    const id = prefixName(declaration.argument!);
    if (used.has(id)) throw new LanguageError(`Duplicate profile ${id}.`, declaration.argument!.range);
    used.add(id);
    if (declaration.profile) {
      throw new LanguageError('Profiles contain network settings, not another profile selection.', declaration.profile.range);
    }

    const config = {};
    writer.locations.set(`fixed.network.profiles[${index}]`, declaration.range);
    writer.apply(declaration.properties, linkPatchFields, config, `fixed.network.profiles[${index}].config`);
    return { id, config };
  });
}
