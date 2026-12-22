import { useEffect, useRef, useState } from "react";
import { api, type ScenarioMode, type ScenarioSummary } from "../api";
import { Level } from "../components/Level";
import { navigate } from "../router";
import { errorText } from "../util";

const catLabel: Record<string, string> = { nas: "NAS 構築・運用", ubuntu: "Ubuntu 障害対応" };

export function Scenarios() {
  const [list, setList] = useState<ScenarioSummary[] | null>(null);
  const [enabled, setEnabled] = useState(true);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState<{ id: string; mode: ScenarioMode } | null>(null);
  const starting = useRef(false);
  useEffect(() => { api.scenarios().then((r) => { setList(r.scenarios); setEnabled(r.enabled); }).catch((e) => setErr(errorText(e))); }, []);
  const start = async (id: string, mode: ScenarioMode) => {
    if (starting.current) return;
    starting.current = true;
    setBusy({ id, mode });
    setErr("");
    try {
      const v = await api.startScenario(id, mode);
      navigate(`/scenarios/play/${v.session_id}`);
    } catch (e) {
      setErr(errorText(e));
    } finally {
      starting.current = false;
      setBusy(null);
    }
  };
  return (
    <main className="page">
      <div className="page-head">
        <div>
          <h1>シナリオ</h1>
          <p>障害対応と NAS 構築を、壊れた実機で最初から最後まで。</p>
        </div>
      </div>
      {!enabled && <p className="notice" role="note">このサーバーでは Incus が無効のため、シナリオは起動できません（運用手順書 §シナリオ有効化を参照）。</p>}
      {err && <p className="msg error" role="alert">{err}</p>}
      {list === null && !err && <p className="app-loading" role="status">読み込み中…</p>}
      {list && list.length === 0 && <p className="muted">公開中のシナリオはまだありません。</p>}
      <div className="cards" style={{ marginTop: "var(--s4)" }}>
        {list?.map((s) => (
          <article className="card" key={s.id} aria-labelledby={`scenario-${s.id}`}>
            <span className="tag">{catLabel[s.category] ?? s.category}</span>
            <h2 id={`scenario-${s.id}`}>{s.title}</h2>
            <div className="meta"><Level value={s.difficulty} /><span>クリア {s.clear_count} 回</span></div>
            {!s.available && s.reason && <p className="reason">{s.reason}</p>}
            <div className="foot scenario-actions">
              <button type="button" disabled={!s.available || !!busy} onClick={() => start(s.id, "normal")}>
                {busy?.id === s.id && busy.mode === "normal" ? "起動中…" : "通常モード"}
              </button>
              {s.guide_available && (
                <button type="button" className={s.available ? "primary" : ""} disabled={!s.available || !!busy} onClick={() => start(s.id, "guide")}>
                  {busy?.id === s.id && busy.mode === "guide" ? "起動中…" : "ナビモード"}
                </button>
              )}
            </div>
          </article>
        ))}
      </div>
    </main>
  );
}
