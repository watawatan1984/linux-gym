import { act } from "react";
import { createRoot } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { api, type ScenarioGuideResult, type ScenarioMode, type ScenarioView } from "../api";
import { ScenarioPlay } from "./ScenarioPlay";
import { Scenarios } from "./Scenarios";

vi.mock("../components/TerminalPane", () => ({
  TerminalPane: ({ generation }: { generation: number }) => <div data-terminal-generation={generation} />,
}));

function scenario(mode: ScenarioMode, step = 0, generation = 0): ScenarioView {
  const steps = [
    { title: "サービスを調べる", instruction: "サービスの状態を確認します。", command: "systemctl status dojo-api --no-pager" },
    { title: "ポートを調べる", instruction: "ポートを使うプロセスを調べます。", command: "ss -ltnp" },
  ];
  return {
    session_id: "session", status: "running", id: "port", title: "ポート競合", category: "ubuntu", difficulty: 1,
    description: "演習の説明", objectives: ["サービスを復旧する"], related_docs: [],
    hints: [{ level: 1, text: "通常モードのヒント" }], max_hint_level: 1, verified: false, mode,
    guide: mode === "guide" ? {
      step, total: steps.length, generation, current: steps[step],
      completed: step > 0 ? "出力の `failed` はサービスの起動失敗を示します。" : undefined,
    } : undefined,
  };
}

describe("scenario modes", () => {
  let host: HTMLDivElement;
  let root: ReturnType<typeof createRoot>;

  beforeEach(() => {
    vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
    window.history.replaceState({}, "", "/scenarios");
    host = document.createElement("div");
    document.body.append(host);
    root = createRoot(host);
  });

  afterEach(() => {
    act(() => root.unmount());
    host.remove();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  function button(text: string, scope: ParentNode = host) {
    const match = [...scope.querySelectorAll("button")].find((item) => item.textContent === text);
    if (!match) throw new Error(`Missing button: ${text}`);
    return match;
  }

  function commandInput() { return host.querySelector<HTMLInputElement>(".scenario-guide input")!; }
  function command() { return host.querySelector(".scenario-guide pre code")?.textContent; }

  async function enterCommand(value: string) {
    await act(async () => {
      const input = commandInput();
      const setValue = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value")!.set!;
      setValue.call(input, value);
      input.dispatchEvent(new Event("input", { bubbles: true }));
    });
  }

  it.each([["normal", "通常モード"], ["guide", "ナビモード"]] as const)("starts the chosen %s mode", async (mode, label) => {
    const summary = { category: "ubuntu", difficulty: 1, available: true, status: "new", clear_count: 0 };
    vi.spyOn(api, "scenarios").mockResolvedValue({ enabled: true, scenarios: [
      { ...summary, id: "port", title: "ポート競合", guide_available: true },
      { ...summary, id: "other", title: "別の演習", guide_available: false },
    ] });
    const start = vi.spyOn(api, "startScenario").mockResolvedValue(scenario(mode));

    await act(async () => root.render(<Scenarios />));
    const [guided, ordinary] = host.querySelectorAll("article");
    expect(ordinary?.querySelectorAll("button")).toHaveLength(1);
    await act(async () => button(label, guided).click());

    expect(start).toHaveBeenCalledExactlyOnceWith("port", mode);
    expect(window.location.pathname).toBe("/scenarios/play/session");
  });

  it("keeps normal hints, terminal and grading available", async () => {
    vi.spyOn(api, "scenarioState").mockResolvedValue(scenario("normal"));
    await act(async () => root.render(<ScenarioPlay id="session" />));

    expect(host.textContent).toContain("通常モード");
    expect(host.textContent).toContain("通常モードのヒント");
    expect(host.querySelector("[data-terminal-generation]")).not.toBeNull();
    expect(button("採点する").disabled).toBe(false);
    expect(commandInput()).toBeNull();
  });

  it("requires command entry, retains the current step on rejection, and blocks repeat submissions", async () => {
    vi.spyOn(api, "scenarioState").mockResolvedValue(scenario("guide"));
    let resolveGuide!: (result: ScenarioGuideResult) => void;
    const guide = vi.spyOn(api, "scenarioGuide").mockImplementationOnce(() => new Promise((resolve) => { resolveGuide = resolve; }));
    guide.mockResolvedValueOnce({ accepted: true, message: "", output: "Active: failed", state: scenario("guide", 1) });
    await act(async () => root.render(<ScenarioPlay id="session" />));

    expect(host.textContent).toContain("ナビモード");
    expect(host.textContent).not.toContain("通常モードのヒント");
    expect(host.textContent).not.toContain("ss -ltnp");
    expect(button("採点する").disabled).toBe(true);
    expect(button("実行").disabled).toBe(true);
    expect(commandInput().value).toBe("");
    expect(guide).not.toHaveBeenCalled();

    await enterCommand("systemctl");
    await act(async () => {
      const form = commandInput().form!;
      form.requestSubmit();
      form.requestSubmit();
    });
    expect(guide).toHaveBeenCalledExactlyOnceWith("session", 0, "systemctl", 0);
    await act(async () => resolveGuide({ accepted: false, output: "", message: "コマンドを確認してください。", state: scenario("guide") }));

    expect(command()).toBe("systemctl status dojo-api --no-pager");
    expect(commandInput().value).toBe("systemctl");
    expect(host.querySelector("[role=alert]")?.textContent).toContain("コマンドを確認してください。");

    await enterCommand("systemctl status dojo-api --no-pager");
    await act(async () => commandInput().form!.requestSubmit());
    expect(command()).toBe("ss -ltnp");
    expect(commandInput().value).toBe("");
    expect(host.textContent).toContain("Active: failed");
    expect(host.textContent).toContain("サービスの起動失敗を示します。");
    expect(host.querySelector("[role=alert]")).toBeNull();
  });

  it("restores progress from the server and clears local input on environment reset", async () => {
    vi.spyOn(api, "scenarioState").mockResolvedValue(scenario("guide", 1));
    const reset = vi.spyOn(api, "scenarioReset").mockResolvedValue(scenario("guide", 0, 1));
    await act(async () => root.render(<ScenarioPlay id="session" />));
    expect(command()).toBe("ss -ltnp");
    expect(host.textContent).toContain("サービスの起動失敗を示します。");

    await enterCommand("partial input");
    await act(async () => button("環境リセット").click());

    expect(reset).toHaveBeenCalledExactlyOnceWith("session");
    expect(command()).toBe("systemctl status dojo-api --no-pager");
    expect(commandInput().value).toBe("");
    expect(host.textContent).not.toContain("サービスの起動失敗を示します。");
    expect(host.querySelector("[data-terminal-generation='1']")).not.toBeNull();
  });

  it("reuses grading and the quiz once the guide is complete", async () => {
    const finished = scenario("guide", 2);
    vi.spyOn(api, "scenarioState").mockResolvedValue(finished);
    const verify = vi.spyOn(api, "scenarioVerify").mockResolvedValue({
      result: { passed: true, output: "OK", truncated: false, timed_out: false },
      state: { ...finished, verified: true, quiz: { question: "原因は？", choices: ["ポート競合", "設定漏れ"] } },
    });
    const quiz = vi.spyOn(api, "scenarioQuiz").mockResolvedValue({ correct: true, correct_index: 0, explanation: "解説" });
    await act(async () => root.render(<ScenarioPlay id="session" />));

    expect(commandInput()).toBeNull();
    await act(async () => button("採点する").click());
    expect(verify).toHaveBeenCalledExactlyOnceWith("session");
    expect(host.textContent).toContain("振り返りクイズ");
    await act(async () => button("ポート競合").click());
    expect(quiz).toHaveBeenCalledExactlyOnceWith("session", 0);
    expect(host.textContent).toContain("完全クリア！");
  });
});
