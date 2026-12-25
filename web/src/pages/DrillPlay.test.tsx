import { act } from "react";
import { createRoot } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { api, type DrillView } from "../api";
import { DrillPlay } from "./DrillPlay";

vi.mock("../components/TerminalPane", () => ({ TerminalPane: () => null }));
vi.mock("../components/DictionaryDrawer", () => ({ DictionaryDrawer: () => null, useDictionaryHotkey: () => {} }));

function drill(position: number): DrillView {
  return {
    session_id: "set", status: "running", level: "beginner", position, total: 2, completed: false,
    results: [position === 0 ? "" : "passed", ""], today_solved: position, daily_goal: 10,
    item: {
      id: `drill-${position}`, category: "file_ops", title: `Problem ${position + 1}`, difficulty: 1, core: position === 0,
      estimated_seconds: 30, prompt: "Create the file.", related_docs: [], hints: [],
      hints_available: 1, answer_available: true, attempts: 0,
    },
  };
}

describe("drill answers", () => {
  let host: HTMLDivElement;
  let root: ReturnType<typeof createRoot>;

  beforeEach(() => {
    vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
    host = document.createElement("div");
    document.body.append(host);
    root = createRoot(host);
    vi.spyOn(api, "drillState").mockResolvedValue(drill(0));
  });

  afterEach(() => {
    act(() => root.unmount());
    host.remove();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  function answerButton() { return host.querySelector<HTMLButtonElement>("[aria-controls=drill-answer]")!; }
  function answerPanel() { return host.querySelector<HTMLDivElement>("#drill-answer")!; }

  it("reveals only on request and closes for the next question", async () => {
    const reveal = vi.spyOn(api, "drillAnswer").mockResolvedValue({content_id: "drill-0", answer: "Run `touch notes`."});
    const verify = vi.spyOn(api, "drillVerify").mockResolvedValue({passed: true, output: "OK", truncated: false, timed_out: false, state: drill(1)});
    await act(async () => root.render(<DrillPlay id="set" />));
    expect(reveal).not.toHaveBeenCalled();
    expect(answerPanel().hidden).toBe(true);
    expect(answerButton().textContent).toBe("模範解答を見る");

    await act(async () => answerButton().click());
    expect(reveal).toHaveBeenCalledWith("set", "drill-0");
    expect(verify).not.toHaveBeenCalled();
    expect(answerPanel().querySelector("code")?.textContent).toBe("touch notes");
    expect(answerButton().getAttribute("aria-expanded")).toBe("true");

    await act(async () => [...host.querySelectorAll("button")].find((button) => button.textContent === "採点する")?.click());
    expect(host.querySelector("h1")?.textContent).toContain("Problem 2");
    expect(answerPanel().hidden).toBe(true);
    expect(answerPanel().textContent).toBe("");
    expect(reveal).toHaveBeenCalledTimes(1);
  });

  it("shows the class, and starts the next set of the same class", async () => {
    vi.mocked(api.drillState).mockResolvedValue({ ...drill(0), level: "advanced" });
    await act(async () => root.render(<DrillPlay id="set" />));
    expect([...host.querySelectorAll(".chip")].map((c) => c.textContent)).toEqual(expect.arrayContaining(["上級", "実務でよく使う"]));

    vi.mocked(api.drillState).mockResolvedValue({ ...drill(0), level: "advanced", completed: true, results: ["passed", "skipped"], item: undefined });
    const start = vi.spyOn(api, "startDrillSet").mockResolvedValue({ ...drill(0), session_id: "next" });
    await act(async () => root.render(<DrillPlay key="done" id="done" />));
    await act(async () => [...host.querySelectorAll("button")].find((b) => b.textContent === "上級の次の10問を始める")!.click());
    expect(start).toHaveBeenCalledWith("advanced");
    expect(window.location.pathname).toBe("/drills/next");
  });

  it("ignores an answer response for a different question", async () => {
    const reveal = vi.spyOn(api, "drillAnswer").mockResolvedValue({content_id: "drill-1", answer: "Other problem's answer."});
    await act(async () => root.render(<DrillPlay id="set" />));
    await act(async () => answerButton().click());
    expect(reveal).toHaveBeenCalledWith("set", "drill-0");
    expect(answerPanel().hidden).toBe(true);
    expect(host.textContent).not.toContain("Other problem's answer.");
  });

  it("does not show an answer that arrived after leaving its set", async () => {
    let resolveAnswer!: (response: Awaited<ReturnType<typeof api.drillAnswer>>) => void;
    const pendingAnswer = new Promise<Awaited<ReturnType<typeof api.drillAnswer>>>((resolve) => { resolveAnswer = resolve; });
    vi.spyOn(api, "drillAnswer").mockReturnValue(pendingAnswer);
    await act(async () => root.render(<DrillPlay key="set" id="set" />));
    await act(async () => answerButton().click());

    vi.mocked(api.drillState).mockResolvedValue({ ...drill(0), session_id: "next-set" });
    await act(async () => root.render(<DrillPlay key="next-set" id="next-set" />));
    await act(async () => resolveAnswer({ content_id: "drill-0", answer: "Previous set's answer." }));

    expect(answerPanel().hidden).toBe(true);
    expect(host.textContent).not.toContain("Previous set's answer.");
  });
});
