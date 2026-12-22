import { describe, expect, it } from "vitest";
import { backoff, encode, isTerminalClose, parseServerMessage, wsURL, VirtualKeys, CloseCodes } from "./terminal/protocol";

describe("terminal protocol", () => {
  it("builds ws/wss URLs from the page origin", () => {
    expect(wsURL("abc", { protocol: "https:", host: "dojo.example.ts.net" })).toBe("wss://dojo.example.ts.net/ws/terminal/abc");
    expect(wsURL("a/b", { protocol: "http:", host: "localhost:8080" })).toBe("ws://localhost:8080/ws/terminal/a%2Fb");
  });
  it("encodes client messages as JSON", () => {
    expect(JSON.parse(encode({ type: "resize", cols: 120, rows: 40 }))).toEqual({ type: "resize", cols: 120, rows: 40 });
  });
  it("parses known terminal messages and ignores malformed or unknown messages", () => {
    const guide = { accepted: true, output: "", message: "", state: { guide: { generation: 0, step: 1 } } };
    expect(parseServerMessage('{"type":"status","state":"connected"}')).toEqual({ type: "status", state: "connected" });
    expect(parseServerMessage('{"type":"pong"}')).toEqual({ type: "pong" });
    expect(parseServerMessage(JSON.stringify({ type: "guide", guide }))).toEqual({ type: "guide", guide });
    expect(parseServerMessage('{"type":"guide"}')).toBeNull();
    expect(parseServerMessage('{"type":"other"}')).toBeNull();
    expect(parseServerMessage("not json")).toBeNull();
  });
  it("does not reconnect after fatal close codes", () => {
    expect(isTerminalClose(CloseCodes.unauthorized)).toBe(true);
    expect(isTerminalClose(CloseCodes.notRunning)).toBe(true);
    expect(isTerminalClose(CloseCodes.shellExited)).toBe(false);
    expect(isTerminalClose(1006)).toBe(false);
  });
  it("backs off exponentially with a cap", () => {
    expect(backoff(0)).toBe(300);
    expect(backoff(3)).toBe(2400);
    expect(backoff(20)).toBe(10_000);
  });
  it("maps the virtual keys to the right control bytes", () => {
    const m = Object.fromEntries(VirtualKeys.map((k) => [k.label, k.seq]));
    expect(m["ESC"]).toBe("\x1b");
    expect(m["Ctrl+O"]).toBe("\x0f"); // nano write-out
    expect(m["Ctrl+X"]).toBe("\x18"); // nano exit
    expect(m["Ctrl+W"]).toBe("\x17");
    expect(VirtualKeys).toHaveLength(12);
  });
});
