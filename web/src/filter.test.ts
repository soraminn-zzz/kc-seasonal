import { describe, expect, it } from "vitest";
import { groupStages } from "./entries";
import { applyFilters, emptyFilters, modesOf } from "./filter";
import type { Graphic, Section } from "./types";

const summer: Section = { id: 1, name_ja: "夏季", group_ja: "", category: "summer", sort_order: 9, graphic_count: 0 };
const xmas: Section = { id: 2, name_ja: "クリスマス", group_ja: "", category: "winter", sort_order: 11, graphic_count: 0 };
const sections = new Map([
  [1, summer],
  [2, xmas],
]);
const ship = (id: number, name: string, sort: number) => ({
  id, name_ja: name, name_en: name, ship_type_id: id === 56 ? 3 : 11, ship_type_name: "", sort_no: sort, base_id: id, graphic_count: 1,
});
const g = (id: number, s: ReturnType<typeof ship>, year: number, sec: number, mode = ""): Graphic => ({
  id, kind: "ship", ship: s, year, section_id: sec, mode_ja: mode, costume: mode.startsWith("水着") ? "水着" : "Xmas",
  normal: {},
});
const data: Graphic[] = [
  g(1, ship(83, "赤城", 6), 2020, 1, "水着mode"),
  g(2, ship(277, "赤城改", 106), 2021, 2),
  g(3, ship(56, "那珂", 56), 2013, 2),
  { id: 9, kind: "npc", npc_name: "Mamiya", year: 2016, section_id: 1, costume: "水着", normal: {} },
];

const ids = (es: ReturnType<typeof groupStages>) => es.map((x) => x.lead.id);
const entries = groupStages(data);

describe("applyFilters", () => {
  const none = new Set<number>();
  it("sorts newest first by default", () => {
    expect(ids(applyFilters(entries, sections, emptyFilters, none, none))).toEqual([2, 1, 9, 3]);
  });
  it("filters by costume and name", () => {
    expect(ids(applyFilters(entries, sections, { ...emptyFilters, costume: "Xmas" }, none, none))).toEqual([2, 3]);
    expect(ids(applyFilters(entries, sections, { ...emptyFilters, query: "赤城" }, none, none))).toEqual([2, 1]);
    expect(ids(applyFilters(entries, sections, { ...emptyFilters, query: "水着" }, none, none))).toEqual([1]);
  });
  it("filters by ownership and favorites", () => {
    const owned = new Set([277]);
    expect(ids(applyFilters(entries, sections, { ...emptyFilters, owned: "owned" }, owned, none))).toEqual([2]);
    expect(ids(applyFilters(entries, sections, { ...emptyFilters, owned: "missing" }, owned, none))).toEqual([1, 3]);
    expect(ids(applyFilters(entries, sections, { ...emptyFilters, favoritesOnly: true }, none, new Set([3])))).toEqual([3]);
  });
  it("sorts by card number", () => {
    expect(ids(applyFilters(entries, sections, { ...emptyFilters, sort: "card" }, none, none))).toEqual([1, 3, 2, 9]);
  });
});

describe("modes", () => {
  const none = new Set<number>();
  it("filters by mode and lists the modes of a section", () => {
    expect(ids(applyFilters(entries, sections, { ...emptyFilters, mode: "水着mode" }, none, none))).toEqual([1]);
    const more = [...data, g(4, ship(56, "那珂", 56), 2014, 1, "水着mode"), g(5, ship(83, "赤城", 6), 2021, 1, "水着差分mode")];
    expect(modesOf(groupStages(more), "水着")).toEqual([
      ["水着mode", 2],
      ["水着差分mode", 1],
    ]);
  });
});
