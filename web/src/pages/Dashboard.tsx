import { useEffect, useState } from "react";
import { api, type Dashboard as D } from "../api";
import { navigate } from "../router";
import { errorText } from "../util";

const catLabel: Record<string, string> = {
  file_ops: "ファイル操作", perm_user: "権限・ユーザー", text_pipe: "テキスト処理", proc_sys: "プロセス・リソース", vim: "Vim", nano: "nano",
};

export function Dashboard() {
  const [d, setD] = useState<D | null>(null);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => { api.dashboard().then(setD).catch((e) => setErr(errorText(e))); }, []);
  const start = async () => {
    setBusy(true);
    setErr("");
    try {
      const v = await api.startDrillSet();
      navigate(`/drills/${v.session_id}`);
    } catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };
  if (!d) return <main className="page">{err ? <p className="error">{err}</p> : <p>読み込み中…</p>}</main>;
  const pct = Math.min(100, Math.round((d.today_solved / Math.max(1, d.daily_goal)) * 100));
  const resume = d.active_session
    ? d.active_session.mode === "drill" ? `/drills/${d.active_session.id}`
      : d.active_session.mode === "scenario" ? `/scenarios/play/${d.active_session.id}`
        : d.active_session.practice_lesson ? `/practice/${d.active_session.practice_lesson}/${d.active_session.id}` : `/sandbox/${d.active_session.id}`
    : "";
  return (
    <main className="page">
      <section className="hero practice-entry" aria-labelledby="practice-entry-title">
        <div>
          <h2 id="practice-entry-title">基礎コマンド練習</h2>
          <p>基本操作から、コマンドを組み合わせる実務練習まで。見本を見ながら端末で試せます。</p>
        </div>
        <button type="button" className="primary" onClick={() => navigate("/practice")}>基礎練習を始める</button>
      </section>
      <section className="hero">
        <div>
          <h2>今日の千本ノック</h2>
          <p className="big">{d.today_solved} / {d.daily_goal}</p>
          <div className="progress"><div style={{ width: `${pct}%` }} /></div>
          <p className="muted">連続学習 {d.streak_days} 日 ・ 復習待ち {d.due_reviews} 問 ・ 未出題 {d.new_drills} 問</p>
        </div>
        <div className="actions">
          {resume && <button type="button" onClick={() => navigate(resume)}>進行中のセッションを再開</button>}
          <button type="button" className="primary" disabled={busy} onClick={start}>{busy ? "環境を準備中…" : "次の10問を始める"}</button>
        </div>
      </section>
      {err && <p className="error" role="alert">{err}</p>}
      <section>
        <h3>カテゴリ別の習熟度（Box 平均・低い順）</h3>
        <table className="table">
          <thead><tr><th>カテゴリ</th><th>習熟度</th><th>出題済み</th></tr></thead>
          <tbody>
            {d.weak_categories.map((c) => (
              <tr key={c.category}><td>{catLabel[c.category] ?? c.category}</td><td>{c.avg_box.toFixed(1)} / 5</td><td>{c.seen} / {c.total}</td></tr>
            ))}
          </tbody>
        </table>
      </section>
      <section>
        <h3>直近12週の学習</h3>
        <div className="heatmap">
          {(d.heatmap ?? []).map((s) => (
            <span key={s.Date} title={`${s.Date}: ドリル${s.DrillsSolvedCount} / シナリオ${s.ScenariosClearedCount}`}
              className={`cell l${Math.min(4, Math.ceil(s.DrillsSolvedCount / 13) + s.ScenariosClearedCount)}`} />
          ))}
        </div>
      </section>
    </main>
  );
}
