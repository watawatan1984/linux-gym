import { act } from "react";
import { createRoot } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { api, type ScenarioGuideResult, type ScenarioMode, type ScenarioView } from "../api";
import { ScenarioPlay } from "./ScenarioPlay";
import { Scenarios } from "./Scenarios";

const terminal = vi.hoisted(() => ({
  onGuide: undefined as ((result: ScenarioGuideResult) => void) | undefined,
  onReconnect: undefined as (() => void) | undefined,
}));
vi.mock("../components/TerminalPane", () => ({
  TerminalPane: ({ generation, onGuide, onReconnect }: {
    generation: number;
    onGuide?: (result: ScenarioGuideResult) => void;
    onReconnect?: () => void;
  }) => {
    terminal.onGuide = onGuide;
    terminal.onReconnect = onReconnect;
    return <div data-terminal-generation={generation} />;
  },
}));

function scenario(mode: ScenarioMode, step = 0, generation = 0): ScenarioView {
  const steps = [
    { title: "サービスを調べる", instruction: "サービスの状態を確認します。", command: "systemctl status dojo-api --no-pager", meaning: "--no-pager は出力をそのまま表示する指定です。" },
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
    terminal.onGuide = undefined;
    terminal.onReconnect = undefined;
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

  function command() { return host.querySelector(".guide-next-command")?.textContent; }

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
    expect(host.querySelector(".scenario-guide")).toBeNull();
    expect(terminal.onReconnect).toBeUndefined();
  });

  it("guides from the left pane with feedback on every completed or in-progress terminal command", async () => {
    vi.spyOn(api, "scenarioState").mockResolvedValue(scenario("guide"));
    const fetch = vi.fn();
    vi.stubGlobal("fetch", fetch);
    await act(async () => root.render(<ScenarioPlay id="session" />));

    expect(host.textContent).toContain("ナビモード");
    expect(host.textContent).not.toContain("通常モードのヒント");
    expect(host.textContent).not.toContain("ss -ltnp");
    expect(command()).toBe("systemctl status dojo-api --no-pager");
    expect(host.querySelector(".left .scenario-guide")?.textContent).toContain("--no-pager は出力をそのまま表示する指定です。");
    expect(host.querySelector(".right .scenario-guide")).toBeNull();
    expect(host.textContent).not.toContain("コマンドを入力し、Enter");
    expect(button("採点する").disabled).toBe(true);
    expect(host.querySelector(".scenario-guide :is(button, input, textarea, [contenteditable])")).toBeNull();
    expect(host.querySelector(".right [data-terminal-generation='0']")).not.toBeNull();
    expect(terminal.onGuide).toBeTypeOf("function");

    const tried = { command: "ls -la", explanation: "隠しファイルを含め、詳細を表示します。" };
    act(() => terminal.onGuide?.({ accepted: false, output: "", message: "", state: scenario("guide"),
      command_feedback: { ...tried, status: "running" } }));
    expect(host.querySelector(".guide-observed-command")?.textContent).toBe("ls -la");
    expect(host.textContent).toContain("隠しファイルを含め、詳細を表示します。");
    expect(host.textContent).toContain("実行中");
    expect(command()).toBe("systemctl status dojo-api --no-pager");

    act(() => terminal.onGuide?.({ accepted: false, output: "", message: "次は API の起動状態を確認します。", state: scenario("guide"),
      command_feedback: { ...tried, status: "other", exit_code: 0 } }));
    expect(host.textContent).toContain("別の操作");
    expect(host.textContent).toContain("次は API の起動状態を確認します。");
    expect(host.textContent).not.toContain("実行中");
    expect(command()).toBe("systemctl status dojo-api --no-pager");

    act(() => terminal.onGuide?.({ accepted: false, output: "", message: "サービス名を確認してください。", state: scenario("guide"),
      command_feedback: { command: "systemctl status doji-api", explanation: "サービスの起動状態を表示します。", status: "failed", exit_code: 4 } }));

    expect(command()).toBe("systemctl status dojo-api --no-pager");
    expect(host.textContent).toContain("サービス名を確認してください。");
    expect(host.querySelector(".guide-observed-command")?.textContent).toBe("systemctl status doji-api");

    act(() => terminal.onGuide?.({ accepted: true, message: "", output: "Active: failed", state: scenario("guide", 1),
      command_feedback: { command: "systemctl --no-pager status dojo-api.service", explanation: "サービスの起動状態を表示します。", status: "passed", exit_code: 3 } }));
    expect(command()).toBe("ss -ltnp");
    expect(host.textContent).toContain("サービスの起動失敗を示します。");
    expect(host.textContent).not.toContain("サービス名を確認してください。");
    expect(host.querySelector(".guide-observed-command")?.textContent).toBe("systemctl --no-pager status dojo-api.service");
    expect(host.querySelector("[role=alert]")).toBeNull();
    expect(host.querySelector("[data-terminal-generation='0']")).not.toBeNull();
    expect(fetch).not.toHaveBeenCalled();
  });

  it("restores progress from the server and clears feedback on environment reset", async () => {
    vi.spyOn(api, "scenarioState").mockResolvedValue(scenario("guide", 1));
    const reset = vi.spyOn(api, "scenarioReset").mockResolvedValue(scenario("guide", 0, 1));
    await act(async () => root.render(<ScenarioPlay id="session" />));
    expect(command()).toBe("ss -ltnp");
    expect(host.textContent).toContain("サービスの起動失敗を示します。");
    act(() => terminal.onGuide?.({ accepted: false, output: "", message: "前の環境でのエラー", state: scenario("guide", 1) }));
    expect(host.querySelector("[role=alert]")?.textContent).toBe("前の環境でのエラー");

    await act(async () => button("環境リセット").click());
    act(() => terminal.onGuide?.({ accepted: true, output: "", message: "", state: scenario("guide", 2) }));

    expect(reset).toHaveBeenCalledExactlyOnceWith("session");
    expect(command()).toBe("systemctl status dojo-api --no-pager");
    expect(host.querySelector("[role=alert]")).toBeNull();
    expect(host.textContent).not.toContain("サービスの起動失敗を示します。");
    expect(host.querySelector("[data-terminal-generation='1']")).not.toBeNull();
  });

  it("recovers missed guide progress on reconnect and keeps newer terminal updates", async () => {
    let resolveState!: (view: ScenarioView) => void;
    const getState = vi.spyOn(api, "scenarioState")
      .mockResolvedValueOnce(scenario("guide"))
      .mockImplementationOnce(() => new Promise((resolve) => { resolveState = resolve; }))
      .mockResolvedValueOnce(scenario("guide", 2));
    await act(async () => root.render(<ScenarioPlay id="session" />));
    expect(getState).toHaveBeenCalledTimes(1);

    act(() => terminal.onGuide?.({ accepted: false, output: "", message: "", state: scenario("guide"),
      command_feedback: { command: "sleep 2", explanation: "2 秒待ちます。", status: "running" } }));
    expect(host.querySelector(".guide-observed-command")?.textContent).toBe("sleep 2");
    act(() => terminal.onReconnect?.());
    expect(host.querySelector(".guide-observed-command")).toBeNull();
    act(() => terminal.onGuide?.({ accepted: true, output: "", message: "", state: scenario("guide", 1) }));
    await act(async () => resolveState(scenario("guide")));
    expect(command()).toBe("ss -ltnp");

    await act(async () => terminal.onReconnect?.());
    expect(getState).toHaveBeenCalledTimes(3);
    expect(command()).toBeUndefined();
    expect(button("採点する").disabled).toBe(false);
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

    expect(command()).toBeUndefined();
    await act(async () => button("採点する").click());
    expect(verify).toHaveBeenCalledExactlyOnceWith("session");
    expect(host.textContent).toContain("振り返りクイズ");
    await act(async () => button("ポート競合").click());
    expect(quiz).toHaveBeenCalledExactlyOnceWith("session", 0);
    expect(host.textContent).toContain("完全クリア！");
  });
});
