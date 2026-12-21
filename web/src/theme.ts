// Colour theme: follow the OS ("auto"), or a fixed light or dark choice
// kept in localStorage. The stylesheet reads <html data-theme>.
export type Theme = "auto" | "light" | "dark";
const KEY = "lg-theme";
const order: Theme[] = ["auto", "light", "dark"];
export const themeLabel: Record<Theme, string> = { auto: "自動", light: "ライト", dark: "ダーク" };

export function readTheme(): Theme {
  try {
    const v = localStorage.getItem(KEY);
    return v === "light" || v === "dark" ? v : "auto";
  } catch {
    return "auto";
  }
}

export function applyTheme(t: Theme, root: HTMLElement = document.documentElement): void {
  if (t === "auto") root.removeAttribute("data-theme");
  else root.setAttribute("data-theme", t);
  try {
    if (t === "auto") localStorage.removeItem(KEY);
    else localStorage.setItem(KEY, t);
  } catch { /* private mode: the choice lasts for this page only */ }
}

export function nextTheme(t: Theme): Theme {
  return order[(order.indexOf(t) + 1) % order.length]!;
}
