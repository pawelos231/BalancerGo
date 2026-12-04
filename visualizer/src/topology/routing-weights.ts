import { declaredWeightLabel } from './format.ts';
import { formatRoutingWeight } from './capacity-format.ts';

// The view can read saved historical values without changing the original Results.
interface DisplayWeights {
  declared: number | string;
  explicit: boolean;
  base?: number | string;
  proposed?: number | string;
  applied?: number | string;
  effective?: number | string;
}

// For example, base 1 -> proposed 0.4 -> applied 0 shows a controller limited by drain.
export function routingWeightFacts(weight: DisplayWeights) {
  const fields = [{ key: 'declaredWeight', label: 'Declared routing weight', value: declaredWeightLabel(weight) }];
  if (weight.base !== undefined && weight.proposed !== undefined && weight.applied !== undefined) {
    fields.push(
      { key: 'baseWeight', label: 'Base weight', value: formatRoutingWeight(weight.base) },
      { key: 'proposedWeight', label: 'Proposed weight', value: formatRoutingWeight(weight.proposed) },
      { key: 'appliedWeight', label: 'Applied weight', value: formatRoutingWeight(weight.applied) },
    );
  } else if (weight.effective !== undefined) {
    fields.push({ key: 'recordedNominalWeight', label: 'Recorded nominal weight', value: formatRoutingWeight(weight.effective) });
  } else {
    fields.push({ key: 'baseWeight', label: 'Base weight', value: 'Unavailable until server validation' });
  }
  return fields;
}

// Cards stay compact; the inspector gives each weight its own labeled row.
export function routingWeightSummary(weight: DisplayWeights): string {
  if (weight.base !== undefined && weight.proposed !== undefined && weight.applied !== undefined) {
    const [base, proposed, applied] = [weight.base, weight.proposed, weight.applied].map(formatRoutingWeight);
    return `Applied ${applied} · base ${base} · proposed ${proposed}`;
  }
  return weight.effective === undefined ? 'Base weight unavailable'
    : `Recorded nominal weight: ${formatRoutingWeight(weight.effective)}`;
}
