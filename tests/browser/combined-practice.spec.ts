import { expect, test } from "@playwright/test";
import { stripVTControlCharacters } from "node:util";

test("a combined lesson runs the displayed command and starts fresh on restart", async ({page}, info) => {
  const password = process.env.LINUXGYM_E2E_PASSWORD;
  expect(password, "LINUXGYM_E2E_PASSWORD must be set").toBeTruthy();
  page.on("dialog", (dialog) => void dialog.accept());
  const inputs: string[] = [];
  let output = "";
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

  await page.goto("/");
  await page.getByLabel("ユーザー名").fill(`e2e-${info.project.name}`);
  await page.getByLabel("パスワード").fill(password!);
  await page.getByRole("button", {name: "ログイン"}).click();
  await page.getByRole("button", {name: "基礎練習を始める"}).click();
  const combined = page.getByRole("region", {name: "複合練習"});
  await expect(combined.getByRole("listitem")).toHaveCount(4);
  const log = combined.getByRole("listitem").filter({has: page.getByRole("heading", {name: "失敗ログを調べて報告する"})});
  await log.getByRole("button", {name: "練習を始める"}).click();
  await expect(page).toHaveURL(/\/practice\/log-report\/[\w-]+$/, {timeout: 75_000});
  await expect(page.getByText("端末に接続しました", {exact: true})).toBeVisible();
  await page.getByRole("button", {name: "端末に入力"}).click();
  await expect.poll(() => inputs).toEqual(["ls logs"]);
  await page.getByRole("button", {name: "Enter", exact: true}).click();
  await expect.poll(() => stripVTControlCharacters(output).replace(/\r/g, "").split("\n")).toContain("daily.log");
  await page.getByRole("button", {name: "次の手順"}).click();
  await expect(page.locator(".practice-guide pre code").first()).toHaveText("tail -n 3 logs/daily.log");
  const oldURL = page.url();
  await page.getByRole("button", {name: "最初からやり直す"}).click();
  await expect(page).not.toHaveURL(oldURL, {timeout: 75_000});
  await expect(page.locator(".practice-guide pre code").first()).toHaveText("ls logs");
  await page.getByRole("button", {name: "練習を終了"}).click();
  await expect(page).toHaveURL(/\/practice\/?$/, {timeout: 75_000});
});
