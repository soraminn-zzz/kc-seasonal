import type { Entry } from "./entries";
import type { Graphic, Section } from "./types";

export interface Filters {
  costume: string; // "": any
  mode: string; // "": any
  year: number; // 0: any
  shipTypeId: number; // 0: any
  query: string; // part of a ship / NPC name
  owned: "" | "owned" | "missing";
  favoritesOnly: boolean;
  kind: "" | "ship" | "npc";
  sort: "new" | "old" | "card";
}

export const emptyFilters: Filters = {
  costume: "",
  mode: "",
  year: 0,
  shipTypeId: 0,
  query: "",
  owned: "",
  favoritesOnly: false,
  kind: "",
  sort: "new",
};

export function nameOf(g: Graphic): string {
  return g.ship?.name_ja ?? g.npc_name ?? "";
}

// isOwned: the player owns a ship of exactly this remodel stage.
export function isOwned(g: Graphic, owned: Set<number>): boolean {
  return g.ship !== undefined && owned.has(g.ship.id);
}

// An entry is owned when one of its stages is.
export function entryOwned(e: Entry, owned: Set<number>): boolean {
  return e.stages.some((g) => isOwned(g, owned));
}

export function entryFavorite(e: Entry, favorites: Set<number>): boolean {
  return e.stages.some((g) => favorites.has(g.id));
}

function normalize(s: string): string {
  // Full-width letters and digits to half-width, lower case, no spaces.
  return s
    .normalize("NFKC")
    .toLowerCase()
    .replace(/\s+/g, "");
}

export function applyFilters(
  entries: Entry[],
  sections: Map<number, Section>,
  f: Filters,
  owned: Set<number>,
  favorites: Set<number>,
): Entry[] {
  const q = normalize(f.query);
  const out = entries.filter((e) => {
    const g = e.lead; // year, section, costume and mode are the same for all stages
    if (f.kind && g.kind !== f.kind) return false;
    if (f.year && g.year !== f.year) return false;
    if (f.costume && g.costume !== f.costume) return false;
    if (f.mode && g.mode_ja !== f.mode) return false;
    if (f.shipTypeId && !e.stages.some((s) => s.ship?.ship_type_id === f.shipTypeId)) return false;
    if (f.favoritesOnly && !entryFavorite(e, favorites)) return false;
    if (f.owned === "owned" && !entryOwned(e, owned)) return false;
    if (f.owned === "missing" && (g.kind !== "ship" || entryOwned(e, owned))) return false;
    if (q) {
      const names = e.stages.flatMap((s) => [nameOf(s), s.ship?.name_en ?? ""]).concat(g.mode_ja ?? "").map(normalize);
      if (!names.some((n) => n.includes(q))) return false;
    }
    return true;
  });
  const sectionOrder = (e: Entry) => sections.get(e.lead.section_id)?.sort_order ?? 0;
  const card = (e: Entry) => e.lead.ship?.sort_no ?? Number.MAX_SAFE_INTEGER;
  const id = (e: Entry) => e.lead.id;
  out.sort((a, b) => {
    const ya = a.lead.year,
      yb = b.lead.year;
    switch (f.sort) {
      case "old":
        return ya - yb || sectionOrder(a) - sectionOrder(b) || card(a) - card(b) || id(a) - id(b);
      case "card":
        return card(a) - card(b) || yb - ya || sectionOrder(a) - sectionOrder(b) || id(a) - id(b);
      default:
        return yb - ya || sectionOrder(a) - sectionOrder(b) || card(a) - card(b) || id(a) - id(b);
    }
  });
  return out;
}

// modesOf counts the mode names of the entries of a costume, most common first.
export function modesOf(entries: Entry[], costume: string): [string, number][] {
  const counts = new Map<string, number>();
  for (const { lead: g } of entries) {
    if (g.costume !== costume || !g.mode_ja) continue;
    counts.set(g.mode_ja, (counts.get(g.mode_ja) ?? 0) + 1);
  }
  return [...counts].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0], "ja"));
}
