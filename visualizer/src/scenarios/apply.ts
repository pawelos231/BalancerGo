import type { Scenario } from './types.ts';

// Until the confirmation dialog is available, never silently discard a declaration.
export function requireCapacityWeightConfirmation(scenario: Scenario): void {
  if (scenario.fixed.weights?.policy !== 'capacity') return;
  const explicitWeight = Object.values(scenario.states).some(state => (
    state.resources.backends.some(backend => backend.weight != null)
  ));
  if (explicitWeight) {
    throw new Error('Capacity policy ignores explicit backend weights. Applying this document requires confirmation; return to editing and remove the weights or choose manual policy.');
  }
}
