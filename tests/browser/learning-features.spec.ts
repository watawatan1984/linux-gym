import { expect, test, type Page } from "@playwright/test";
import { stripVTControlCharacters } from "node:util";

async function login(page: Page, project: string) {
  const password = process.env.LINUXGYM_E2E_PASSWORD;
  expect(password, "LINUXGYM_E2E_PASSWORD must be set").toBeTruthy();
  await page.goto("/");
  await page.getByLabel("ユーザー名").fill(`e2e-${project}`);
  await page.getByLabel("パスワード").fill(password!);
  await page.getByRole("button", {name: "ログイン"}).click();
  await expect(page.getByRole("heading", {name: "基礎コマンド練習"})).toBeVisible();
}

test.afterEach(async ({page}) => {
  if (page.isClosed() || page.url() === "about:blank") return;
  await page.evaluate(async () => {
    const me = await fetch("/api/auth/me");
    if (!me.ok) return;
    const {csrf_token} = await me.json() as {csrf_token: string};
    const active = await fetch("/api/sessions/active");
    if (!active.ok) return;
    const {session} = await active.json() as {session: {id: string} | null};
    if (session) await fetch(`/api/sessions/${encodeURIComponent(session.id)}`, {
      method: "DELETE", headers: {"X-CSRF-Token": csrf_token},
    });
  });
});

test("guided practice inserts a command and waits for Enter", async ({page}, info) => {
  const inputs: string[] = [];
  let output = "";
  const terminalLines = () => stripVTControlCharacters(output).replace(/\r/g, "").split("\n");
  page.on("dialog", (dialog) => void dialog.accept());
  page.on("websocket", (socket) => {
    if (!socket.url().includes("/ws/terminal/")) return;
    socket.on("framesent", ({payload}) => {
      if (typeof payload !== "string") return;
      const frame = JSON.parse(payload) as {type: string; data?: string};
      if (frame.type === "input" && frame.data !== undefined) inputs.push(frame.data);
    });
    socket.on("framereceived", ({payload}) => {
      if (typeof payload !== "string") output += payload.toString("utf8");
    });
  });
  await login(page, info.project.name);
  await page.getByRole("button", {name: "基礎練習を始める"}).click();
  await page.getByRole("button", {name: "練習を始める", exact: true}).first().click();
  await expect(page.getByRole("heading", {name: "今いる場所を調べる"})).toBeVisible({timeout: 75_000});
  await expect(page.getByText("端末に接続しました", {exact: true})).toBeVisible();
  await page.getByRole("button", {name: "端末に入力"}).click();
  await expect.poll(() => inputs).toEqual(["pwd"]);
  expect(terminalLines()).not.toContain("/workspace");
  await page.getByRole("button", {name: "Enter", exact: true}).click();
  await expect.poll(terminalLines).toContain("/workspace");
  await page.getByRole("button", {name: "次の手順"}).click();
  await expect(page.getByRole("heading", {name: "今いる場所を調べる"})).toHaveCount(0);

  await page.getByRole("button", {name: "練習を終了"}).click();
  await expect(page).toHaveURL(/\/practice\/?$/, {timeout: 75_000});
});

test("the model answer is optional and stays on its own question", async ({page}, info) => {
  await login(page, info.project.name);
  await page.getByRole("button", {name: "次の10問を始める"}).click();
  await expect(page).toHaveURL(/\/drills\/[\w-]+$/, {timeout: 90_000});
  await expect(page.getByText("● 接続中")).toBeVisible({timeout: 60_000});
  const reveal = page.getByRole("button", {name: "模範解答を見る"});
  const answer = page.locator("#drill-answer");
  await expect(reveal).toBeVisible();
  await expect(answer).toBeHidden();
  const oldHeading = await page.locator(".left h2").first().textContent();
  await reveal.click();
  await expect(answer).toBeVisible();
  await expect(answer).toHaveText(/\S/);
  await expect(page.locator(".left h2").first()).toHaveText(oldHeading!);
  await page.getByRole("button", {name: "スキップ"}).click();
  await expect(page.locator(".left h2").first()).not.toHaveText(oldHeading!, {timeout: 75_000});
  await expect(answer).toBeHidden();
  await page.getByRole("button", {name: "終了", exact: true}).click();
  await expect(page.getByRole("heading", {name: "基礎コマンド練習"})).toBeVisible({timeout: 75_000});
});
