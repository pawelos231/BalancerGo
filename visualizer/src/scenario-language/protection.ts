import { LanguageError } from './source.ts';
import type { Property } from './syntax.ts';

// Lower scoped source syntax before the generic writer checks native destination overlaps.
// Different scopes coexist; duplicate ip/global destinations still fail in FieldWriter.
export function lowerBackendProtection(properties: Property[]): Property[] {
  return properties.map(property => {
    if (property.key.text !== 'protection') return property;
    if (!Array.isArray(property.value)) {
      throw new LanguageError('Expected a protection block.', property.key.range);
    }
    const fields: Property[] = [];
    const scopes: Property[] = [];
    for (const setting of property.value) {
      if (setting.key.text === 'rate-limit') scopes.push(lowerRateLimit(setting));
      else if (setting.key.text === 'handshake-limit' || setting.key.text === 'syn-cookies') fields.push(setting);
      else throw new LanguageError(`Unknown protection setting ${JSON.stringify(setting.key.text)}.`, setting.key.range);
    }
    if (scopes.length) fields.push({ key: { ...property.key, text: 'rateLimits' }, value: scopes });
    return { key: property.key, value: fields };
  });
}

function lowerRateLimit(limit: Property): Property {
  if (!limit.scope || !['ip', 'global'].includes(limit.scope.text)) {
    throw new LanguageError('Rate-limit scope must be ip or global.', limit.scope?.range ?? limit.key.range);
  }
  if (Array.isArray(limit.value)) {
    const fields = new Set(limit.value.map(field => field.key.text));
    for (const required of ['packets-per-second', 'burst-packets']) {
      if (!fields.has(required)) throw new LanguageError(`Rate-limit block requires ${required}.`, limit.scope.range);
    }
    return { key: limit.scope, value: limit.value };
  }
  if (limit.value.kind !== 'word' || limit.value.text !== 'off') {
    throw new LanguageError('Expected a rate-limit block or off.', limit.key.range);
  }
  return { key: limit.scope, value: { ...limit.value, text: 'null' } };
}
