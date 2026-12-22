import { expect, test, type Page } from "@playwright/test";
import { stripVTControlCharacters } from "node:util";

async function openPractice(page: Page, project: string) {
  const password = process.env.LINUXGYM_E2E_PASSWORD;
  expect(password, "LINUXGYM_E2E_PASSWORD must be set").toBeTruthy();
  await page.goto("/");
  await page.getByLabel("ユーザー名").fill(`e2e-${project}`);
  await page.getByLabel("パスワード").fill(password!);
  await page.getByRole("button", {name: "ログイン"}).click();
  await page.getByRole("button", {name: "基礎練習を始める"}).click();
}

test("practice start buttons align across cards at each screen width", async ({page}, info) => {
  await openPractice(page, info.project.name);
  for (const [width, columns] of [[1280, 4], [800, 2], [390, 1], [320, 1]] as const) {
    await page.setViewportSize({width, height: 900});
    for (const [name, count] of [["複合練習", 4], ["基本コマンド", 5]] as const) {
      const cards = page.getByRole("region", {name, exact: true}).getByRole("listitem");
      await expect(cards).toHaveCount(count);
      const boxes = await cards.evaluateAll(items => items.map(card => {
        const button = card.querySelector("button")!;
        const {top, bottom} = card.getBoundingClientRect();
        const buttonBox = button.getBoundingClientRect();
        return {top, bottom, buttonBottom: buttonBox.bottom, buttonHeight: buttonBox.height,
          overflow: card.scrollWidth - card.clientWidth};
      }));
      expect(boxes.filter(box => box.top === boxes[0]!.top)).toHaveLength(columns);
      const label = `${name} at ${width}px`;
      for (let i = 0; i < boxes.length; i += columns) {
        const first = boxes[i]!;
        for (const box of boxes.slice(i, i + columns)) {
          expect(Math.abs(box.bottom - first.bottom), label).toBeLessThanOrEqual(1);
          expect(Math.abs(box.buttonBottom - first.buttonBottom), label).toBeLessThanOrEqual(1);
        }
      }
      for (const box of boxes) {
        expect(box.buttonHeight, label).toBeGreaterThanOrEqual(44);
        expect(box.overflow, label).toBeLessThanOrEqual(1);
      }
    }
  }
});

test("a combined lesson runs the displayed command and starts fresh on restart", async ({page}, info) => {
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

  await openPractice(page, info.project.name);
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
