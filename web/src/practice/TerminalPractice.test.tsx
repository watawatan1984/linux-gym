import { act } from "react";
import { createRoot } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { TerminalPane } from "../components/TerminalPane";

vi.mock("@xterm/xterm", () => ({
  Terminal: class {
    cols = 80;
    rows = 24;
    loadAddon() {}
    open() {}
    focus() {}
    dispose() {}
    onData() { return { dispose() {} }; }
    onResize() { return { dispose() {} }; }
  },
}));
vi.mock("@xterm/addon-fit", () => ({ FitAddon: class { fit() {} } }));
vi.mock("@xterm/addon-webgl", () => ({ WebglAddon: class {} }));

class Socket {
  static OPEN = 1;
  static current: Socket;
  readyState = Socket.OPEN;
  onmessage?: (event: MessageEvent<string>) => void;
  send = vi.fn<(payload: string) => void>();
  close() {}
  constructor() { Socket.current = this; }
}

describe("practice terminal", () => {
  let host: HTMLDivElement;
  let root: ReturnType<typeof createRoot>;

  beforeEach(() => {
    vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
    vi.stubGlobal("WebSocket", Socket);
    vi.stubGlobal("ResizeObserver", class { observe() {} disconnect() {} });
    host = document.createElement("div");
    document.body.append(host);
    root = createRoot(host);
  });

  afterEach(() => {
    act(() => root.unmount());
    host.remove();
    vi.unstubAllGlobals();
  });

  function button(label: string) {
    return [...host.querySelectorAll("button")].find((el) => el.textContent === label)!;
  }

  function connect() {
    act(() => Socket.current.onmessage?.(new MessageEvent("message", { data: '{"type":"status","state":"connected"}' })));
  }

  it("inserts a command literally, then submits only when Enter is pressed", () => {
    const command = "printf 'apple\\nbanana\\napple pie\\n' > fruits.txt";
    act(() => root.render(<TerminalPane sessionId="lesson" generation={0} practiceCommand={command} />));
    expect(button("端末に入力").disabled).toBe(true);
    expect(button("Enter").disabled).toBe(true);

    connect();
    act(() => button("端末に入力").click());
    expect(Socket.current.send.mock.calls.map(([payload]) => JSON.parse(payload))).toEqual([
      { type: "input", data: command },
    ]);

    act(() => button("Enter").click());
    expect(Socket.current.send.mock.lastCall?.map((payload) => JSON.parse(payload))).toEqual([
      { type: "input", data: "\r" },
    ]);
  });

  it("rejects a displayed string that contains a line break or terminal control byte", () => {
    for (const command of ["pwd\nls", "pwd\n", "pwd\r", "pwd\x03"]) {
      act(() => root.render(<TerminalPane sessionId="lesson" generation={0} practiceCommand={command} />));
      connect();
      expect(button("端末に入力").disabled).toBe(true);
      act(() => button("端末に入力").click());
      expect(Socket.current.send).not.toHaveBeenCalled();
    }
  });

  it("keeps practice controls out of other terminal views", () => {
    act(() => root.render(<TerminalPane sessionId="drill" generation={0} />));
    expect(button("端末に入力")).toBeUndefined();
    expect(button("Enter")).toBeUndefined();
  });
});
