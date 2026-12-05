import type { Scenario } from '../scenarios/types.ts';
import { FieldWriter } from './fields.ts';
import { LanguageError } from './source.ts';
import type { Property } from './syntax.ts';
import { choice } from './values.ts';

// The rate remains a timeline resource; the TX selector belongs to the whole run.
export function lowerEgress(
  properties: Property[], writer: FieldWriter, fixed?: Scenario['fixed']['loadBalancer'],
): Property[] {
  const lowered: Property[] = [];
  let declared = false;
  for (const property of properties) {
    if (property.key.text !== 'egress') {
      lowered.push(property);
      continue;
    }
    if (declared) throw new LanguageError('Duplicate setting "egress".', property.key.range);
    declared = true;
    if (!Array.isArray(property.value)) {
      lowered.push(property);
      continue;
    }
    const names = new Set<string>();
    for (const child of property.value) {
      const name = child.key.text;
      if (names.has(name)) throw new LanguageError(`Duplicate setting "${name}".`, child.key.range);
      names.add(name);
      if (name === 'link') {
        lowered.push({ ...child, key: { ...child.key, text: 'egress' } });
      } else if (name === 'policy') {
        if (!fixed) throw new LanguageError('egress.policy is fixed for the whole run.', child.key.range);
        writer.apply([child], {
          policy: {
            path: 'egressPolicy',
            read: token => choice(token, { fifo: 'fifo', drr: 'drr', wfq: 'wfq', default: 'fifo' }),
          },
        }, fixed, 'fixed.loadBalancer');
      } else {
        throw new LanguageError(`Unknown egress setting "${name}".`, child.key.range);
      }
    }
  }
  return lowered;
}
