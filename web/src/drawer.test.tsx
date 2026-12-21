import { act } from "react";
import { createRoot } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";

vi.mock("./api", () => ({ api: { dictionary: () => Promise.resolve({ entries: [] }) } }));
import { DictionaryDrawer } from "./components/DictionaryDrawer";

(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

describe("dictionary drawer", () => {
  let host: HTMLDivElement;
  afterEach(() => host?.remove());
  it("is a modal dialog that takes focus, keeps Tab inside and closes on Escape", async () => {
    host = document.createElement("div");
    document.body.append(host);
    const before = document.createElement("button");
    document.body.append(before);
    before.focus();
    const onClose = vi.fn();
    const root = createRoot(host);
    await act(async () => root.render(<DictionaryDrawer open onClose={onClose} />));
    const dialog = host.querySelector('[role="dialog"]') as HTMLElement;
    expect(dialog.getAttribute("aria-modal")).toBe("true");
    const input = dialog.querySelector("input")!;
    const close = dialog.querySelector("button")!;
    expect(document.activeElement).toBe(input);
    close.focus();
    dialog.dispatchEvent(new KeyboardEvent("keydown", { key: "Tab", bubbles: true }));
    expect(document.activeElement).toBe(input);
    input.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true }));
    expect(onClose).toHaveBeenCalledOnce();
    await act(async () => root.unmount());
    expect(document.activeElement).toBe(before);
    before.remove();
  });
});
