// Shapes of the JSON API (see the Go package internal/api).

export type Category = "spring" | "summer" | "autumn" | "winter" | "other";

export interface Ship {
  id: number;
  name_ja: string;
  name_en: string;
  ship_type_id: number;
  ship_type_name: string;
  sort_no: number;
  base_id: number;
  graphic_count: number;
}

export interface Section {
  id: number;
  name_ja: string;
  group_ja: string;
  category: Category;
  sort_order: number;
  graphic_count: number;
}

export interface Image {
  url: string;
  width: number;
  height: number;
}

export interface Images {
  full?: Image;
  thumb?: Image;
}

export interface Graphic {
  id: number;
  kind: "ship" | "npc";
  ship?: Ship;
  npc_name?: string;
  year: number;
  section_id: number;
  mode_ja?: string;
  costume: string;
  same_image_as?: number; // first graphic of remodel stages with the same picture
  normal: Images;
  damaged?: Images;
  related?: number[];
}

export interface Costume {
  name: string;
  order: number;
  graphic_count: number;
}
