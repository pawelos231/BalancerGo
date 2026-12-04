import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';

// Restore only the previous weight names in an already admitted, canonical input.
// Matching its old digest proves that measured controls changed only their spelling.
export function retainRecordedWeightMetadata(measured, recorded, canonicalScenario) {
  assert.ok(recorded, `${measured.name}: recorded evidence is missing.`);
  if (measured.scenarioSha256 === recorded.scenarioSha256) return measured;

  const original = structuredClone(canonicalScenario);
  if (Object.hasOwn(original.fixed, 'baseWeights')) {
    original.fixed.weights = original.fixed.baseWeights;
    delete original.fixed.baseWeights;
    if (original.fixed.weights?.policy === 'auto') original.fixed.weights.policy = 'capacity';
  }
  const digest = createHash('sha256').update(canonicalJSON(original)).digest('hex');
  assert.equal(digest, recorded.scenarioSha256, `${measured.name}: controls differ beyond the weight rename.`);

  return {
    ...measured,
    scenarioSha256: recorded.scenarioSha256,
    ...(recorded.weightPolicy === 'capacity' ? { weightPolicy: 'capacity' } : {}),
  };
}

// Go's admitted document sorts map keys and escapes HTML characters in strings.
function canonicalJSON(value) {
  if (Array.isArray(value)) return `[${value.map(canonicalJSON).join(',')}]`;
  if (value !== null && typeof value === 'object') {
    return `{${Object.keys(value).sort().map(key => `${canonicalJSON(key)}:${canonicalJSON(value[key])}`).join(',')}}`;
  }
  return JSON.stringify(value).replace(/[<>&\u2028\u2029]/g,
    character => `\\u${character.charCodeAt(0).toString(16).padStart(4, '0')}`);
}
