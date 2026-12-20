import { useEffect, useState } from "react";
import { api, type DictionaryEntry } from "../api";
import { DictionaryCard } from "../components/DictionaryCard";
import { navigate } from "../router";
import { errorText } from "../util";

const cats = [["", "すべて"], ["linux", "Linux基本"], ["vim", "Vim"], ["nano", "nano"], ["troubleshoot", "障害調査"], ["nas", "NAS"]] as const;

export function Dictionary() {
  const [q, setQ] = useState("");
  const [cat, setCat] = useState("");
  const [entries, setEntries] = useState<DictionaryEntry[]>([]);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    const h = window.setTimeout(() => api.dictionary(q, cat).then((r) => setEntries(r.entries)).catch((e) => setErr(errorText(e))), 150);
    return () => window.clearTimeout(h);
  }, [q, cat]);
  const sandbox = async () => {
    setBusy(true);
    try { const r = await api.startSandbox(); navigate(`/sandbox/${r.session_id}`); } catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };
  return (
    <main className="page">
      <div className="row">
        <h2>実戦辞書</h2>
        <button type="button" onClick={sandbox} disabled={busy}>{busy ? "起動中…" : "今すぐサンドボックスで試す"}</button>
      </div>
      <div className="row">
        <input value={q} onChange={(e) => setQ(e.target.value)} placeholder="検索" aria-label="検索" />
        <select value={cat} onChange={(e) => setCat(e.target.value)} aria-label="カテゴリ">
          {cats.map(([v, l]) => <option key={v} value={v}>{l}</option>)}
        </select>
      </div>
      {err && <p className="error">{err}</p>}
      {entries.map((e) => <DictionaryCard key={e.id} entry={e} />)}
    </main>
  );
}

export function Sandbox({ id, Terminal }: { id: string; Terminal: (p: { sessionId: string; generation: number }) => React.JSX.Element }) {
  const end = async () => { try { await api.endSession(id); } finally { navigate("/dictionary"); } };
  return (
    <main className="workspace single">
      <section className="right">
        <div className="toolbar"><strong>サンドボックス（ネットワーク遮断・30分無操作で自動破棄）</strong><button type="button" onClick={end}>終了</button></div>
        <Terminal sessionId={id} generation={0} />
      </section>
    </main>
  );
}
