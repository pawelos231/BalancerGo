import type { ScenarioSourceExample } from '../source-examples.ts';
import normal from './families/normal-examples.ts';
import exponential from './families/exponential-examples.ts';
import gamma from './families/gamma-examples.ts';
import studentT from './families/student-t-examples.ts';
import beta from './families/beta-examples.ts';
import lognormal from './families/lognormal-examples.ts';
import pareto from './families/pareto-examples.ts';
import weibull from './families/weibull-examples.ts';
import triangular from './families/triangular-examples.ts';
import bernoulli from './families/bernoulli-examples.ts';
import poisson from './families/poisson-examples.ts';
import discreteWeighted from './families/weighted-examples.ts';
import empirical from './families/empirical-examples.ts';

export const randomFamilyExamples: readonly ScenarioSourceExample[] = [
  ...normal,
  ...exponential,
  ...gamma,
  ...studentT,
  ...beta,
  ...lognormal,
  ...pareto,
  ...weibull,
  ...triangular,
  ...bernoulli,
  ...poisson,
  ...discreteWeighted,
  ...empirical,
];
