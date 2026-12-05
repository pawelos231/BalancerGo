import assert from 'node:assert/strict';
import test from 'node:test';
import { EditorState, type Extension } from '@codemirror/state';
import { ensureSyntaxTree } from '@codemirror/language';
import { highlightTree, tagHighlighter, tags } from '@lezer/highlight';
import { scenarioFieldFragment, scenarioLanguage } from '../../../src/components/scenario-language-highlighting.ts';
import { familySpecs } from '../../../src/scenarios/randomness/registry.ts';
import { sourceExamples } from '../../../src/scenarios/source-examples.ts';

function highlighted(source: string, language: Extension = scenarioLanguage) {
  const state = EditorState.create({ doc: source, extensions: [language] });
  const tree = ensureSyntaxTree(state, state.doc.length, 1000);
  assert.ok(tree);
  const tokens: { text: string; style: string }[] = [];
  const highlighter = tagHighlighter([
    { tag: tags.keyword, class: 'keyword' },
    { tag: tags.variableName, class: 'name' },
    { tag: tags.bool, class: 'bool' },
    { tag: tags.null, class: 'null' },
    { tag: tags.number, class: 'number' },
    { tag: tags.string, class: 'string' },
    { tag: tags.comment, class: 'comment' },
  ]);
  highlightTree(tree, highlighter, (from, to, style) => {
    tokens.push({ text: state.doc.sliceString(from, to), style });
  });
  return tokens;
}

// The setting names use keyword colors; prr remains a selected value.
test('TCP recovery and scaling settings use keywords without recoloring selected modes', () => {
  assert.deepEqual(highlighted('tcp { recovery prr window-scaling true }'), [
    { text: 'tcp', style: 'keyword' },
    { text: 'recovery', style: 'keyword' }, { text: 'prr', style: 'name' },
    { text: 'window-scaling', style: 'keyword' }, { text: 'true', style: 'bool' },
  ]);
});

// Controller fields remain keywords while selected modes use value colors.
test('client source mode uses a keyword for mode and a distinct value color for syn-only', () => {
  assert.deepEqual(highlighted('clients flood { mode syn-only count 10 }'), [
    { text: 'clients', style: 'keyword' }, { text: 'flood', style: 'name' },
    { text: 'mode', style: 'keyword' }, { text: 'syn-only', style: 'name' },
    { text: 'count', style: 'keyword' }, { text: '10', style: 'number' },
  ]);
});

test('scoped rate limits color scope as syntax while ip global and off remain values', () => {
  assert.deepEqual(highlighted('backend api-0 { protection { rate-limit scope ip off } }'), [
    { text: 'backend', style: 'keyword' }, { text: 'api-0', style: 'name' },
    { text: 'protection', style: 'keyword' }, { text: 'rate-limit', style: 'keyword' },
    { text: 'scope', style: 'keyword' }, { text: 'ip', style: 'name' }, { text: 'off', style: 'name' },
  ]);
});

test('handshake-limit is a keyword with a numeric value and allows a zero setting', () => {
  assert.deepEqual(highlighted('backend api-0 { protection { handshake-limit 0 } }'), [
    { text: 'backend', style: 'keyword' }, { text: 'api-0', style: 'name' },
    { text: 'protection', style: 'keyword' }, { text: 'handshake-limit', style: 'keyword' },
    { text: '0', style: 'number' },
  ]);
});

test('syn-cookies is a keyword while on-overflow remains an enum value', () => {
  assert.deepEqual(highlighted('backend api-0 { protection { syn-cookies on-overflow } }'), [
    { text: 'backend', style: 'keyword' }, { text: 'api-0', style: 'name' },
    { text: 'protection', style: 'keyword' }, { text: 'syn-cookies', style: 'keyword' },
    { text: 'on-overflow', style: 'name' },
  ]);
});

test('sojourn settings color the field as a keyword and the policy as a value', () => {
  const fields = 'queue-policy sojourn-threshold\necn-sojourn-threshold 5ms';
  const expected = [
    { text: 'queue-policy', style: 'keyword' }, { text: 'sojourn-threshold', style: 'name' },
    { text: 'ecn-sojourn-threshold', style: 'keyword' }, { text: '5ms', style: 'number' },
  ];
  assert.deepEqual(highlighted(fields, scenarioFieldFragment), expected);
  assert.deepEqual(highlighted(`defaults {\n${fields}\n}`).slice(1), expected);
});

test('controller settings use keywords while policy and clock remain values', () => {
  assert.deepEqual(highlighted('control_plane { policy static decision-clock virtual report-interval 1s }'), [
    { text: 'control_plane', style: 'keyword' }, { text: 'policy', style: 'keyword' },
    { text: 'static', style: 'name' }, { text: 'decision-clock', style: 'keyword' },
    { text: 'virtual', style: 'name' }, { text: 'report-interval', style: 'keyword' },
    { text: '1s', style: 'number' },
  ]);
});

test('latency-threshold is a selected value and a nested field in their respective positions', () => {
  const source = 'control_plane { policy latency-threshold latency-threshold { high 50ms reduced-factor 0.25 } }';
  assert.deepEqual(highlighted(source), [
    { text: 'control_plane', style: 'keyword' }, { text: 'policy', style: 'keyword' },
    { text: 'latency-threshold', style: 'name' }, { text: 'latency-threshold', style: 'keyword' },
    { text: 'high', style: 'keyword' }, { text: '50ms', style: 'number' },
    { text: 'reduced-factor', style: 'keyword' }, { text: '0.25', style: 'number' },
  ]);
});

test('load-threshold keeps a value color after policy and a keyword color for its block', () => {
  const source = 'control_plane { policy load-threshold load-threshold { high 0.8 low 0.5 } }';
  assert.deepEqual(highlighted(source), [
    { text: 'control_plane', style: 'keyword' }, { text: 'policy', style: 'keyword' },
    { text: 'load-threshold', style: 'name' }, { text: 'load-threshold', style: 'keyword' },
    { text: 'high', style: 'keyword' }, { text: '0.8', style: 'number' },
    { text: 'low', style: 'keyword' }, { text: '0.5', style: 'number' },
  ]);
});

test('latency-feedback distinguishes the selected value from its property block', () => {
  const source = 'control_plane { policy latency-feedback latency-feedback { reference 20ms smoothing 0.2 } }';
  assert.deepEqual(highlighted(source), [
    { text: 'control_plane', style: 'keyword' }, { text: 'policy', style: 'keyword' },
    { text: 'latency-feedback', style: 'name' }, { text: 'latency-feedback', style: 'keyword' },
    { text: 'reference', style: 'keyword' }, { text: '20ms', style: 'number' },
    { text: 'smoothing', style: 'keyword' }, { text: '0.2', style: 'number' },
  ]);
});

test('load-feedback colors a selected policy as a value and its parameter block as keywords', () => {
  const source = 'control_plane { policy load-feedback load-feedback { target-pressure 0.7 smoothing 0.2 } }';
  assert.deepEqual(highlighted(source), [
    { text: 'control_plane', style: 'keyword' }, { text: 'policy', style: 'keyword' },
    { text: 'load-feedback', style: 'name' }, { text: 'load-feedback', style: 'keyword' },
    { text: 'target-pressure', style: 'keyword' }, { text: '0.7', style: 'number' },
    { text: 'smoothing', style: 'keyword' }, { text: '0.2', style: 'number' },
  ]);
});

// The global probe block and its field fragments share the editor's keyword colors.
test('health check declarations highlight settings and nullable scalar values', () => {
  const fields = 'interval 2s\ntimeout 1s\nfailures 3\nsuccesses null';
  assert.deepEqual(highlighted(`health_checks {\n${fields}\n}`), [
    { text: 'health_checks', style: 'keyword' },
    { text: 'interval', style: 'keyword' }, { text: '2s', style: 'number' },
    { text: 'timeout', style: 'keyword' }, { text: '1s', style: 'number' },
    { text: 'failures', style: 'keyword' }, { text: '3', style: 'number' },
    { text: 'successes', style: 'keyword' }, { text: 'null', style: 'null' },
  ]);
  assert.deepEqual(highlighted(fields, scenarioFieldFragment), highlighted(`health_checks {\n${fields}\n}`).slice(1));
});

test('manual weights distinguish the policy value and numeric weight from keywords', () => {
  assert.deepEqual(highlighted('base-weights manual\nbackend api-0 { weight 0.5 }'), [
    { text: 'base-weights', style: 'keyword' },
    { text: 'manual', style: 'name' },
    { text: 'backend', style: 'keyword' },
    { text: 'api-0', style: 'name' },
    { text: 'weight', style: 'keyword' },
    { text: '0.5', style: 'number' },
  ]);
});

test('auto remains a base weight source rather than a keyword', () => {
  assert.deepEqual(highlighted('base-weights auto'), [
    { text: 'base-weights', style: 'keyword' },
    { text: 'auto', style: 'name' },
  ]);
});

test('language highlighting distinguishes colliding names and values in nested static blocks', () => {
  const source = `language 1
run 10s seed 1
profile queue { queue 32 }
balancer queue { host { cores 2 } }
backend api-0 use queue {
    admin drain
    name "API #1 \\"fast\\"" # comment
    available true
    to-lb { link null }
}
clients payload { count 1 use queue }
tcp {
    SACK true
    ECN false
    congestion-control { fast-retransmit null }
}
`.replace(/\n/g, '\r\n');
  const tokens = highlighted(source);
  const collisions = new Set(['queue', 'payload', 'drain', 'true', 'false', 'null']);
  assert.deepEqual(tokens.filter(token => collisions.has(token.text)), [
    { text: 'queue', style: 'name' },
    { text: 'queue', style: 'keyword' },
    { text: 'queue', style: 'name' },
    { text: 'queue', style: 'name' },
    { text: 'drain', style: 'name' },
    { text: 'true', style: 'bool' },
    { text: 'null', style: 'null' },
    { text: 'payload', style: 'name' },
    { text: 'queue', style: 'name' },
    { text: 'true', style: 'bool' },
    { text: 'false', style: 'bool' },
    { text: 'null', style: 'null' },
  ]);
  assert.deepEqual(tokens.filter(token => token.style === 'string' || token.style === 'comment'), [
    { text: '"API #1 \\"fast\\""', style: 'string' },
    { text: '# comment', style: 'comment' },
  ]);
  assert.ok(tokens.some(token => token.text === 'cores' && token.style === 'keyword'));
  assert.ok(tokens.some(token => token.text === 'SACK' && token.style === 'keyword'));
  assert.ok(tokens.some(token => token.text === 'ECN' && token.style === 'keyword'));
});

test('field fragments give first-line booleans the same styles as complete TCP blocks', () => {
  for (const source of ['SACK true', 'ECN false']) {
    assert.deepEqual(highlighted(source, scenarioFieldFragment), [
      { text: source.split(' ')[0], style: 'keyword' },
      { text: source.split(' ')[1], style: 'bool' },
    ]);
    assert.deepEqual(
      highlighted(source, scenarioFieldFragment),
      highlighted(`tcp {\n${source}\n}`).slice(1),
    );
  }
});

test('language highlighting colors inline uniform families and bounds contextually', () => {
  const tokens = highlighted(`profile uniform { travel 1ms }
backend uniform use uniform {
    admin uniform
    host { packet-time uniform { min 5us max 15us } cores 2 }
}
at 1s { set backend uniform { host { packet-time uniform { min 1us max 2us } } } }`);
  assert.deepEqual(tokens.filter(token => token.text === 'uniform').map(token => token.style), [
    'name', 'name', 'name', 'name', 'keyword', 'name', 'keyword',
  ]);
  assert.deepEqual(tokens.filter(token => token.text === 'min' || token.text === 'max'), [
    { text: 'min', style: 'keyword' }, { text: 'max', style: 'keyword' },
    { text: 'min', style: 'keyword' }, { text: 'max', style: 'keyword' },
  ]);
  assert.ok(tokens.some(token => token.text === 'cores' && token.style === 'keyword'));
});

test('field fragments highlight first-line uniform definitions consistently', () => {
  const source = 'packet-time uniform { min 5us max 15us }';
  assert.deepEqual(highlighted(source, scenarioFieldFragment), [
    { text: 'packet-time', style: 'keyword' },
    { text: 'uniform', style: 'keyword' },
    { text: 'min', style: 'keyword' },
    { text: '5us', style: 'number' },
    { text: 'max', style: 'keyword' },
    { text: '15us', style: 'number' },
  ]);
  assert.deepEqual(highlighted(source, scenarioFieldFragment), highlighted(`defaults {\n${source}\n}`).slice(1));
  assert.deepEqual(highlighted('admin uniform', scenarioFieldFragment), [
    { text: 'admin', style: 'keyword' }, { text: 'uniform', style: 'name' },
  ]);
});

test('canonical family definitions highlight active family and parameter keywords', () => {
  for (const family of familySpecs.filter(item => !['constant', 'uniform'].includes(item.kind))) {
    const example = sourceExamples.find(item => item.id === `${family.source}-profile-definitions`)!;
    const tokens = highlighted(example.source);
    const parameters = family.parameters.flatMap(parameter => {
      const names = [parameter.source ?? parameter.name];
      if (parameter.role === 'entries') names.push('entry', 'value', 'weight');
      if (parameter.role === 'observations') names.push('observation');
      return names;
    });
    for (const word of [family.source, ...parameters]) {
      assert.ok(tokens.some(token => token.text === word && token.style === 'keyword'), `${family.source}: ${word}`);
    }
  }
});

test('family names retain name and value colors outside distribution expressions', () => {
  for (const family of familySpecs.filter(item => item.kind !== 'constant')) {
    const source = `profile ${family.source} {}
backend ${family.source} use ${family.source} { admin ${family.source} }
distribution ${family.source} ${family.source} {}
defaults travel ${family.source} {}`;
    assert.deepEqual(highlighted(source).filter(token => token.text === family.source).map(token => token.style), [
      'name', 'name', 'name', 'name', 'name', 'keyword', 'keyword',
    ], family.source);
  }
});

test('field fragments preserve field, enum and nested value styles in each documented context', () => {
  for (const [declaration, source] of [
    ['tcp', 'SACK true\nECN false\ncongestion-control { mode cubic fast-retransmit null }'],
    ['backend api', 'name "API"\nadmin drain\navailable true\nto-lb { queue-policy drop-tail }'],
    ['balancer main', 'algo round-robin\nhost { cores 2 }'],
    ['clients web', 'count 2\npayload 8B\nuse queue'],
  ]) {
    const declarationTokenCount = declaration.split(' ').length;
    assert.deepEqual(
      highlighted(source, scenarioFieldFragment),
      highlighted(`${declaration} {\n${source}\n}`).slice(declarationTokenCount),
    );
  }
  assert.deepEqual(highlighted('admin drain\navailable true', scenarioFieldFragment), [
    { text: 'admin', style: 'keyword' },
    { text: 'drain', style: 'name' },
    { text: 'available', style: 'keyword' },
    { text: 'true', style: 'bool' },
  ]);
});

test('language highlighting restores statement and field roles across timeline commands', () => {
  const tokens = highlighted(`at 1s {
    set balancer { host { cores 2 } }
    set backend api-0 admin drain
    set clients count payload 2B
    set client count-0 payload null
    add clients payload use queue { count 1 }
    add backend api-1 { admin drain }
    add backends available { count 1 }
    down backend api-0
    up backend api-0
    drain backend api-0
    stop arrivals count
    remove clients payload
}
`);
  assert.deepEqual(tokens.filter(token => token.style === 'keyword').map(token => token.text), [
    'at', 'set', 'balancer', 'host', 'cores',
    'set', 'backend', 'admin',
    'set', 'clients', 'payload',
    'set', 'client', 'payload',
    'add', 'clients', 'use', 'count',
    'add', 'backend', 'admin',
    'add', 'backends', 'count',
    'down', 'backend', 'up', 'backend', 'drain', 'backend',
    'stop', 'arrivals', 'remove', 'clients',
  ]);
  assert.deepEqual(tokens.filter(token => token.style === 'name').map(token => token.text), [
    'api-0', 'drain', 'count', 'count-0', 'payload', 'queue',
    'api-1', 'drain', 'available', 'api-0', 'api-0', 'api-0', 'count', 'payload',
  ]);
  assert.ok(tokens.some(token => token.text === 'null' && token.style === 'null'));
});
