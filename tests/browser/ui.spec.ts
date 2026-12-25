import { test, expect, type Page } from "@playwright/test";
import { mkdirSync, writeFileSync } from "node:fs";

// Screens and web-vitals for the UI review. Runs only when
// LINUXGYM_UI_DIR is set (the ui workflow); the normal browser suite skips
// it. Screenshots go to $LINUXGYM_UI_DIR/shots, measurements to
// $LINUXGYM_UI_DIR/vitals-<project>.json, and every screen is compared with
// its committed baseline in __screenshots__/<project>/ (toHaveScreenshot).
// Parts that change from run to run are masked: the terminal, the drill
// text (the set is drawn per user) and the calendar heatmap.
const dir = process.env.LINUXGYM_UI_DIR ?? "";
const user = process.env.LINUXGYM_UI_USER ?? "";
const password = process.env.LINUXGYM_E2E_PASSWORD ?? "";

test.skip(!dir, "set LINUXGYM_UI_DIR to capture the UI");

async function signIn(page: Page) {
  await page.goto("/");
  await page.getByLabel("ユーザー名").fill(user);
  await page.getByLabel("パスワード").fill(password);
  await page.getByRole("button", { name: "ログイン" }).click();
  await expect(page.getByRole("heading", { name: "今日の千本ノック" })).toBeVisible();
}

async function settle(page: Page) {
  await page.waitForLoadState("networkidle");
  await page.evaluate(() => document.fonts.ready);
  await page.waitForTimeout(300);
}

async function shot(page: Page, name: string, baseline: string) {
  await settle(page);
  mkdirSync(`${dir}/shots`, { recursive: true });
  await page.screenshot({ path: `${dir}/shots/${name}.png`, fullPage: false, animations: "disabled" });
  const mask = [".terminal-host", ".heatmap", ".left h1", ".left .md", ".left .chips", ".progress-head"].map((s) => page.locator(s));
  await expect.soft(page).toHaveScreenshot(`${baseline}.png`, { animations: "disabled", caret: "hide", mask, maxDiffPixelRatio: 0.02 });
}

for (const scheme of ["dark", "light"] as const) {
  test(`screens (${scheme})`, async ({ page }, info) => {
    test.skip(info.project.name === "mobile" && scheme === "light", "mobile is captured in dark only");
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    const n = (s: string) => `${info.project.name}-${scheme}-${s}`;
    const b = (s: string) => `${scheme}-${s}`;
    await page.goto("/");
    await expect(page.getByRole("button", { name: "ログイン" })).toBeVisible();
    await shot(page, n("1-login"), b("1-login"));
    await signIn(page);
    await shot(page, n("2-dashboard"), b("2-dashboard"));
    await page.getByRole("radio", { name: "初級" }).check();
    await page.getByRole("button", { name: "反射トレーニングを始める" }).click();
    await expect(page.getByRole("heading", { name: "反射トレーニング", level: 1 })).toBeVisible();
    await shot(page, n("7-reflex"), b("7-reflex"));
    await page.getByRole("button", { name: "初級を始める" }).click();
    await page.locator(".reflex-line input").fill("ls -l");
    await page.keyboard.press("Enter");
    await expect(page.locator(".result")).toBeVisible();
    await shot(page, n("8-reflex-mistake"), b("8-reflex-mistake"));
    await page.getByRole("button", { name: "やめる" }).click();
    await page.getByRole("link", { name: "シナリオ" }).click();
    await shot(page, n("4-scenarios"), b("4-scenarios"));
    await page.getByRole("link", { name: "辞書" }).click();
    await shot(page, n("5-dictionary"), b("5-dictionary"));
    await page.getByRole("link", { name: "マイページ" }).click();
    await expect(page.getByRole("heading", { name: "マイページ" })).toBeVisible();
    await shot(page, n("6-mypage"), b("6-mypage"));
    await page.getByRole("link", { name: "ダッシュボード" }).click();
    const resume = page.getByRole("button", { name: "進行中のセッションを再開" });
    if (await resume.isVisible()) await resume.click();
    else await page.getByRole("button", { name: "次の10問を始める" }).click();
    await expect(page.getByText("● 接続中")).toBeVisible({ timeout: 60_000 });
    await page.waitForTimeout(800);
    await shot(page, n("3-drill"), b("3-drill"));
    await page.getByRole("button", { name: "終了" }).click();
    await expect(page.getByRole("heading", { name: "今日の千本ノック" })).toBeVisible({ timeout: 60_000 });
  });
}

// Lab web-vitals in a real browser: LCP and CLS of the login page and the
// dashboard, and the slowest interaction (Event Timing, the basis of INP)
// over a typical session. Chromium only: Event Timing is Chromium's.
test("web vitals", async ({ page }, info) => {
  test.skip(info.project.name !== "chromium" && info.project.name !== "mobile", "Chromium engines only");
  await page.addInitScript(() => {
    const w = window as unknown as { __lg: { lcp: number; cls: number; inp: number; events: number } };
    w.__lg = { lcp: 0, cls: 0, inp: 0, events: 0 };
    new PerformanceObserver((l) => { for (const e of l.getEntries()) w.__lg.lcp = e.startTime; }).observe({ type: "largest-contentful-paint", buffered: true });
    new PerformanceObserver((l) => {
      for (const e of l.getEntries() as (PerformanceEntry & { value: number; hadRecentInput: boolean })[]) if (!e.hadRecentInput) w.__lg.cls += e.value;
    }).observe({ type: "layout-shift", buffered: true });
    new PerformanceObserver((l) => {
      for (const e of l.getEntries() as (PerformanceEntry & { interactionId?: number })[]) {
        if (!e.interactionId) continue;
        w.__lg.events++;
        w.__lg.inp = Math.max(w.__lg.inp, e.duration);
      }
    }).observe({ type: "event", buffered: true, durationThreshold: 16 } as PerformanceObserverInit);
  });
  const read = () => page.evaluate(() => (window as unknown as { __lg: { lcp: number; cls: number; inp: number; events: number } }).__lg);
  await page.goto("/");
  await expect(page.getByRole("button", { name: "ログイン" })).toBeVisible();
  await settle(page);
  const login = await read();
  await signIn(page);
  await settle(page);
  // A fresh navigation so the dashboard's own LCP and CLS are measured.
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "今日の千本ノック" })).toBeVisible();
  await settle(page);
  const dash = await read();
  // Typical interactions: navigate around, start and end a set.
  for (const name of ["シナリオ", "辞書", "マイページ", "ダッシュボード"]) {
    await page.getByRole("link", { name }).click();
    await settle(page);
  }
  const resume = page.getByRole("button", { name: "進行中のセッションを再開" });
  if (await resume.isVisible()) await resume.click();
  else await page.getByRole("button", { name: "次の10問を始める" }).click();
  await expect(page.getByText("● 接続中")).toBeVisible({ timeout: 60_000 });
  await page.locator(".terminal-host").click();
  await page.keyboard.type("echo hi", { delay: 30 });
  await page.keyboard.press("Enter");
  await page.waitForTimeout(500);
  const after = await read();
  await page.getByRole("button", { name: "終了" }).click();
  await expect(page.getByRole("heading", { name: "今日の千本ノック" })).toBeVisible({ timeout: 60_000 });
  const out = {
    project: info.project.name,
    login_lcp_ms: Math.round(login.lcp), login_cls: +login.cls.toFixed(4),
    dashboard_lcp_ms: Math.round(dash.lcp), dashboard_cls: +dash.cls.toFixed(4),
    slowest_interaction_ms: Math.round(after.inp), interactions_over_16ms: after.events,
  };
  mkdirSync(dir, { recursive: true });
  writeFileSync(`${dir}/vitals-${info.project.name}.json`, JSON.stringify(out, null, 2));
  info.annotations.push({ type: "vitals", description: JSON.stringify(out) });
});
