import type { Token } from './lexer.ts';
import { LanguageError } from './source.ts';
import type { SourceRange } from './source.ts';
import type { Property } from './syntax.ts';
import { rejectInlineDistribution } from './distributions.ts';

export type FieldRule =
  | {
      path: string; read: (token: Token) => unknown; nullable?: boolean;
      reference?: { path: string; read: (token: Token) => unknown };
    }
  | {
      path: string; fields: FieldRules; shorthand?: string; nullable?: boolean;
      replaceWhenEmpty?: boolean;
    };
export type FieldRules = Readonly<Record<string, FieldRule>>;

// Translate known fields and remember their origins; no resource-family rules live here.
export class FieldWriter {
  readonly locations: Map<string, SourceRange>;
  private readonly written = new Set<string>();

  constructor(locations = new Map<string, SourceRange>()) {
    this.locations = locations;
  }

  hasWritten(path: string): boolean {
    return this.written.has(path);
  }

  // Aliases share a destination, so mss and another alias cannot silently overwrite each other.
  apply(properties: Property[], rules: FieldRules, target: object, path: string): void {
    const names = new Set<string>();
    for (const property of properties) {
      if (!Array.isArray(property.value) && property.value.kind === 'distribution') {
        rejectInlineDistribution(property.value);
      }
      const name = property.key.text;
      const known = Object.prototype.hasOwnProperty.call(rules, name);
      if (!known) throw new LanguageError(`Unknown setting ${JSON.stringify(name)}.`, property.key.range);
      if (names.has(name)) throw new LanguageError(`Duplicate setting ${JSON.stringify(name)}.`, property.key.range);
      names.add(name);

      const rule = rules[name];
      const logicalPath = path ? `${path}.${rule.path}` : rule.path;
      const nativePath = property.reference && 'reference' in rule && rule.reference
        ? `${path}.${rule.reference.path}` : logicalPath;
      if ('fields' in rule) {
        let children = property.value;
        const inherit = rule.nullable && !Array.isArray(children) &&
          children.kind === 'word' && children.text === 'null';
        const replace = rule.replaceWhenEmpty && Array.isArray(children) && children.length === 0;
        this.rejectOverlap(logicalPath, name, property.key.range, Boolean(inherit || replace));
        // An empty process replaces the old declaration; null keeps native inheritance.
        if (inherit || replace) {
          const parts = rule.path.split('.');
          const field = parts.pop()!;
          this.destination(target, parts.join('.'))[field] = inherit ? null : {};
          this.written.add(logicalPath);
          this.locations.set(nativePath, property.key.range);
          continue;
        }
        if (!Array.isArray(children) && rule.shorthand) {
          children = [{ key: { ...property.key, text: rule.shorthand }, value: children }];
        }
        if (!Array.isArray(children)) {
          throw new LanguageError(`Expected a block for ${name}.`, property.key.range);
        }
        const nested = this.destination(target, rule.path);
        this.locations.set(nativePath, property.key.range);
        this.apply(children, rule.fields, nested, nativePath);
        continue;
      }

      if (Array.isArray(property.value)) {
        throw new LanguageError(`Expected a scalar value for ${name}.`, property.key.range);
      }
      const selected = property.reference ? rule.reference : rule;
      if (!selected) {
        throw new LanguageError(
          `Named distributions are not supported for ${name}.`, property.reference?.range ?? property.key.range,
        );
      }
      this.rejectOverlap(logicalPath, name, property.key.range);
      const token = property.reference ?? property.value;
      const inherit = !property.reference && token.kind === 'word' && token.text === 'null' && rule.nullable;
      const value = inherit ? null : selected.read(token);
      const parts = selected.path.split('.');
      const field = parts.pop()!;
      const parent = this.destination(target, parts.join('.'));
      parent[field] = value;
      // Selecting a scalar or profile removes the inherited alternative.
      if (rule.reference && rule.path !== rule.reference.path) {
        const alternate = property.reference ? rule.path : rule.reference.path;
        const alternateParts = alternate.split('.');
        const alternateField = alternateParts.pop()!;
        delete this.destination(target, alternateParts.join('.'))[alternateField];
      }
      this.written.add(logicalPath);
      this.locations.set(nativePath, token.range);
    }
  }

  // A whole-block reset conflicts with its children; different child edits may still coexist.
  private rejectOverlap(path: string, name: string, range: SourceRange, includeChildren = false): void {
    let ancestor = path;
    while (ancestor !== '') {
      if (this.written.has(ancestor)) {
        throw new LanguageError(`Setting ${name} overlaps an earlier value.`, range);
      }
      const end = ancestor.lastIndexOf('.');
      ancestor = end < 0 ? '' : ancestor.slice(0, end);
    }
    if (includeChildren && [...this.written].some(previous => previous.startsWith(`${path}.`))) {
      throw new LanguageError(`Setting ${name} overlaps an earlier value.`, range);
    }
  }

  // Follow trusted native paths such as rto.minimumTimeoutNanoseconds, creating blocks if absent.
  private destination(target: object, path: string): Record<string, unknown> {
    let current = target as Record<string, unknown>;
    for (const part of path === '' ? [] : path.split('.')) {
      if (current[part] == null) current[part] = {};
      const next = current[part];
      if (typeof next !== 'object' || next === null || Array.isArray(next)) {
        throw new Error(`Invalid compiler field path ${path}.`);
      }
      current = next as Record<string, unknown>;
    }
    return current;
  }
}
