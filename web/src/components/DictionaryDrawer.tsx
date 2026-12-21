import { useEffect, useRef, useState } from "react";
import { api, type DictionaryEntry } from "../api";
import { DictionaryCard } from "./DictionaryCard";

// Slide-in dictionary (Ctrl/Cmd+K) usable during drills and scenarios.
// Escape or the backdrop closes it; focus returns to where it was.
export function DictionaryDrawer({ open, onClose, initial }: { open: boolean; onClose: () => void; initial?: string }) {
  const [q, setQ] = useState(initial ?? "");
  const [entries, setEntries] = useState<DictionaryEntry[]>([]);
  const input = useRef<HTMLInputElement>(null);
  useEffect(() => {
    if (!open) return;
    const back = document.activeElement as HTMLElement | null;
    input.current?.focus();
    return () => back?.focus?.();
  }, [open]);
  useEffect(() => {
    if (!open) return;
    const h = window.setTimeout(() => { api.dictionary(q).then((r) => setEntries(r.entries)).catch(() => setEntries([])); }, 150);
    return () => window.clearTimeout(h);
  }, [q, open]);
  if (!open) return null;
  return (
    <>
      <div className="scrim" onClick={onClose} aria-hidden="true" />
      <aside className="drawer" role="dialog" aria-modal="true" aria-label="実戦辞書" onKeyDown={(e) => {
        if (e.key === "Escape") { onClose(); return; }
        if (e.key !== "Tab") return;
        // Keep Tab inside the open dialog.
        const f = e.currentTarget.querySelectorAll<HTMLElement>("input, button, [href], [tabindex]:not([tabindex='-1'])");
        const first = f[0], last = f[f.length - 1];
        if (e.shiftKey && document.activeElement === first) { e.preventDefault(); last?.focus(); }
        else if (!e.shiftKey && document.activeElement === last) { e.preventDefault(); first?.focus(); }
      }}>
        <div className="drawer-head">
          <input ref={input} type="search" value={q} onChange={(e) => setQ(e.target.value)} placeholder="コマンド・オプションを検索 (例: find, mdadm)" aria-label="辞書を検索" />
          <button type="button" onClick={onClose}>閉じる</button>
        </div>
        <div className="drawer-body">
          {entries.map((e) => <DictionaryCard key={e.id} entry={e} compact />)}
          {entries.length === 0 && <p className="muted">該当なし</p>}
        </div>
      </aside>
    </>
  );
}

export function useDictionaryHotkey(toggle: () => void) {
  useEffect(() => {
    const h = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "k") { e.preventDefault(); toggle(); }
    };
    window.addEventListener("keydown", h);
    return () => window.removeEventListener("keydown", h);
  }, [toggle]);
}
