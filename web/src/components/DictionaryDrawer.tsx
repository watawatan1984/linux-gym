import { useEffect, useRef, useState } from "react";
import { api, type DictionaryEntry } from "../api";
import { DictionaryCard } from "./DictionaryCard";

// Slide-in dictionary (Cmd/Ctrl+K) usable during drills and scenarios.
export function DictionaryDrawer({ open, onClose, initial }: { open: boolean; onClose: () => void; initial?: string }) {
  const [q, setQ] = useState(initial ?? "");
  const [entries, setEntries] = useState<DictionaryEntry[]>([]);
  const input = useRef<HTMLInputElement>(null);
  useEffect(() => { if (open) input.current?.focus(); }, [open]);
  useEffect(() => {
    if (!open) return;
    const h = window.setTimeout(() => { api.dictionary(q).then((r) => setEntries(r.entries)).catch(() => setEntries([])); }, 150);
    return () => window.clearTimeout(h);
  }, [q, open]);
  if (!open) return null;
  return (
    <aside className="drawer" role="dialog" aria-label="実戦辞書" onKeyDown={(e) => e.key === "Escape" && onClose()}>
      <div className="drawer-head">
        <input ref={input} value={q} onChange={(e) => setQ(e.target.value)} placeholder="コマンド・オプションを検索 (例: find, mdadm)" />
        <button type="button" onClick={onClose}>閉じる</button>
      </div>
      <div className="drawer-body">
        {entries.map((e) => <DictionaryCard key={e.id} entry={e} compact />)}
        {entries.length === 0 && <p className="muted">該当なし</p>}
      </div>
    </aside>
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
