import type { Costume, Graphic, Section, Ship } from "./types";

// In the static site (Cloudflare Pages) the API responses are JSON files
// written by cmd/export; in development the Go server answers /api.
const staticData = import.meta.env.VITE_STATIC_DATA === "1";
const url = (name: string) => (staticData ? `/data/${name}.json` : `/api/${name}`);

async function get<T>(path: string): Promise<T> {
  const res = await fetch(path);
  if (!res.ok) {
    let msg = `${res.status} ${res.statusText}`;
    try {
      msg = ((await res.json()) as { error?: string }).error ?? msg;
    } catch {
      // keep the status text
    }
    throw new Error(msg);
  }
  return (await res.json()) as T;
}

export interface Catalog {
  graphics: Graphic[];
  costumes: Costume[];
  sections: Section[];
  ships: Ship[];
}

// The whole catalog is small (about 80 KB gzipped), so it is loaded once
// and filtered in the browser.
export async function loadCatalog(): Promise<Catalog> {
  const [g, c, s, sh] = await Promise.all([
    get<{ graphics: Graphic[] }>(url("graphics")),
    get<{ costumes: Costume[] }>(url("costumes")),
    get<{ sections: Section[] }>(url("sections")),
    get<{ ships: Ship[] }>(url("ships")),
  ]);
  return { graphics: g.graphics, costumes: c.costumes, sections: s.sections, ships: sh.ships };
}
