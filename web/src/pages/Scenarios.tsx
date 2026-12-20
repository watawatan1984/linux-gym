import { useEffect, useState } from "react";
import { api, type ScenarioSummary } from "../api";
import { navigate } from "../router";
import { errorText } from "../util";

export function Scenarios() {
  const [list, setList] = useState<ScenarioSummary[] | null>(null);
  const [enabled, setEnabled] = useState(true);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState("");
  useEffect(() => { api.scenarios().then((r) => { setList(r.scenarios); setEnabled(r.enabled); }).catch((e) => setErr(errorText(e))); }, []);
  const start = async (id: string) => {
    setBusy(id);
    setErr("");
    try { const v = await api.startScenario(id); navigate(`/scenarios/play/${v.session_id}`); }
    catch (e) { setErr(errorText(e)); } finally { setBusy(""); }
  };
  return (
    <main className="page">
      <h2>シナリオケース（障害対応・NAS構築）</h2>
      {!enabled && <p className="notice">このサーバーでは Incus が無効のため、シナリオは起動できません（運用手順書 §シナリオ有効化を参照）。</p>}
      {err && <p className="error" role="alert">{err}</p>}
      {list && list.length === 0 && <p className="muted">公開中のシナリオはまだありません。</p>}
      <div className="cards">
        {list?.map((s) => (
          <div className="card" key={s.id}>
            <h3>{s.title}</h3>
            <p className="muted">{s.category} ・ 難易度 {"★".repeat(s.difficulty)} ・ クリア {s.clear_count} 回</p>
            {!s.available && <p className="muted">{s.reason}</p>}
            <button type="button" disabled={!s.available || !!busy} onClick={() => start(s.id)}>{busy === s.id ? "環境を構築中…" : "開始"}</button>
          </div>
        ))}
      </div>
    </main>
  );
}
