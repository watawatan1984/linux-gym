import { test, expect, type Page, type WebSocket } from "@playwright/test";
import { mkdirSync, readFileSync, readdirSync, statSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { parse } from "yaml";

const password = process.env.LINUXGYM_E2E_PASSWORD ?? "";
const contentsDir = process.env.LINUXGYM_CONTENTS_DIR ?? "../../contents";

// drill id -> solution script, read from the same contents the server uses.
function solutions(): Map<string, string> {
  const out = new Map<string, string>();
  const walk = (dir: string) => {
    for (const name of readdirSync(dir)) {
      const p = join(dir, name);
      if (statSync(p).isDirectory()) walk(p);
      else if (p.endsWith(".yaml")) {
        const d = parse(readFileSync(p, "utf8")) as { id: string; solution_script?: string };
        if (d.solution_script) out.set(d.id, d.solution_script);
      }
    }
  };
  walk(join(contentsDir, "drills"));
  return out;
}

function baseURL(): string {
  return process.env.LINUXGYM_E2E_BASE_URL ?? "http://localhost:8080";
}

function user(projectName: string): string {
  return `e2e-${projectName}`;
}

async function login(page: Page, username: string, pw: string) {
  await page.goto("/");
  await page.getByLabel("ユーザー名").fill(username);
  await page.getByLabel("パスワード").fill(pw);
  await page.getByRole("button", { name: "ログイン" }).click();
}

// Collects the terminal output the browser receives over the WebSocket.
function terminalOutput(page: Page): { text: () => string } {
  let buf = "";
  const dec = new TextDecoder();
  page.on("websocket", (ws: WebSocket) => {
    if (!ws.url().includes("/ws/terminal/")) return;
    ws.on("framereceived", (f) => {
      buf += typeof f.payload === "string" ? f.payload : dec.decode(f.payload, { stream: true });
    });
  });
  return { text: () => buf };
}

async function typeInTerminal(page: Page, line: string) {
  await page.locator(".terminal-host").click();
  await page.keyboard.insertText(line);
  await page.keyboard.press("Enter");
}

test.beforeAll(() => {
  expect(password, "LINUXGYM_E2E_PASSWORD must be set").not.toBe("");
});

test("login rejects a wrong password and accepts the right one", async ({ page }, info) => {
  await login(page, user(info.project.name), "definitely-wrong-password");
  await expect(page.getByRole("alert")).toBeVisible();
  await expect(page.getByRole("heading", { name: "今日の千本ノック" })).toHaveCount(0);
  await page.getByLabel("パスワード").fill(password);
  await page.getByRole("button", { name: "ログイン" }).click();
  await expect(page.getByRole("heading", { name: "今日の千本ノック" })).toBeVisible();
});

// Run again after `systemctl restart` in CI: the account and the session
// store survive a restart. (No wrong password here: failed logins are rate
// limited per source address, and earlier projects already used some.)
test("login works @smoke", async ({ page }, info) => {
  await login(page, user(info.project.name), password);
  await expect(page.getByRole("heading", { name: "今日の千本ノック" })).toBeVisible();
});

test("drill: a command typed in the browser terminal is graded", async ({ page }, info) => {
  const out = terminalOutput(page);
  await login(page, user(info.project.name), password);
  await expect(page.getByRole("heading", { name: "今日の千本ノック" })).toBeVisible();
  const resume = page.getByRole("button", { name: "進行中のセッションを再開" });
  if (await resume.isVisible()) await resume.click();
  else await page.getByRole("button", { name: "次の10問を始める" }).click();
  await expect(page).toHaveURL(/\/drills\/[\w-]+$/, { timeout: 90_000 });
  await expect(page.getByText("● 接続中")).toBeVisible({ timeout: 60_000 });

  // The terminal is a real shell in the sandbox: arithmetic proves the
  // keystrokes reached bash and the output came back over the WebSocket.
  await typeInTerminal(page, "echo lg-e2e-$((40+2))");
  await expect.poll(() => out.text(), { timeout: 20_000 }).toContain("lg-e2e-42");

  // Not solved yet: grading must say so.
  await page.getByRole("button", { name: "採点する" }).click();
  await expect(page.locator(".result.ng")).toBeVisible();

  // Solve the current drill by typing its model answer into the terminal
  // (base64 keeps tabs and quotes away from readline), then grade again.
  const sid = page.url().split("/").pop()!;
  const state = await page.evaluate(async (id) => (await fetch(`/api/drills/sessions/${id}`)).json(), sid);
  const drillId: string = state.item.id;
  const script = solutions().get(drillId);
  expect(script, `solution for ${drillId}`).toBeTruthy();
  const b64 = Buffer.from(script!, "utf8").toString("base64");
  await typeInTerminal(page, `echo ${b64} | base64 -d | sudo bash; echo "lg-e2e-rc=$?"`);
  await expect.poll(() => out.text(), { timeout: 60_000 }).toMatch(/lg-e2e-rc=0/);
  await page.getByRole("button", { name: "採点する" }).click();
  await expect(page.locator(".result.ok")).toBeVisible();

  await page.getByRole("button", { name: "終了" }).click();
  await expect(page.getByRole("heading", { name: "今日の千本ノック" })).toBeVisible({ timeout: 60_000 });
});

test("dictionary and scenario pages render", async ({ page }, info) => {
  await login(page, user(info.project.name), password);
  await expect(page.getByRole("heading", { name: "今日の千本ノック" })).toBeVisible();
  await page.goto("/dictionary");
  await expect(page.getByText("mdadm").first()).toBeVisible();
  await page.goto("/scenarios");
  // Ten scenarios are published; on a host without Incus they are listed
  // as unavailable with the reason instead of failing.
  await expect(page.getByText("ポート競合").first()).toBeVisible();
  await expect(page.getByText("RAID1").first()).toBeVisible();
});

test("session cookie is HttpOnly and the API needs authentication", async ({ page, request }, info) => {
  await login(page, user(info.project.name), password);
  await expect(page.getByRole("heading", { name: "今日の千本ノック" })).toBeVisible();
  const cookies = await page.context().cookies();
  expect(cookies.length).toBeGreaterThan(0);
  for (const c of cookies) expect(c.httpOnly).toBe(true);
  expect(await page.evaluate(() => document.cookie)).toBe("");
  const anon = await request.get("/api/dashboard");
  expect(anon.status()).toBe(401);
});

// Measures what a learner feels in a real browser: the page load and the
// keystroke echo through xterm.js -> WebSocket -> PTY -> back. Numbers are
// written to $LINUXGYM_BENCH_DIR/browser-<project>.json for the CI summary.
test("measure page load and terminal keystroke echo", async ({ page }, info) => {
  const out = terminalOutput(page);
  await login(page, user(info.project.name), password);
  await expect(page.getByRole("heading", { name: "今日の千本ノック" })).toBeVisible();
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "今日の千本ノック" })).toBeVisible();
  const nav = await page.evaluate(() => {
    const n = performance.getEntriesByType("navigation")[0] as PerformanceNavigationTiming;
    return { domContentLoaded: n.domContentLoadedEventEnd - n.startTime, load: n.loadEventEnd - n.startTime };
  });
  const t0 = Date.now();
  let apiMs = -1;
  const started = page.waitForResponse((r) => r.url().endsWith("/api/drills/sets") && r.request().method() === "POST", { timeout: 60_000 })
    .then(() => { apiMs = Date.now() - t0; }, () => undefined);
  const resume = page.getByRole("button", { name: "進行中のセッションを再開" });
  if (await resume.isVisible()) await resume.click();
  else await page.getByRole("button", { name: "次の10問を始める" }).click();
  await expect(page.getByText("● 接続中")).toBeVisible({ timeout: 60_000 });
  const startToTerminal = Date.now() - t0;
  await started;
  const echoes: number[] = [];
  await page.locator(".terminal-host").click();
  for (let i = 0; i < 20; i++) {
    const tok = `lgk${i}x`;
    const s = performance.now();
    await page.keyboard.insertText(`echo ${tok}$((7*6))`);
    await page.keyboard.press("Enter");
    await expect.poll(() => out.text(), { timeout: 10_000, intervals: [5] }).toContain(`${tok}42`);
    echoes.push(performance.now() - s);
  }
  echoes.sort((a, b) => a - b);
  const pct = (p: number) => echoes[Math.min(echoes.length - 1, Math.ceil(p * echoes.length) - 1)]!;
  const result = {
    project: info.project.name,
    run: info.repeatEachIndex + 1,
    page_dom_content_loaded_ms: Math.round(nav.domContentLoaded),
    page_load_ms: Math.round(nav.load),
    start_set_to_terminal_ms: startToTerminal,
    start_api_ms: apiMs,
    echo_p50_ms: Math.round(pct(0.5)),
    echo_p95_ms: Math.round(pct(0.95)),
    echo_max_ms: Math.round(echoes[echoes.length - 1]!),
  };
  info.annotations.push({ type: "bench", description: JSON.stringify(result) });
  const dir = process.env.LINUXGYM_BENCH_DIR;
  if (dir) {
    mkdirSync(dir, { recursive: true });
    writeFileSync(`${dir}/browser-${info.project.name}-${info.repeatEachIndex + 1}.json`, JSON.stringify(result, null, 2));
  }
  await page.getByRole("button", { name: "終了" }).click();
  await expect(page.getByRole("heading", { name: "今日の千本ノック" })).toBeVisible({ timeout: 60_000 });
});

// The first administrator comes from deploy/install.sh with a throwaway
// password (CI) and must replace it at the first login. Runs once (Chromium)
// because the forced change happens once per account.
test("admin: forced first password change, then adds a user who must change too", async ({ page, browser }, info) => {
  test.skip(info.project.name !== "chromium", "one run is enough: the forced change happens once");
  const adminUser = process.env.LINUXGYM_E2E_ADMIN_USER ?? "";
  const adminPw = process.env.LINUXGYM_E2E_ADMIN_PASSWORD ?? "";
  expect(adminUser, "LINUXGYM_E2E_ADMIN_USER must be set").not.toBe("");
  const adminNew = adminPw + "-changed";

  await login(page, adminUser, adminPw);
  await expect(page.getByRole("heading", { name: "パスワードの変更" })).toBeVisible();
  // Nothing else is reachable until the change is made.
  expect((await page.request.get("/api/dashboard")).status()).toBe(403);
  await page.getByLabel("いまのパスワード（受け取った仮パスワード）").fill(adminPw);
  await page.getByLabel("新しいパスワード（12 文字以上）").fill(adminNew);
  await page.getByLabel("新しいパスワード（確認）").fill(adminNew);
  await page.getByRole("button", { name: "パスワードを変更" }).click();
  await expect(page.getByRole("heading", { name: "今日の千本ノック" })).toBeVisible();

  await page.getByRole("link", { name: "マイページ" }).click();
  await expect(page.getByRole("heading", { name: "ユーザー管理（管理者）" })).toBeVisible();
  const newUser = `e2e-added-${Date.now().toString(36)}`;
  const tempPw = `temp-${Math.random().toString(36).slice(2)}-pass`;
  const form = page.getByRole("form", { name: "ユーザー追加" });
  await form.getByLabel("ユーザー名").fill(newUser);
  await form.getByLabel("表示名（任意）").fill("追加された人");
  await form.getByLabel("仮パスワード").fill(tempPw);
  await form.getByRole("button", { name: "ユーザーを追加" }).click();
  await expect(page.getByRole("status")).toContainText(newUser);
  await expect(page.getByRole("table", { name: "ユーザー一覧" })).toContainText(newUser);
  await page.getByRole("button", { name: "ログアウト" }).click();

  // The new user: forced change, then a display name; no admin tools.
  const ctx = await browser.newContext({ baseURL: baseURL() });
  const p2 = await ctx.newPage();
  await login(p2, newUser, tempPw);
  await expect(p2.getByRole("heading", { name: "パスワードの変更" })).toBeVisible();
  await p2.getByLabel("いまのパスワード（受け取った仮パスワード）").fill(tempPw);
  await p2.getByLabel("新しいパスワード（12 文字以上）").fill(tempPw + "-mine");
  await p2.getByLabel("新しいパスワード（確認）").fill(tempPw + "-mine");
  await p2.getByRole("button", { name: "パスワードを変更" }).click();
  await expect(p2.getByRole("heading", { name: "今日の千本ノック" })).toBeVisible();
  await p2.getByRole("link", { name: "マイページ" }).click();
  await p2.getByRole("textbox", { name: /^表示名（32 文字まで/ }).fill("テスト太郎");
  await p2.getByRole("button", { name: "表示名を保存" }).click();
  await expect(p2.getByRole("status")).toContainText("保存しました");
  await expect(p2.locator(".nav")).toContainText("テスト太郎");
  await expect(p2.getByRole("heading", { name: "ユーザー管理（管理者）" })).toHaveCount(0);
  expect((await p2.request.get("/api/admin/users")).status()).toBe(403);
  await ctx.close();
});

test("a normal user sees no admin tools and the admin API refuses them", async ({ page }, info) => {
  await login(page, user(info.project.name), password);
  await expect(page.getByRole("heading", { name: "今日の千本ノック" })).toBeVisible();
  await page.getByRole("link", { name: "マイページ" }).click();
  await expect(page.getByRole("heading", { name: "マイページ" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "ユーザー管理（管理者）" })).toHaveCount(0);
  expect((await page.request.get("/api/admin/users")).status()).toBe(403);
  const anon = await page.context().browser()!.newContext({ baseURL: baseURL() });
  expect((await anon.request.get("/api/admin/users")).status()).toBe(401);
  expect((await anon.request.get("/api/auth/me")).status()).toBe(401);
  await anon.close();
});
