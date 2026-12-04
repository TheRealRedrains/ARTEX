import catalog from "./screen-catalog.json";
import type { UITranslate } from "./use-ui-translation";

// Translate only product-authored messages at explicit UI boundaries. Never run
// this over reports, prompts, request bodies, user names or arbitrary AI output.
// Both the Chinese and the English text of each catalog entry map back to its key,
// so a fixed message renders in the active language whichever form it arrives in.
const fixedKeys = new Map<string, string>();
for (const [key, pair] of Object.entries(catalog)) {
  if (!fixedKeys.has(pair[0])) fixedKeys.set(pair[0], key);
}
for (const [key, pair] of Object.entries(catalog)) {
  if (!fixedKeys.has(pair[1])) fixedKeys.set(pair[1], key);
}

// legacy-compat: "最多 N 个字符" is the legacy Chinese backend wording; the English form is also accepted.
const characterLimitPattern = /^(?:最多 (\d+) 个字符|(?:Use at most|At most|Maximum of|Up to) (\d+) characters?)$/i;

export function translateFixedUIText(text: string, ui: UITranslate): string {
  const key = fixedKeys.get(text);
  if (key) return ui(key);
  const limit = characterLimitPattern.exec(text);
  if (limit) return ui("screen.scopeCharacterLimit", { count: Number(limit[1] ?? limit[2]) });
  return text;
}

// legacy-compat: older stored Repeater state names the default group "默认" (Chinese); new state uses "Default".
const DEFAULT_GROUP_NAMES = new Set(["Default", "默认"]);

export function repeaterGroupLabel(group: { id: string; name: string }, ui: UITranslate): string {
  return group.id === "default" && DEFAULT_GROUP_NAMES.has(group.name)
    ? translateFixedUIText(group.name, ui)
    : group.name;
}

export type CatalogMatch = { key: string; values: Record<string, string | number> };

// Builds a matcher that recognizes the English text of catalog entries (keys under
// `prefix`), including {{placeholders}}, so server messages map back to their key and
// render in the active language. Used next to the legacy Chinese lookups.
export function englishCatalogMatcher(
  pairs: Record<string, readonly string[]>,
  prefix: string,
): (value: string) => CatalogMatch | undefined {
  const entries = Object.entries(pairs)
    .filter(([key]) => key.startsWith(prefix))
    .map(([rawKey, pair]) => {
      const plural = /_(?:zero|one|two|few|many|other)$/.exec(rawKey);
      const key = plural ? rawKey.slice(0, plural.index) : rawKey;
      const names: string[] = [];
      const source = (pair[1] ?? "")
        .split(/(\{\{\w+\}\})/)
        .map((part) => {
          const name = /^\{\{(\w+)\}\}$/.exec(part)?.[1];
          if (name) {
            names.push(name);
            return "([\\s\\S]+?)";
          }
          return part.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
        })
        .join("");
      return { key, names, pattern: new RegExp(`^${source}$`) };
    })
    // Prefer the most specific (longest) template when several match.
    .sort((a, b) => b.pattern.source.length - a.pattern.source.length);
  return (value) => {
    for (const entry of entries) {
      const match = entry.pattern.exec(value);
      if (!match) continue;
      const values: Record<string, string | number> = {};
      entry.names.forEach((name, index) => {
        values[name] = name === "count" ? Number(match[index + 1]) : match[index + 1];
      });
      return { key: entry.key, values };
    }
    return undefined;
  };
}
