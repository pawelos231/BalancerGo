// Match the heading's scroll margin when deciding which section the reader is in.
export const documentationHeadingOffset = 24;

interface HeadingPosition {
  id: string;
  top: number;
}

// Inside a chart or example, keep the last section heading already passed.
export function currentReadingSection(headings: readonly HeadingPosition[]): string | null {
  // Scrolling can leave a heading a fraction of a pixel below its margin.
  const sectionBoundary = documentationHeadingOffset + 1;
  let section: string | null = null;

  for (const heading of headings) {
    if (heading.top > sectionBoundary) break;
    section = heading.id;
  }
  return section;
}

// A requested bookmark wins over the section carried from another distribution.
export function documentationScrollTarget(hash: string, state: unknown): string | null {
  if (hash) {
    try {
      return decodeURIComponent(hash.slice(1)) || null;
    } catch {
      return null;
    }
  }

  if (state === null || typeof state !== 'object' || !('documentationSection' in state)) return null;
  return typeof state.documentationSection === 'string' ? state.documentationSection : null;
}
