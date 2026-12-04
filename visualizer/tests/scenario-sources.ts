import { readdirSync, readFileSync } from 'node:fs';

// Keep regression fixtures independent of the small library shown in the UI.
// A source remains tested even when it is no longer a recommended preset.
export const scenarioSourceFixtures = [
  'sources', 'weights', 'routing', 'reference', 'comparisons', 'health-checks', 'control-plane',
  'syn-flood',
].flatMap(folder => {
  const directory = new URL(`../src/scenarios/presets/${folder}/`, import.meta.url);

  return readdirSync(directory)
    .filter(name => name.endsWith('.lb'))
    .sort()
    .map(name => ({
      id: name.slice(0, -3),
      source: readFileSync(new URL(name, directory), 'utf8'),
    }));
});

export function scenarioSourceFixture(id: string) {
  const fixture = scenarioSourceFixtures.find(entry => entry.id === id);
  if (!fixture) throw new Error(`Missing scenario source fixture: ${id}`);
  return fixture;
}
