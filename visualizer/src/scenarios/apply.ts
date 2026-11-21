import type { ScenarioValidationWarning, ValidatedScenario } from './types.ts';

export interface CapacityWeightConfirmation {
  warnings: ScenarioValidationWarning[];
  respond: (apply: boolean) => void;
}

// A cancelled operation settles its prompt before a newer operation can show one.
export function confirmCapacityWeights(
  result: ValidatedScenario,
  signal: AbortSignal,
  present: (confirmation: CapacityWeightConfirmation | null) => void,
): Promise<boolean> {
  if (signal.aborted) return Promise.resolve(false);
  const warnings = ignoredWeights(result);
  if (warnings.length === 0) return Promise.resolve(true);

  return new Promise(resolve => {
    let settled = false;
    function respond(apply: boolean) {
      if (settled) return;
      settled = true;
      signal.removeEventListener('abort', cancel);
      present(null);
      resolve(apply && !signal.aborted);
    }
    function cancel() {
      respond(false);
    }

    signal.addEventListener('abort', cancel, { once: true });
    present({ warnings, respond });
  });
}

// Server warnings supply metadata; raw declarations also cover incomplete responses.
function ignoredWeights(result: ValidatedScenario): ScenarioValidationWarning[] {
  if (result.scenario.fixed.weights?.policy !== 'capacity') return [];
  const reported = new Map(result.warnings?.map(warning => [warning.path, warning]));
  const warnings: ScenarioValidationWarning[] = [];
  const states = Object.entries(result.scenario.states).sort(([left], [right]) => (
    BigInt(left) < BigInt(right) ? -1 : BigInt(left) > BigInt(right) ? 1 : 0
  ));
  for (const [at, state] of states) {
    for (const [index, backend] of state.resources.backends.entries()) {
      if (backend.weight == null) continue;
      const path = `states[${JSON.stringify(at)}].resources.backends[${index}].weight`;
      const warning = reported.get(path);
      warnings.push(warning?.backendId === backend.id && warning.stateAtNanoseconds === at
        && warning.declaredWeight === backend.weight ? warning : {
          code: 'manual_weight_ignored',
          backendId: backend.id,
          stateAtNanoseconds: at,
          path,
          declaredWeight: backend.weight,
        });
    }
  }
  return warnings;
}
