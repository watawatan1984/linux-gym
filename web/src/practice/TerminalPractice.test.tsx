import { act } from "react";
import { createRoot } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { TerminalPane } from "../components/TerminalPane";

const terminal = vi.hoisted(() => ({ focus: vi.fn(), write: vi.fn() }));
vi.mock("@xterm/xterm", () => ({
  Terminal: class {
    cols = 80;
    rows = 24;
    loadAddon() {}
    open() {}
    focus = terminal.focus;
    write = terminal.write;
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
  onmessage?: (event: MessageEvent) => void;
  onclose?: (event: CloseEvent) => void;
  send = vi.fn<(payload: string) => void>();
  close() {}
  constructor() { Socket.current = this; }
}

describe("terminal pane", () => {
  let host: HTMLDivElement;
  let root: ReturnType<typeof createRoot>;

  beforeEach(() => {
    vi.clearAllMocks();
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
    vi.useRealTimers();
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

  it("writes PTY bytes normally and forwards guide events without reconnecting or focusing", () => {
    const before = vi.fn();
    const after = vi.fn();
    act(() => root.render(<TerminalPane sessionId="scenario" generation={0} onGuide={before} />));
    const socket = Socket.current;
    connect();

    act(() => root.render(<TerminalPane sessionId="scenario" generation={0} onGuide={after} />));
    expect(Socket.current).toBe(socket);

    const pty = Uint8Array.of(112, 119, 100, 13, 10);
    act(() => socket.onmessage?.(new MessageEvent("message", { data: pty.buffer })));
    expect(terminal.write).toHaveBeenCalledExactlyOnceWith(pty);
    expect(after).not.toHaveBeenCalled();

    const guide = { accepted: true, output: "", message: "", state: { guide: { generation: 0, step: 1 } } };
    const event = new MessageEvent("message", { data: JSON.stringify({ type: "guide", guide }) });
    act(() => socket.onmessage?.(event));
    expect(after).toHaveBeenCalledExactlyOnceWith(guide);
    expect(before).not.toHaveBeenCalled();
    expect(terminal.focus).not.toHaveBeenCalled();

    act(() => root.render(<TerminalPane sessionId="scenario" generation={1} onGuide={after} />));
    expect(Socket.current).not.toBe(socket);
    act(() => socket.onmessage?.(event));
    expect(after).toHaveBeenCalledTimes(1);
  });

  it("reports when a previously connected terminal establishes a new socket", () => {
    vi.useFakeTimers();
    const onReconnect = vi.fn();
    act(() => root.render(<TerminalPane sessionId="scenario" generation={0} onReconnect={onReconnect} />));
    const socket = Socket.current;
    connect();
    expect(onReconnect).not.toHaveBeenCalled();

    act(() => socket.onclose?.(new CloseEvent("close", { code: 1006 })));
    act(() => vi.advanceTimersByTime(300));
    expect(Socket.current).not.toBe(socket);
    connect();
    connect();
    expect(onReconnect).toHaveBeenCalledTimes(1);

    act(() => root.render(<TerminalPane sessionId="scenario" generation={1} onReconnect={onReconnect} />));
    connect();
    expect(onReconnect).toHaveBeenCalledTimes(1);
  });
});
