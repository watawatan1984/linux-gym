import { act } from "react";
import { createRoot } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { api } from "../api";
import { Practice, PracticePlay } from "../pages/Practice";

vi.mock("../api", async (importOriginal) => ({
  ...await importOriginal<typeof import("../api")>(),
  api: { activeSession: vi.fn(), startPractice: vi.fn(), endSession: vi.fn() },
}));

vi.mock("../components/TerminalPane", () => ({
  TerminalPane: ({ practiceCommand }: { practiceCommand: string }) => <div data-terminal={practiceCommand} />,
}));

describe("guided practice", () => {
  let host: HTMLDivElement;
  let root: ReturnType<typeof createRoot>;

  beforeEach(() => {
    vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
    vi.resetAllMocks();
    sessionStorage.clear();
    window.history.replaceState({}, "", "/practice");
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

  function terminalCommand() { return host.querySelector("[data-terminal]")?.getAttribute("data-terminal"); }

  async function click(label: string) {
    await act(async () => [...host.querySelectorAll("button")].find((el) => el.textContent === label)?.click());
  }

  it("allows a later lesson to start directly on click", async () => {
    vi.mocked(api.activeSession).mockResolvedValue({ session: null });
    vi.mocked(api.startPractice).mockResolvedValue({ session_id: "practice-1" });
    await act(async () => root.render(<Practice />));
    expect(api.startPractice).not.toHaveBeenCalled();
    expect(host.querySelectorAll("section[aria-labelledby=practice-basic-heading] li")).toHaveLength(5);
    await act(async () => host.querySelectorAll("li button")[4]?.dispatchEvent(new MouseEvent("click", { bubbles: true })));
    expect(api.startPractice).toHaveBeenCalledWith("write-search", undefined);
    expect(window.location.pathname).toBe("/practice/write-search/practice-1");
  });

  it("shows four combined jobs and starts one without a prerequisite", async () => {
    vi.mocked(api.activeSession).mockResolvedValue({ session: null });
    vi.mocked(api.startPractice).mockResolvedValue({ session_id: "combined-1" });
    await act(async () => root.render(<Practice />));
    const group = host.querySelector("section[aria-labelledby=practice-combined-heading]");
    expect(group?.querySelectorAll("li")).toHaveLength(4);
    expect(group?.textContent).toContain("diff");
    await act(async () => group?.querySelectorAll("button")[3]?.click());
    expect(api.startPractice).toHaveBeenCalledWith("handoff", undefined);
    expect(window.location.pathname).toBe("/practice/handoff/combined-1");
  });

  it("only replaces the active session after confirmation", async () => {
    vi.mocked(api.activeSession).mockResolvedValue({ session: { id: "current-drill", mode: "drill", status: "running" } });
    vi.mocked(api.startPractice).mockResolvedValue({ session_id: "practice-2" });
    const confirm = vi.spyOn(window, "confirm").mockReturnValueOnce(false).mockReturnValueOnce(true);
    await act(async () => root.render(<Practice />));
    await click("練習を始める");
    expect(confirm).toHaveBeenCalledWith(expect.stringContaining("千本ノック"));
    expect(api.startPractice).not.toHaveBeenCalled();
    await click("練習を始める");
    expect(api.startPractice).toHaveBeenCalledWith("navigation", "current-drill");
  });

  it("does not mount a terminal if the URL points to another lesson's session", async () => {
    vi.mocked(api.activeSession).mockResolvedValue({ session: { id: "same-id", mode: "sandbox", status: "running", practice_lesson: "create" } });
    await act(async () => root.render(<PracticePlay lessonId="navigation" sessionId="same-id" />));
    expect(terminalCommand()).toBeUndefined();
    expect(host.querySelector("[role=alert]")?.textContent).toContain("この練習は開けません");
  });

  it("moves through steps without observing terminal input and confirms a fresh start", async () => {
    vi.mocked(api.activeSession).mockResolvedValue({ session: { id: "current", mode: "sandbox", status: "running", practice_lesson: "navigation" } });
    vi.mocked(api.startPractice).mockResolvedValue({ session_id: "fresh" });
    const confirm = vi.spyOn(window, "confirm").mockReturnValueOnce(false).mockReturnValueOnce(true);
    await act(async () => root.render(<PracticePlay lessonId="navigation" sessionId="current" />));
    expect(terminalCommand()).toBe("pwd");
    expect(host.querySelector("pre code")?.textContent).toBe("pwd");
    expect(host.querySelectorAll("pre code")[1]?.textContent).toBe("/workspace");
    await click("次の手順");
    expect(terminalCommand()).toBe("ls");
    await click("前の手順");
    expect(terminalCommand()).toBe("pwd");
    await click("最初からやり直す");
    expect(api.startPractice).not.toHaveBeenCalled();
    await click("最初からやり直す");
    expect(confirm).toHaveBeenCalledTimes(2);
    expect(api.startPractice).toHaveBeenCalledWith("navigation", "current");
    expect(window.location.pathname).toBe("/practice/navigation/fresh");
  });

  it("reopens the same active lesson at the learner's last step in this tab", async () => {
    vi.mocked(api.activeSession).mockResolvedValue({ session: { id: "current", mode: "sandbox", status: "running", practice_lesson: "navigation" } });
    await act(async () => root.render(<PracticePlay lessonId="navigation" sessionId="current" />));
    await click("次の手順");
    await click("レッスン一覧へ");
    await act(async () => root.render(<Practice />));
    await click("練習を始める");
    expect(api.startPractice).not.toHaveBeenCalled();
    expect(window.location.pathname).toBe("/practice/navigation/current");
    await act(async () => root.render(<PracticePlay lessonId="navigation" sessionId="current" />));
    expect(terminalCommand()).toBe("ls");
  });
});
