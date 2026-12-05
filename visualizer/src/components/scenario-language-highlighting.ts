import { StreamLanguage, type StreamParser } from '@codemirror/language';
import { familyBySource, familySpecs } from '../scenarios/randomness/registry.ts';

const namedDeclarations = new Set([
  'balancer', 'backend', 'backends', 'clients', 'client', 'profile', 'distribution',
]);
const commands = new Set(['add', 'set', 'down', 'up', 'drain', 'stop', 'remove']);
const distributionKeywords = familySpecs.flatMap(family => family.parameters.flatMap(parameter => {
  const name = parameter.source ?? parameter.name;
  if (parameter.role === 'entries') return [name, 'entry', 'value', 'weight'];
  if (parameter.role === 'observations') return [name, 'observation'];
  return [name];
}));
const keywords = new Set([
  'language', 'run', 'defaults', 'tcp', 'base-weights', 'health_checks', 'control_plane',
  ...namedDeclarations, ...commands, ...distributionKeywords,
  'use', 'at', 'arrivals',
  'seed', 'speed', 'snapshots', 'max-events', 'link', 'travel', 'queue', 'loss',
  'queue-policy', 'ecn-threshold', 'ecn-sojourn-threshold', 'signal-probability', 'to-lb', 'from-lb',
  'cores', 'packet-time', 'host', 'mapping-timeouts', 'half-open', 'established',
  'closing', 'reset', 'payload', 'packets', 'segment-gap', 'count', 'start', 'every',
  'from', 'mss', 'congestion', 'receive-buffer', 'window-scaling', 'recovery',
  'SACK', 'ECN', 'client-idle',
  'backend-half-open-idle', 'backend-established-idle', 'congestion-control',
  'mode', 'fast-retransmit', 'fast-convergence', 'initial-window', 'maximum-window',
  'ssthresh', 'rto', 'backoff', 'initial', 'minimum', 'maximum', 'close', 'msl',
  'fin-wait', 'fin-retries', 'delayed-ack', 'enabled', 'segments', 'max-delay',
  'algo', 'ingress', 'egress', 'forwarding-mode', 'name', 'address', 'available', 'admin', 'min', 'max',
  'interface-profile', 'interfaces', 'client', 'backend', 'rx', 'tx', 'rate',
  'availability', 'available-for', 'limited-for', 'up-for', 'down-for', 'group',
  'hold-open', 'disconnect-after', 'activity', 'active-for', 'idle-for',
  'bandwidth-process', 'loss-process', 'good-loss', 'bad-loss', 'good-duration', 'bad-duration',
  'duplication', 'probability', 'delay', 'initial-profile', 'distribution', 'choices',
  'interval', 'timeout', 'failures', 'successes',
  'policy', 'report-interval', 'decision-clock', 'decision-interval', 'freshness-window',
  'latency-threshold', 'load-threshold', 'high', 'low', 'high-samples', 'low-samples', 'reduced-factor',
  'latency-feedback', 'reference', 'smoothing', 'minimum-factor',
  'load-feedback', 'target-pressure',
  'protection', 'rate-limit', 'packets-per-second', 'burst-packets',
  'handshake-limit',
  'syn-cookies',
]);

type Role = 'statement' | 'field' | 'value' | 'name' | 'target';
type Block = 'fields' | 'statements';

interface HighlightState {
  role: Role;
  blocks: Block[];
  nextBlock: Block;
  command: string | null;
  afterName: 'field' | 'statement' | 'value';
  expectsScope: boolean;
}

// Track token positions for color only; the compiler remains the semantic validator.
const scenarioParser: StreamParser<HighlightState> = {
  startState: () => ({
    role: 'statement', blocks: [], nextBlock: 'fields', command: null, afterName: 'field', expectsScope: false,
  }),
  copyState: state => ({ ...state, blocks: [...state.blocks] }),
  token(stream, state) {
    if (stream.sol()) {
      state.role = state.blocks[state.blocks.length - 1] === 'fields' ? 'field' : 'statement';
      state.nextBlock = 'fields';
      state.command = null;
      state.expectsScope = false;
    }
    if (stream.eatSpace()) return null;
    if (stream.eat('#')) {
      stream.skipToEnd();
      return 'comment';
    }
    if (stream.eat('{')) {
      state.blocks.push(state.nextBlock);
      state.role = state.nextBlock === 'fields' ? 'field' : 'statement';
      state.nextBlock = 'fields';
      return 'punctuation';
    }
    if (stream.eat('}')) {
      state.blocks.pop();
      state.role = state.blocks[state.blocks.length - 1] === 'fields' ? 'field' : 'statement';
      state.nextBlock = 'fields';
      return 'punctuation';
    }
    if (stream.eat('"')) {
      let escaped = false;
      while (!stream.eol()) {
        const character = stream.next();
        if (character === '"' && !escaped) break;
        escaped = character === '\\' && !escaped;
      }
      state.role = state.role === 'name' ? state.afterName : 'field';
      return 'string';
    }
    if (stream.match(/^-?[0-9]+(?:\.[0-9]+)?(?:[A-Za-z]+|%)?/)) {
      state.role = state.role === 'name' ? state.afterName : 'field';
      return 'number';
    }
    if (stream.match(/^[A-Za-z_][A-Za-z0-9_-]*/)) {
      const word = stream.current();
      if (state.role === 'name') {
        state.role = state.afterName;
        return 'variableName';
      }
      if (state.role === 'value') {
        if (state.expectsScope) {
          state.expectsScope = false;
          if (word === 'scope') return 'keyword';
        }
        state.role = 'field';
        if (familyBySource(word) && stream.match(/^\s*\{/, false)) return 'keyword';
        if (word === 'true' || word === 'false') return 'bool';
        return word === 'null' ? 'null' : 'variableName';
      }
      if (state.role === 'target') {
        state.role = state.command === 'set' && word === 'balancer' ? 'field' : 'name';
        return keywords.has(word) ? 'keyword' : 'variableName';
      }
      if (state.role === 'field') {
        state.expectsScope = word === 'rate-limit';
        state.role = word === 'use' ? 'name' : 'value';
        if (word === 'use') state.afterName = 'field';
      } else if (namedDeclarations.has(word)) {
        state.role = 'name';
        state.afterName = word === 'distribution' ? 'value' : 'field';
      } else if (word === 'run' || word === 'language' || word === 'at' || word === 'base-weights') {
        state.role = 'value';
        if (word === 'at') state.nextBlock = 'statements';
      } else if (commands.has(word)) {
        state.role = 'target';
        state.command = word;
        state.afterName = word === 'add' || word === 'set' ? 'field' : 'statement';
      } else if (word === 'defaults' || word === 'tcp' || word === 'health_checks') {
        state.role = 'field';
      }
      return keywords.has(word) ? 'keyword' : 'variableName';
    }
    stream.next();
    return 'punctuation';
  },
};

export const scenarioLanguage = StreamLanguage.define(scenarioParser);
export const scenarioFieldFragment = StreamLanguage.define({
  ...scenarioParser,
  startState: (): HighlightState => ({
    role: 'field', blocks: ['fields'], nextBlock: 'fields', command: null, afterName: 'field', expectsScope: false,
  }),
});
