import { describe, expect, it } from "vitest";
import { match } from "./router";

describe("router.match", () => {
  it("extracts params", () => {
    expect(match("/drills/:id", "/drills/abc")).toEqual({ id: "abc" });
    expect(match("/scenarios/play/:id", "/scenarios/play/x%2Fy")).toEqual({ id: "x/y" });
  });
  it("rejects mismatches", () => {
    expect(match("/drills/:id", "/drills")).toBeNull();
    expect(match("/a/b", "/a/c")).toBeNull();
  });
});
