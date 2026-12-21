import { afterEach, describe, expect, it } from "vitest";
import { applyTheme, nextTheme, readTheme } from "./theme";

describe("theme", () => {
  afterEach(() => applyTheme("auto"));
  it("cycles auto, light, dark", () => {
    expect(nextTheme("auto")).toBe("light");
    expect(nextTheme("light")).toBe("dark");
    expect(nextTheme("dark")).toBe("auto");
  });
  it("stores a fixed choice and sets data-theme", () => {
    applyTheme("dark");
    expect(document.documentElement.dataset.theme).toBe("dark");
    expect(readTheme()).toBe("dark");
  });
  it("auto follows the OS: no attribute, nothing stored", () => {
    applyTheme("light");
    applyTheme("auto");
    expect(document.documentElement.hasAttribute("data-theme")).toBe(false);
    expect(readTheme()).toBe("auto");
  });
});
