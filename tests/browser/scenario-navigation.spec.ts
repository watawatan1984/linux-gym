import { expect, test } from "@playwright/test";
import { stripVTControlCharacters } from "node:util";

test.skip(process.env.LINUXGYM_E2E_INCUS !== "1", "requires an isolated Incus test project");

test("guide explains terminal commands and leads the learner through each step", async ({ page }, info) => {
  const password = process.env.LINUXGYM_E2E_PASSWORD;
  expect(password, "LINUXGYM_E2E_PASSWORD must be set").toBeTruthy();
  await page.goto("/scenarios");
  await page.getByLabel("ユーザー名").fill(`e2e-${info.project.name}`);
  await page.getByLabel("パスワード").fill(password!);
  await page.getByRole("button", { name: "ログイン", exact: true }).click();
  const card = page.getByRole("article").filter({ has: page.getByRole("heading", { name: /ポート競合/ }) });
  const updates: Array<{
    accepted: boolean;
    command_feedback: { command: string; status: string; explanation: string };
    state: { guide: { current: { command: string } } };
  }> = [];
  let output = "";
  page.on("websocket", socket => {
    if (!socket.url().includes("/ws/terminal/")) return;
    socket.on("framereceived", ({ payload }) => {
      if (typeof payload !== "string") {
        output += payload.toString("utf8");
        return;
      }
      const message = JSON.parse(payload);
      if (message.type === "guide") updates.push(message.guide);
    });
  });

  try {
    await card.getByRole("button", { name: "ナビモード", exact: true }).click();
    const panel = page.locator(".left .scenario-guide");
    const command = panel.locator(".guide-next-command");
    const observed = panel.locator(".guide-observed-command");
    const first = "systemctl status dojo-api --no-pager";
    await expect(command).toHaveText(first, { timeout: 75_000 });
    await expect(panel.locator(":is(input, button)")).toHaveCount(0);
    await expect(panel).not.toContainText("コマンドを入力し、Enter");
    await expect(command).toBeInViewport();
    await expect(page.locator(".terminal-host")).toBeInViewport();
    if (!info.project.use.isMobile) {
      const guideBounds = await panel.boundingBox();
      const terminalBounds = await page.locator(".terminal-host").boundingBox();
      expect(guideBounds!.x + guideBounds!.width).toBeLessThanOrEqual(terminalBounds!.x);
    }
    await expect(page.getByText("● 接続中", { exact: true })).toBeVisible({ timeout: 75_000 });

    await page.locator(".terminal-host").click();
    await page.keyboard.insertText("pwd");
    await expect(observed).toHaveCount(0);
    expect(updates).toHaveLength(0);
    await page.keyboard.press("Enter");
    await expect.poll(() => stripVTControlCharacters(output).replace(/\r/g, "")).toContain("\n/home/ubuntu\n");
    await expect(observed).toHaveText("pwd");
    await expect(panel).toContainText(/作業|ディレクトリ/);
    await expect(command).toHaveText(first);
    await expect.poll(() => updates.at(-1)?.command_feedback.status).toBe("other");

    await page.keyboard.insertText("sleep 20");
    await page.keyboard.press("Enter");
    await expect.poll(() => updates.at(-1)?.command_feedback.status).toBe("running");
    await expect(observed).toHaveText("sleep 20");
    await page.keyboard.press("Control+c");
    await expect.poll(() => updates.at(-1)?.command_feedback.status).toBe("failed");

    await page.keyboard.insertText("systemclt status dojo-api");
    await page.keyboard.press("Enter");
    await expect(panel).toContainText("見つかりません");
    await expect(observed).toHaveText("systemclt status dojo-api");
    await expect(command).toHaveText(first);

    const equivalent = "systemctl --no-pager status dojo-api.service";
    await page.keyboard.insertText(equivalent);
    await page.keyboard.press("Enter");
    await expect.poll(() => updates.at(-1)?.accepted).toBe(true);
    const result = updates.at(-1)!;
    await expect(observed).toHaveText(equivalent);
    expect(stripVTControlCharacters(output)).toContain("dojo-api.service");
    const next: string = result.state.guide.current.command;
    expect(next).not.toBe(first);
    await expect(command).toHaveText(next);

    await page.reload();
    await expect(command).toHaveText(next);
    await page.getByRole("button", { name: "環境リセット" }).click();
    await expect(command).toHaveText(first, { timeout: 75_000 });

    await page.getByRole("button", { name: "終了", exact: true }).click();
    await card.getByRole("button", { name: "通常モード", exact: true }).click();
    await expect(page.getByText("● 接続中", { exact: true })).toBeVisible({ timeout: 75_000 });
    await expect(command).toHaveCount(0);
    await expect(page.getByRole("button", { name: "採点する" })).toBeEnabled();
  } finally {
    await page.evaluate(async () => {
      const me = await fetch("/api/auth/me");
      if (!me.ok) return;
      const { csrf_token } = await me.json() as { csrf_token: string };
      const active = await fetch("/api/sessions/active");
      if (!active.ok) return;
      const { session } = await active.json() as { session: { id: string } | null };
      if (session) {
        const ended = await fetch(`/api/sessions/${encodeURIComponent(session.id)}`, {
          method: "DELETE", headers: { "X-CSRF-Token": csrf_token },
        });
        if (!ended.ok) throw new Error(`Could not end test session: ${ended.status}`);
      }
    });
  }
});
