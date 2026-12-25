import { act } from "react";
import { createRoot } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { api, type ClassLevel, type Dashboard as D, type ReflexResult } from "../api";
import { Dashboard } from "./Dashboard";
import { Reflex } from "./Reflex";

const count = { total: 5, mastered: 1, learning: 2, due: 0 };
const res = (o: Partial<ReflexResult>): ReflexResult => ({ correct: true, verdict: "correct", counted: true, fast: true, answer: "ls -la", explain: "隠しファイルも。", streak: 1, mastered: false, best_ms: 900, today_solved: 1, ...o });

describe("class picker and reflex training", () => {
  let host: HTMLDivElement;
  let root: ReturnType<typeof createRoot>;
  beforeEach(() => {
    vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
    host = document.createElement("div");
    document.body.append(host);
    root = createRoot(host);
    vi.spyOn(api, "reflex").mockResolvedValue({ level: "intermediate", levels: { beginner: count, intermediate: count, advanced: count }, streak_goal: 3, today_solved: 0, daily_goal: 50,
      commands: [{ command: "ls", level: "beginner", total: 2, mastered: 2, streak: 6, best_ms: 1234, passed: 9 }, { command: "awk", level: "advanced", total: 1, mastered: 0, streak: 0, best_ms: 0, passed: 0 }] });
    vi.spyOn(api, "reflexRound").mockResolvedValue({ level: "beginner", streak_goal: 3, cards: [{ id: "rx-ls-all", streak: 2, mastered: false, prompts: [{ variant: 0, prompt: "隠しファイルも含めて一覧", target_ms: 3800 }] }] });
  });
  afterEach(() => {
    act(() => root.unmount());
    host.remove();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });
  const button = (t: string) => [...host.querySelectorAll("button")].find((b) => b.textContent === t)!;
  const type = async (text: string) => {
    const el = host.querySelector<HTMLInputElement>(".reflex-line input")!;
    await act(async () => {
      Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value")!.set!.call(el, text);
      el.dispatchEvent(new Event("input", { bubbles: true }));
    });
    await act(async () => host.querySelector("form")!.requestSubmit());
  };

  it("starts the class picked on the dashboard", async () => {
    const lv = (level: ClassLevel, total: number) => ({ level, total, seen: 1, due: 2, avg_box: 1, reflex: count });
    vi.spyOn(api, "dashboard").mockResolvedValue({ username: "a", today_solved: 0, daily_goal: 50, streak_days: 0, due_reviews: 0, new_drills: 0, weak_categories: [], heatmap: null, scenarios_enabled: true,
      drill_level: "intermediate", levels: [lv("beginner", 168), lv("intermediate", 253), lv("advanced", 99)] } as D);
    const start = vi.spyOn(api, "startDrillSet").mockRejectedValue(new Error("stop"));
    await act(async () => root.render(<Dashboard />));
    const radios = [...host.querySelectorAll<HTMLInputElement>("input[name=class]")];
    expect(radios.map((r) => r.checked)).toEqual([false, true, false]);
    await act(async () => radios[2]!.click());
    await act(async () => button("次の10問を始める").click());
    expect(start).toHaveBeenCalledWith("advanced");
    expect(host.textContent).toContain("全 99 問");
    await act(async () => button("反射トレーニングを始める").click());
    expect(window.location.pathname).toBe("/reflex/advanced");
  });

  it("shows the progress of each command of the class", async () => {
    await act(async () => root.render(<Reflex asked="beginner" />));
    expect(host.querySelector("tbody")!.textContent).toContain("ls2 / 2反射1.2 秒9 回");
    expect(host.querySelector("tbody")!.textContent).not.toContain("awk");
  });

  it("shows the answer after a mistake and goes on only when it is typed", async () => {
    const answer = vi.spyOn(api, "reflexAnswer");
    await act(async () => root.render(<Reflex asked="beginner" />));
    await act(async () => button("初級を始める").click());
    expect(host.textContent).not.toContain("ls -la");

    await type("ls あ");
    expect(answer).not.toHaveBeenCalled(); // the input method is on: not a mistake
    expect(host.textContent).toContain("日本語入力をオフ");

    answer.mockResolvedValueOnce(res({ correct: false, verdict: "wrong_args", counted: false, fast: false, streak: 0 }));
    await type("ls -l");
    expect(host.querySelector(".result pre")!.textContent).toBe("ls -la");
    expect(host.textContent).toContain("オプションか対象が違います");

    answer.mockResolvedValueOnce(res({ counted: false, fast: false, streak: 0 }));
    await type("ls -la");
    expect(host.querySelector(".result")).toBeNull();
    expect(host.textContent).toContain("打ち直しました");

    for (const streak of [1, 2]) { answer.mockResolvedValueOnce(res({ streak })); await type("ls -la"); }
    answer.mockResolvedValueOnce(res({ streak: 3, mastered: true, today_solved: 3 }));
    vi.mocked(api.reflex).mockResolvedValue({ level: "beginner", levels: {}, commands: [], streak_goal: 3, today_solved: 3, daily_goal: 50 });
    await type("ls -la");
    expect(host.querySelector("h1")!.textContent).toBe("ラウンド完了");
    expect(host.textContent).toContain("今日の合計 3 / 50 問");
    expect(host.textContent).toContain("1 回"); // one mistake
  });

  it("keeps the typed line when the request fails", async () => {
    vi.spyOn(api, "reflexAnswer").mockRejectedValue(new Error("offline"));
    await act(async () => root.render(<Reflex asked="beginner" />));
    await act(async () => button("初級を始める").click());
    await type("ls -la");
    expect(host.textContent).toContain("offline");
    expect(host.querySelector<HTMLInputElement>(".reflex-line input")!.value).toBe("ls -la");
  });

  it("shows the answer on request", async () => {
    const reveal = vi.spyOn(api, "reflexReveal").mockResolvedValue(res({ correct: false, verdict: "revealed", counted: false, streak: 0 }));
    await act(async () => root.render(<Reflex asked="beginner" />));
    await act(async () => button("初級を始める").click());
    await act(async () => button("答えを見る").click());
    expect(reveal).toHaveBeenCalledWith("rx-ls-all", 0);
    expect(host.querySelector(".result pre")!.textContent).toBe("ls -la");
  });
});
