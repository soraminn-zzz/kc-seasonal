import { describe, expect, it } from "vitest";
import { parseOwnership } from "./ownership";

describe("parseOwnership", () => {
  const now = new Date("2026-11-29T00:00:00Z");

  it("reads a fleet analysis code", () => {
    const o = parseOwnership('[{"id":1,"ship_id":83,"lv":99},{"id":2,"ship_id":277,"lv":1},{"id":3,"ship_id":83,"lv":5}]', now);
    expect(o.shipIds).toEqual([83, 277]);
    expect(o.count).toBe(3);
    expect(o.importedAt).toBe("2026-11-29T00:00:00.000Z");
  });

  it("reads api_ prefixed entries", () => {
    expect(parseOwnership('[{"api_id":1,"api_ship_id":56}]', now).shipIds).toEqual([56]);
  });

  it("reads the port response", () => {
    const port = 'svdata={"api_result":1,"api_data":{"api_ship":[{"api_id":10,"api_ship_id":131},{"api_id":11,"api_ship_id":56}]}}';
    expect(parseOwnership(port, now).shipIds).toEqual([56, 131]);
  });

  it("rejects bad input", () => {
    expect(() => parseOwnership("", now)).toThrow();
    expect(() => parseOwnership("not json", now)).toThrow();
    expect(() => parseOwnership('{"a":1}', now)).toThrow();
    expect(() => parseOwnership('[{"x":1}]', now)).toThrow();
  });
});
