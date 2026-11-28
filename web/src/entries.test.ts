import { describe, expect, it } from "vitest";
import { groupStages, stagesLabel } from "./entries";
import type { Graphic } from "./types";

const g = (id: number, name: string, sort: number, base: number, year: number, mode: string, same?: number): Graphic => ({
  id,
  kind: "ship",
  ship: { id: id + 1000, name_ja: name, name_en: name, ship_type_id: 7, ship_type_name: "", sort_no: sort, base_id: base, graphic_count: 1 },
  year,
  section_id: 1,
  mode_ja: mode,
  costume: "",
  same_image_as: same,
  normal: {},
});

describe("groupStages", () => {
  it("puts only stages with the same picture together, in card order", () => {
    const es = groupStages([
      g(2, "瑞鳳改二乙", 360, 116, 2024, "ハロウィンmode", 1),
      g(1, "瑞鳳改二", 355, 116, 2024, "ハロウィンmode", 1),
      g(3, "瑞鳳改二", 355, 116, 2023, "晴れ着mode"),
      g(4, "村雨", 81, 44, 2020, "F作業mode"), // same costume, slightly different picture
      g(5, "村雨改二", 298, 44, 2020, "F作業mode"),
    ]);
    expect(es.map((e) => e.stages.map((s) => s.id))).toEqual([[1, 2], [3], [4], [5]]);
    expect(es.map(stagesLabel)).toEqual(["瑞鳳改二／改二乙", "瑞鳳改二", "村雨", "村雨改二"]);
  });

  it("labels stages of different names in full", () => {
    const es = groupStages([g(1, "春日丸", 1, 9, 2022, "水着mode", 1), g(2, "大鷹", 2, 9, 2022, "水着mode", 1), g(3, "Fletcher改 Mod.2", 4, 8, 2020, "水着mode", 4), g(4, "Fletcher改", 3, 8, 2020, "水着mode", 4)]);
    expect(es.map(stagesLabel)).toEqual(["春日丸／大鷹", "Fletcher改／改 Mod.2"]);
  });
});
