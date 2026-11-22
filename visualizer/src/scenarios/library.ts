import { presetCategories, scenarioPresets } from './presets.ts';
import type { ScenarioPreset } from './presets.ts';

export const libraryCategories = [
  { id: 'all', label: 'All scenarios' },
  ...presetCategories,
].map(category => ({
  ...category,
  count: filterLibraryEntries(category.id, '').length,
})).filter(category => category.count > 0);

// Search only runnable presets; language reference examples remain in the docs.
export function filterLibraryEntries(category: string, search: string): ScenarioPreset[] {
  const query = search.trim().toLowerCase();

  return scenarioPresets.filter(entry => {
    const matchesCategory = category === 'all' || entry.category === category;
    const text = `${entry.title} ${entry.description} ${entry.id}`.toLowerCase();
    return matchesCategory && text.includes(query);
  });
}
