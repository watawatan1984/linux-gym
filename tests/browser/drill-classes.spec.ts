import { expect, test, type Page } from "@playwright/test";
import { readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";
import { parse } from "yaml";

const password = process.env.LINUXGYM_E2E_PASSWORD ?? "";
const contentsDir = process.env.LINUXGYM_CONTENTS_DIR ?? "../../contents";

interface Card { prompt: string; accept: string[]; variants?: Record<string, string>[] }

// question -> model answer, read from the same contents the server uses.
function answers(): Map<string, string> {
  const out = new Map<string, string>();
  const dir = join(contentsDir, "reflex");
  for (const f of readdirSync(dir)) {
    for (const c of parse(readFileSync(join(dir, f), "utf8")) as Card[]) {
      for (const v of c.variants ?? [{}]) {
        const fill = (s: string) => Object.entries(v).reduce((t, [k, x]) => t.replaceAll(`{${k}}`, x), s);
        out.set(fill(c.prompt), fill(c.accept[0]!));
      }
    }
  }
  return out;
}

async function login(page: Page, project: string) {
  await page.goto("/");
  await page.getByLabel("ユーザー名").fill(`e2e-${project}`);
  await page.getByLabel("パスワード").fill(password);
  await page.getByRole("button", { name: "ログイン" }).click();
  await expect(page.getByRole("heading", { name: "今日の千本ノック" })).toBeVisible();
}

test("the chosen class decides the questions and is remembered", async ({ page }, info) => {
  await login(page, info.project.name);
  await expect(page.getByRole("radio")).toHaveCount(3);
  await page.getByRole("radio", { name: "上級" }).check();
  await page.getByRole("button", { name: "次の10問を始める" }).click();
  await expect(page).toHaveURL(/\/drills\/[\w-]+$/, { timeout: 90_000 });
  await expect(page.locator(".chips").getByText("上級", { exact: true })).toBeVisible();
  await page.getByRole("button", { name: "終了", exact: true }).click();
  await expect(page.getByRole("radio", { name: "上級" })).toBeChecked({ timeout: 60_000 });
  // The keyboard moves the choice like any group of radio buttons.
  await page.getByRole("radio", { name: "上級" }).focus();
  await page.keyboard.press("ArrowUp");
  await expect(page.getByRole("radio", { name: "中級" })).toBeChecked();
});

test("a round of reflex training is played until every card is a reflex", async ({ page }, info) => {
  const known = answers();
  await login(page, info.project.name);
  await page.getByRole("radio", { name: "初級" }).check();
  await page.getByRole("button", { name: "反射トレーニングを始める" }).click();
  await expect(page.getByRole("heading", { name: "反射トレーニング", level: 1 })).toBeVisible();
  await page.getByRole("button", { name: "初級を始める" }).click();

  const line = page.locator(".reflex-line input");
  const question = page.locator("#reflex-q");
  await expect(line).toBeFocused();
  const enter = async (text: string) => {
    const done = page.waitForResponse((r) => r.url().includes("/api/reflex/cards/"));
    await line.fill(text);
    await line.press("Enter");
    await done;
  };
  const answer = async () => {
    const q = (await question.textContent())!;
    expect(known.get(q), q).toBeTruthy();
    return known.get(q)!;
  };

  // A mistake shows the answer; typing it is the way on.
  const first = (await question.textContent())!;
  await enter("uname -r");
  await expect(page.locator(".result pre")).toHaveText(await answer());
  await expect(question).toHaveText(first);
  await enter(await answer());
  await expect(page.locator(".result")).toHaveCount(0);
  await expect(question).not.toHaveText(first);

  const finished = page.getByRole("heading", { name: "ラウンド完了" });
  // At most 6 showings of 8 cards.
  for (let i = 0; i < 48 && !(await finished.isVisible()); i++) {
    await enter(await answer());
    // The field is emptied for the next question, or the round is over.
    await expect.poll(async () => (await finished.isVisible()) || (await line.inputValue({ timeout: 1000 }).catch(() => "")) === "").toBe(true);
  }
  await expect(finished).toBeVisible();
  await expect(page.locator(".done .display")).toHaveText("8/ 8 枚 反射");
  await page.getByRole("button", { name: "進み具合を見る" }).click();
  await expect(page.getByRole("heading", { name: /コマンドごとの進み具合/ })).toBeVisible();
});
