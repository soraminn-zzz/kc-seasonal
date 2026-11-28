// Reads the ships a player owns from text pasted by the player:
//  - a 艦隊分析 (fleet analysis) code: [{"id":..,"ship_id":..,"lv":..}, ...]
//  - the same with api_ prefixes: [{"api_ship_id":..}, ...]
//  - the game's "port" response: svdata={"api_data":{"api_ship":[...]}}
// Nothing is sent anywhere; the result is kept in the browser.

export interface Ownership {
  shipIds: number[]; // ship master IDs (remodel stage), unique, sorted
  count: number; // number of ships (with duplicates)
  importedAt: string; // ISO date
}

function shipIdOf(v: unknown): number | undefined {
  if (typeof v !== "object" || v === null) return undefined;
  const o = v as Record<string, unknown>;
  const id = o.api_ship_id ?? o.ship_id;
  return typeof id === "number" && Number.isInteger(id) && id > 0 ? id : undefined;
}

export function parseOwnership(text: string, now = new Date()): Ownership {
  let s = text.trim();
  if (s === "") throw new Error("貼り付けた内容が空です。");
  s = s.replace(/^svdata=/, "");
  let data: unknown;
  try {
    data = JSON.parse(s);
  } catch {
    throw new Error("JSON として読めませんでした。艦隊分析コード、または port の応答をそのまま貼り付けてください。");
  }
  let list: unknown = data;
  if (!Array.isArray(list) && typeof list === "object" && list !== null) {
    const o = list as Record<string, unknown>;
    const apiData = (o.api_data ?? o) as Record<string, unknown>;
    list = apiData.api_ship ?? apiData.ships;
  }
  if (!Array.isArray(list)) {
    throw new Error("艦娘の一覧が見つかりませんでした。");
  }
  const ids = list.map(shipIdOf).filter((x): x is number => x !== undefined);
  if (ids.length === 0) {
    throw new Error("艦娘の ID（ship_id / api_ship_id）が見つかりませんでした。");
  }
  return {
    shipIds: [...new Set(ids)].sort((a, b) => a - b),
    count: ids.length,
    importedAt: now.toISOString(),
  };
}
