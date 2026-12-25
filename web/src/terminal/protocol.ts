// WebSocket terminal protocol (see docs/api-spec.md §Terminal).
// client -> server: JSON text frames; server -> client: binary = PTY bytes,
// text = status and guide messages.

import type { ScenarioGuideResult } from "../api";

export type ClientMsg =
  | { type: "input"; data: string }
  | { type: "resize"; cols: number; rows: number }
  | { type: "ping" };

type ServerMessage =
  | { type: "status"; state: string; message?: string }
  | { type: "pong" }
  | { type: "guide"; guide: ScenarioGuideResult };

export const CloseCodes = {
  shellExited: 4000,
  unauthorized: 4401,
  notFound: 4404,
  notRunning: 4409,
  tooMany: 4429,
  serverError: 4500,
} as const;

/** Codes after which reconnecting cannot help. */
export function isTerminalClose(code: number): boolean {
  return code === CloseCodes.unauthorized || code === CloseCodes.notFound || code === CloseCodes.notRunning || code === CloseCodes.tooMany;
}

/** Exponential backoff with an upper bound, in milliseconds. */
export function backoff(attempt: number): number {
  return Math.min(10_000, 300 * 2 ** Math.max(0, attempt));
}

export function wsURL(sessionId: string, loc: { protocol: string; host: string } = window.location): string {
  const scheme = loc.protocol === "https:" ? "wss:" : "ws:";
  return `${scheme}//${loc.host}/ws/terminal/${encodeURIComponent(sessionId)}`;
}

export function encode(msg: ClientMsg): string { return JSON.stringify(msg); }

export function parseServerMessage(text: string): ServerMessage | null {
  try {
    const msg = JSON.parse(text) as ServerMessage | null;
    if (msg?.type === "status" || msg?.type === "pong") return msg;
    if (msg?.type === "guide" && msg.guide?.state?.guide && typeof msg.guide.accepted === "boolean" && typeof msg.guide.message === "string") return msg;
  } catch { /* ignore */ }
  return null;
}

/** Bytes the virtual key bar sends for each button. */
export const VirtualKeys: { label: string; seq: string }[] = [
  { label: "ESC", seq: "\x1b" },
  { label: "TAB", seq: "\t" },
  { label: "Ctrl+C", seq: "\x03" },
  { label: "Ctrl+W", seq: "\x17" },
  { label: "Ctrl+R", seq: "\x12" },
  { label: "Ctrl+O", seq: "\x0f" },
  { label: "Ctrl+X", seq: "\x18" },
  { label: "Ctrl+D", seq: "\x04" },
  { label: "↑", seq: "\x1b[A" },
  { label: "↓", seq: "\x1b[B" },
  { label: "←", seq: "\x1b[D" },
  { label: "→", seq: "\x1b[C" },
];
