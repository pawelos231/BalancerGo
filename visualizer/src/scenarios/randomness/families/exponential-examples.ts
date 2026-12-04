import type { ScenarioSourceExample } from '../../source-examples.ts';
import definitionSource from '../../examples/sources/exponential-profile-definitions.lb?raw';
import invalidSource from '../../examples/sources/exponential-invalid-parameters.lb?raw';
import missingSource from '../../examples/sources/exponential-missing-parameter.lb?raw';

// Canonical editable examples; applying remains an explicit user action.
export default [
  {
    kind: 'sourceExample', category: 'distributions',
    id: 'exponential-profile-definitions',
    title: 'Exponential profile definitions',
    description: 'Compiles 2 named exponential definitions into exact JSON. Runtime settings remain scalar.',
    source: definitionSource,
  },
  {
    kind: 'sourceExample', category: 'distributions',
    id: 'exponential-invalid-parameters',
    title: 'Exponential invalid parameters',
    description: 'The exponential mean must be positive.',
    source: invalidSource,
    expectedDiagnostic: 'Random profile mean must be positive.',
  },
  {
    kind: 'sourceExample', category: 'distributions',
    id: 'exponential-missing-parameter',
    title: 'Exponential missing parameter',
    description: 'Omits required mean from an exponential definition.',
    source: missingSource,
    expectedDiagnostic: 'Exponential requires mean.',
  },
] satisfies readonly ScenarioSourceExample[];
