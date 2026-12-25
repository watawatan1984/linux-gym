import { useEffect, useState } from "react";
import { api, classLabel, type ClassLevel, type DailyStat, type Dashboard as D } from "../api";
import { ClassPicker } from "../components/ClassPicker";
import { navigate } from "../router";
import { errorText } from "../util";

export const catLabel: Record<string, string> = {
  file_ops: "ファイル操作", perm_user: "権限・ユーザー", text_pipe: "テキスト処理", proc_sys: "プロセス・リソース", ops: "サーバー運用", net: "通信・SSH", git: "Git", vim: "Vim", nano: "nano",
};

/** Heatmap level 0-4 for one day. */
export function heatLevel(drills: number, scenarios: number): number {
  return Math.min(4, Math.ceil(drills / 13) + scenarios);
}

export interface HeatDay { date: string; drills: number; scenarios: number; level: number }

function ymd(d: Date): string {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
}

/**
 * The last `days` days ending `today`, oldest first, with the server's
 * sparse stats filled in, plus how many blank cells go before the first day
 * so that each column of the heatmap is one week starting on Monday.
 */
export function heatDays(stats: DailyStat[] | null, today: Date, days = 84): { lead: number; days: HeatDay[] } {
  const by = new Map((stats ?? []).map((s) => [s.Date, s]));
  const out: HeatDay[] = [];
  const first = new Date(today.getFullYear(), today.getMonth(), today.getDate() - (days - 1));
  for (let i = 0; i < days; i++) {
    const d = new Date(first.getFullYear(), first.getMonth(), first.getDate() + i);
    const key = ymd(d);
    const s = by.get(key);
    const drills = s?.DrillsSolvedCount ?? 0;
    const scenarios = s?.ScenariosClearedCount ?? 0;
    out.push({ date: key, drills, scenarios, level: heatLevel(drills, scenarios) });
  }
  return { lead: (first.getDay() + 6) % 7, days: out };
}

export function Dashboard() {
  const [d, setD] = useState<D | null>(null);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const [level, setLevel] = useState<ClassLevel>("beginner");
  useEffect(() => { api.dashboard().then((r) => { setLevel(r.drill_level); setD(r); }).catch((e) => setErr(errorText(e))); }, []);
  const start = async () => {
    setBusy(true);
    setErr("");
    try {
      const v = await api.startDrillSet(level);
      navigate(`/drills/${v.session_id}`);
    } catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };
  if (!d) return <main className="page">{err ? <p className="msg error" role="alert">{err}</p> : <p className="app-loading" role="status">読み込み中…</p>}</main>;
  const pct = Math.min(100, Math.round((d.today_solved / Math.max(1, d.daily_goal)) * 100));
  const left = Math.max(0, d.daily_goal - d.today_solved);
  const heat = heatDays(d.heatmap, new Date());
  const reflex = d.levels.find((l) => l.level === level)?.reflex ?? { total: 0, mastered: 0, learning: 0, due: 0 };
  const resume = d.active_session
    ? d.active_session.mode === "drill" ? `/drills/${d.active_session.id}`
      : d.active_session.mode === "scenario" ? `/scenarios/play/${d.active_session.id}`
        : d.active_session.practice_lesson ? `/practice/${d.active_session.practice_lesson}/${d.active_session.id}` : `/sandbox/${d.active_session.id}`
    : "";
  return (
    <main className="page">
      <section className="hero" aria-labelledby="today">
        <div>
          <h1 id="today">今日の千本ノック</h1>
          <p className="display num">
            <span className="n">{d.today_solved}</span><span className="of">/ {d.daily_goal}</span>
          </p>
          <div className="meter" role="progressbar" aria-label="今日の目標の達成度" aria-valuemin={0} aria-valuemax={100} aria-valuenow={pct}>
            <span style={{ width: `${pct}%` }} />
          </div>
          <p className="sub">{left > 0 ? `あと ${left} 問で今日の目標です。` : "今日の目標を達成しました。"}</p>
        </div>
        <ClassPicker value={level} onChange={setLevel}
          detail={(l) => {
            const c = d.levels.find((x) => x.level === l);
            return c && <><span>全 {c.total} 問</span><span>未出題 {c.total - c.seen}</span><span>復習 {c.due}</span></>;
          }} />
        <div className="cta">
          <button type="button" className="primary lg" disabled={busy} onClick={start}>{busy ? "環境を準備中…" : "次の10問を始める"}</button>
          {resume && <button type="button" className="lg" onClick={() => navigate(resume)}>進行中のセッションを再開</button>}
        </div>
      </section>
      {err && <p className="msg error" role="alert">{err}</p>}
      <div className="grid-2 entries">
        <section className="panel entry" aria-labelledby="reflex-entry-title">
          <h2 id="reflex-entry-title">反射トレーニング</h2>
          <p>よく使うコマンドを、見本なしで考えずに打てるまで繰り返します。正解は千本ノックの本数に入ります。</p>
          <p className="entry-count num">{classLabel[level]}: 反射で打てる <strong>{reflex.mastered}</strong> / {reflex.total} 枚{reflex.due > 0 && `（復習 ${reflex.due}）`}</p>
          <button type="button" className="primary" onClick={() => navigate(`/reflex/${level}`)}>反射トレーニングを始める</button>
        </section>
        <section className="panel entry" aria-labelledby="practice-entry-title">
          <h2 id="practice-entry-title">基礎コマンド練習</h2>
          <p>基本操作から、コマンドを組み合わせる実務練習まで。見本を見ながら端末で試せます。千本ノックの本数には入りません。</p>
          <button type="button" onClick={() => navigate("/practice")}>基礎練習を始める</button>
        </section>
      </div>
      <dl className="stats">
        <div className="stat"><dt>連続学習</dt><dd className="num">{d.streak_days}<small>日</small></dd></div>
        <div className="stat"><dt>復習待ち</dt><dd className="num">{d.due_reviews}<small>問</small></dd></div>
        <div className="stat"><dt>未出題</dt><dd className="num">{d.new_drills}<small>問</small></dd></div>
      </dl>
      <div className="grid-2">
        <section className="panel" aria-labelledby="mastery">
          <h2 id="mastery">カテゴリ別の習熟度</h2>
          <p className="sub">復習の段階（Box 1〜5）の平均。低い順に並べています。</p>
          <ul className="bars">
            {d.weak_categories.map((c) => (
              <li key={c.category}>
                <span className="label">{catLabel[c.category] ?? c.category}</span>
                <span className="val num">{c.avg_box.toFixed(1)} / 5 ・ 出題 {c.seen}/{c.total}</span>
                <span className="track" aria-hidden="true"><span style={{ width: `${Math.round((c.avg_box / 5) * 100)}%` }} /></span>
              </li>
            ))}
          </ul>
        </section>
        <section className="panel" aria-labelledby="history">
          <h2 id="history">直近12週の学習</h2>
          <p className="sub">1 マスが 1 日。濃いほど多く解いた日です。</p>
          <div className="heatmap" role="img" aria-label={`直近12週で学習した日: ${heat.days.filter((h) => h.drills + h.scenarios > 0).length} 日`}>
            {Array.from({ length: heat.lead }, (_, i) => <span key={`pad${i}`} className="cell pad" />)}
            {heat.days.map((h) => (
              <span key={h.date} title={`${h.date}: ドリル ${h.drills} 問 / シナリオ ${h.scenarios} 件`} className={`cell l${h.level}`} />
            ))}
          </div>
          <div className="legend" aria-hidden="true">少ない<span className="cell" /><span className="cell l1" /><span className="cell l2" /><span className="cell l3" /><span className="cell l4" />多い</div>
        </section>
      </div>
    </main>
  );
}
