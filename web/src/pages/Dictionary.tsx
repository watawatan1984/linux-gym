import { useEffect, useState } from "react";
import { api, type DictionaryEntry } from "../api";
import { DictionaryCard } from "../components/DictionaryCard";
import { IconSearch } from "../icons";
import { navigate } from "../router";
import { errorText } from "../util";

const cats = [["", "すべてのカテゴリ"], ["linux", "Linux基本"], ["vim", "Vim"], ["nano", "nano"], ["troubleshoot", "障害調査"], ["nas", "NAS"]] as const;

export function Dictionary() {
  const [q, setQ] = useState("");
  const [cat, setCat] = useState("");
  const [entries, setEntries] = useState<DictionaryEntry[] | null>(null);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    const h = window.setTimeout(() => api.dictionary(q, cat).then((r) => setEntries(r.entries)).catch((e) => setErr(errorText(e))), q ? 150 : 0);
    return () => window.clearTimeout(h);
  }, [q, cat]);
  const sandbox = async () => {
    setBusy(true);
    try { const r = await api.startSandbox(); navigate(`/sandbox/${r.session_id}`); } catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };
  return (
    <main className="page">
      <div className="page-head">
        <div>
          <h1>実戦辞書</h1>
          <p>よく使うオプションと、そのまま貼れる例。</p>
        </div>
        <button type="button" onClick={sandbox} disabled={busy}>{busy ? "起動中…" : "サンドボックスで試す"}</button>
      </div>
      <div className="search" role="search">
        <div className="q"><IconSearch /><input type="search" value={q} onChange={(e) => setQ(e.target.value)} placeholder="コマンド・オプションを検索（例: find, mdadm）" aria-label="検索" /></div>
        <select value={cat} onChange={(e) => setCat(e.target.value)} aria-label="カテゴリ">
          {cats.map(([v, l]) => <option key={v} value={v}>{l}</option>)}
        </select>
      </div>
      {err && <p className="msg error" role="alert">{err}</p>}
      {entries === null && !err && <p className="app-loading" role="status">読み込み中…</p>}
      {entries && <p className="muted" role="status" style={{ fontSize: "var(--fs-sm)" }}>{entries.length} 件</p>}
      <div className="dict-list">{entries?.map((e) => <DictionaryCard key={e.id} entry={e} />)}</div>
    </main>
  );
}
