import { describe, expect, it } from "vitest";
import { heatDays, heatLevel } from "./pages/Dashboard";

describe("heatmap", () => {
  it("fills 84 days ending today, oldest first", () => {
    const h = heatDays(null, new Date(2026, 11, 21));
    expect(h.days).toHaveLength(84);
    expect(h.days[83]!.date).toBe("2026-12-21");
    expect(h.days[0]!.date).toBe("2026-09-29");
    expect(h.days.every((d) => d.level === 0)).toBe(true);
  });
  it("puts the server's sparse days in place", () => {
    const h = heatDays([{ Date: "2026-12-20", DrillsSolvedCount: 30, ScenariosClearedCount: 1, ActiveStudySec: 0 }], new Date(2026, 11, 21));
    expect(h.days[82]).toEqual({ date: "2026-12-20", drills: 30, scenarios: 1, level: 4 });
  });
  it("pads so columns start on Monday", () => {
    // 2026-09-29 is a Tuesday: one blank cell before it.
    expect(heatDays(null, new Date(2026, 11, 21)).lead).toBe(1);
  });
  it("levels: 0 for nothing, 1 for a few drills, capped at 4", () => {
    expect(heatLevel(0, 0)).toBe(0);
    expect(heatLevel(1, 0)).toBe(1);
    expect(heatLevel(13, 0)).toBe(1);
    expect(heatLevel(14, 0)).toBe(2);
    expect(heatLevel(100, 3)).toBe(4);
  });
});
