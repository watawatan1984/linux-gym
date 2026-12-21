import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";

// The design tokens in styles.css, checked for WCAG 2.x AA contrast in both
// colour schemes: 4.5:1 for text, 3:1 for the input borders (non-text UI).
const css = readFileSync("src/styles.css", "utf8") // vitest runs in web/;
const root = css.slice(css.indexOf(":root {"), css.indexOf("}", css.indexOf(":root {")));

function token(name: string): [string, string] {
  const m = new RegExp(`--${name}:\\s*light-dark\\((#[0-9a-f]{6}),\\s*(#[0-9a-f]{6})\\)`).exec(root);
  if (!m) throw new Error(`token --${name} is not a light-dark() pair`);
  return [m[1]!, m[2]!];
}

function luminance(hex: string): number {
  const c = [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255)
    .map((v) => (v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4));
  return 0.2126 * c[0]! + 0.7152 * c[1]! + 0.0722 * c[2]!;
}

function contrast(a: string, b: string): number {
  const [x, y] = [luminance(a), luminance(b)].sort((p, q) => q - p);
  return (x! + 0.05) / (y! + 0.05);
}

const text: [string, string][] = [
  ["fg", "bg"], ["fg", "surface"], ["fg", "surface-2"],
  ["fg-2", "bg"], ["fg-2", "surface"], ["fg-2", "surface-2"],
  ["muted", "bg"], ["muted", "surface"], ["muted", "surface-2"],
  ["accent", "bg"], ["accent", "surface"], ["accent", "accent-soft"], ["on-accent", "accent"],
  ["ok", "surface"], ["ok", "ok-soft"], ["ng", "surface"], ["ng", "ng-soft"], ["warn", "surface"], ["warn", "warn-soft"],
];

describe("design tokens", () => {
  for (const [scheme, i] of [["light", 0], ["dark", 1]] as const) {
    for (const [fg, bg] of text) {
      it(`${scheme}: --${fg} on --${bg} is at least 4.5:1`, () => {
        expect(contrast(token(fg)[i], token(bg)[i])).toBeGreaterThanOrEqual(4.5);
      });
    }
    it(`${scheme}: input borders are at least 3:1 against the page and surfaces`, () => {
      for (const bg of ["bg", "surface"]) expect(contrast(token("line-strong")[i], token(bg)[i])).toBeGreaterThanOrEqual(3);
    });
  }
  it("terminal toolbar text is readable on its fixed dark background", () => {
    for (const fg of ["#e6e6e9", "#c6c6cc", "#9c9ca6", "#5ee08f", "#ff7b7b", "#ffc95a"]) expect(contrast(fg, "#1d1e24")).toBeGreaterThanOrEqual(4.5);
    expect(contrast("#0a0a0c", "#93acff")).toBeGreaterThanOrEqual(4.5);
  });
});
