import type { ScenarioSourceExample } from '../../source-examples.ts';
import definitionSource from '../../examples/sources/poisson-profile-definitions.lb?raw';
import invalidSource from '../../examples/sources/poisson-invalid-parameters.lb?raw';
import missingSource from '../../examples/sources/poisson-missing-parameter.lb?raw';

// Canonical editable examples; applying remains an explicit user action.
export default [
  {
    kind: 'sourceExample', category: 'distributions',
    id: 'poisson-profile-definitions',
    title: 'Poisson profile definitions',
    description: 'Compiles 2 named poisson definitions into exact JSON. Runtime settings remain scalar.',
    source: definitionSource,
  },
  {
    kind: 'sourceExample', category: 'distributions',
    id: 'poisson-invalid-parameters',
    title: 'Poisson invalid parameters',
    description: 'Poisson support bounds must be whole numbers.',
    source: invalidSource,
    expectedDiagnostic: 'Random profile min must be an integer.',
  },
  {
    kind: 'sourceExample', category: 'distributions',
    id: 'poisson-missing-parameter',
    title: 'Poisson missing parameter',
    description: 'Omits required mean from a poisson definition.',
    source: missingSource,
    expectedDiagnostic: 'Poisson requires mean.',
  },
] satisfies readonly ScenarioSourceExample[];
