import type { Graphic } from "./types";

// An Entry is one card: a graphic, or the graphics of remodel stages that
// have exactly the same picture (e.g. 瑞鳳改二 and 瑞鳳改二乙 in the 2024
// Halloween outfit; found by cmd/same-images). Stages whose pictures differ
// even a little stay separate cards.
export interface Entry {
  key: string;
  stages: Graphic[]; // remodel order (card number)
  lead: Graphic; // stages[0]
}

export function entryKey(g: Graphic): string {
  return g.same_image_as ? `s${g.same_image_as}` : `g${g.id}`;
}

export function groupStages(graphics: Graphic[]): Entry[] {
  const byKey = new Map<string, Graphic[]>();
  for (const g of graphics) {
    const k = entryKey(g);
    const list = byKey.get(k);
    if (list) list.push(g);
    else byKey.set(k, [g]);
  }
  return [...byKey].map(([key, stages]) => {
    stages.sort((a, b) => (a.ship?.sort_no ?? 0) - (b.ship?.sort_no ?? 0) || a.id - b.id);
    return { key, stages, lead: stages[0] };
  });
}

// stageLabel names the stages compactly: "瑞鳳改二／改二乙", "村雨／改二".
export function stagesLabel(e: Entry): string {
  const names = e.stages.map((g) => g.ship?.name_ja ?? g.npc_name ?? "");
  if (names.length === 1) return names[0];
  const first = names[0];
  // The common start of all names, cut back to the ship name before "改"
  // (瑞鳳改二 and 瑞鳳改二乙 share 瑞鳳改二, shown as 瑞鳳改二／改二乙).
  let prefix = first;
  for (const n of names.slice(1)) {
    while (prefix && !n.startsWith(prefix)) prefix = prefix.slice(0, -1);
  }
  const kai = prefix.indexOf("改");
  if (kai > 0) prefix = prefix.slice(0, kai);
  prefix = prefix.trimEnd();
  const rest = names.slice(1).map((n) => (prefix && n.length > prefix.length ? n.slice(prefix.length) : n));
  return [first, ...rest].join("／");
}
