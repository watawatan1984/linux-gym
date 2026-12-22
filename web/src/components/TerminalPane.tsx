import { useEffect, useRef, useState } from "react";
import { Terminal } from "@xterm/xterm";
import { FitAddon } from "@xterm/addon-fit";
import "@xterm/xterm/css/xterm.css";
import type { ScenarioGuideResult } from "../api";
import { backoff, encode, isTerminalClose, parseServerMessage, wsURL } from "../terminal/protocol";
import { VirtualKeyBar } from "./VirtualKeyBar";

/** Dark terminal palette, readable on --term-bg (#0d0e12) in both page themes. */
export const terminalTheme = {
  background: "#0d0e12", foreground: "#e6e6e9", cursor: "#93acff", cursorAccent: "#0d0e12",
  selectionBackground: "#2c3a66",
  black: "#1d1e24", red: "#ff7b7b", green: "#5ee08f", yellow: "#ffc95a", blue: "#8ab0ff", magenta: "#d6a2ff", cyan: "#6fd8e6", white: "#d6d6db",
  brightBlack: "#6a6a74", brightRed: "#ffa1a1", brightGreen: "#8ff0b1", brightYellow: "#ffdc8f", brightBlue: "#b3cbff", brightMagenta: "#e6c4ff", brightCyan: "#9fe8f1", brightWhite: "#f3f3f4",
};

export type ConnState = "connecting" | "connected" | "reconnecting" | "closed";

interface Props {
  sessionId: string;
  /** Bumped by the parent whenever the server replaces the shell (next item / reset). */
  generation: number;
  onState?: (s: ConnState) => void;
  onGuide?: (result: ScenarioGuideResult) => void;
  onReconnect?: () => void;
  /** A displayed shell command the learner can insert and submit separately. */
  practiceCommand?: string;
}

// xterm.js bound to the server PTY over WebSocket, with automatic
// reconnect (the server kills learner shells between drill items).
export function TerminalPane({ sessionId, generation, onState, onGuide, onReconnect, practiceCommand }: Props) {
  const host = useRef<HTMLDivElement>(null);
  const term = useRef<Terminal | null>(null);
  const ws = useRef<WebSocket | null>(null);
  const callbacks = useRef({ onGuide, onReconnect });
  const [state, setState] = useState<ConnState>("connecting");

  useEffect(() => { onState?.(state); }, [state, onState]);
  useEffect(() => { callbacks.current = { onGuide, onReconnect }; }, [onGuide, onReconnect]);

  useEffect(() => {
    if (!host.current) return;
    const t = new Terminal({ cursorBlink: true, fontSize: window.innerWidth < 720 ? 13 : 14, lineHeight: 1.2, scrollback: 5000, convertEol: false,
      fontFamily: "ui-monospace, 'SF Mono', SFMono-Regular, Menlo, Consolas, 'Noto Sans Mono CJK JP', monospace", theme: terminalTheme });
    const fit = new FitAddon();
    t.loadAddon(fit);
    t.open(host.current);
    term.current = t;
    import("@xterm/addon-webgl").then(({ WebglAddon }) => {
      try { t.loadAddon(new WebglAddon()); } catch { /* canvas renderer fallback */ }
    }).catch(() => undefined);

    let disposed = false;
    let hasConnected = false;
    let attempt = 0;
    let timer: number | undefined;
    const send = (s: string) => { if (ws.current?.readyState === WebSocket.OPEN) ws.current.send(s); };
    const dataSub = t.onData((d) => send(encode({ type: "input", data: d })));
    const resizeSub = t.onResize(({ cols, rows }) => send(encode({ type: "resize", cols, rows })));

    const connect = () => {
      if (disposed) return;
      setState(attempt === 0 ? "connecting" : "reconnecting");
      const sock = new WebSocket(wsURL(sessionId));
      sock.binaryType = "arraybuffer";
      ws.current = sock;
      let reportReconnect = hasConnected;
      sock.onopen = () => {
        attempt = 0;
        try { fit.fit(); } catch { /* not visible yet */ }
        sock.send(encode({ type: "resize", cols: t.cols, rows: t.rows }));
      };
      sock.onmessage = (ev) => {
        if (disposed || ws.current !== sock) return;
        if (ev.data instanceof ArrayBuffer) { t.write(new Uint8Array(ev.data)); return; }
        const msg = parseServerMessage(String(ev.data));
        if (msg?.type === "status" && msg.state === "connected") {
          setState("connected");
          hasConnected = true;
          if (reportReconnect) {
            reportReconnect = false;
            callbacks.current.onReconnect?.();
          }
        }
        if (msg?.type === "guide") callbacks.current.onGuide?.(msg.guide);
      };
      sock.onclose = (ev) => {
        if (disposed) return;
        if (isTerminalClose(ev.code)) { setState("closed"); t.write(`\r\n\x1b[33m[接続終了: ${ev.reason || ev.code}]\x1b[0m\r\n`); return; }
        setState("reconnecting");
        timer = window.setTimeout(connect, backoff(attempt++));
      };
    };
    connect();
    const ping = window.setInterval(() => send(encode({ type: "ping" })), 30_000);
    const ro = new ResizeObserver(() => { try { fit.fit(); } catch { /* ignore */ } });
    ro.observe(host.current);
    return () => {
      disposed = true;
      window.clearTimeout(timer);
      window.clearInterval(ping);
      ro.disconnect();
      dataSub.dispose();
      resizeSub.dispose();
      ws.current?.close(1000);
      t.dispose();
    };
  }, [sessionId, generation]);

  const sendKey = (seq: string) => {
    if (ws.current?.readyState === WebSocket.OPEN) ws.current.send(encode({ type: "input", data: seq }));
    term.current?.focus();
  };
  const canInsert = state === "connected" && !!practiceCommand && !/[^\x20-\x7e]/.test(practiceCommand);

  return (
    <div className="terminal-pane">
      {practiceCommand !== undefined && (
        <div className="toolbar practice-terminal-actions">
          <button type="button" className="primary" onClick={() => sendKey(practiceCommand)} disabled={!canInsert}>
            端末に入力
          </button>
          <button type="button" onClick={() => sendKey("\r")} disabled={state !== "connected"}>
            Enter
          </button>
        </div>
      )}
      <div className="terminal-host" ref={host} onClick={() => term.current?.focus()} aria-label="ターミナル（クリックして入力）" role="application" />
      <VirtualKeyBar onKey={sendKey} />
    </div>
  );
}
