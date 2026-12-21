import { useCallback, useEffect, useState } from "react";
import { api, type QuizResult, type ScenarioView, type VerifyResult } from "../api";
import { Markdown } from "../markdown";
import { TerminalPane, type ConnState } from "../components/TerminalPane";
import { DictionaryDrawer, useDictionaryHotkey } from "../components/DictionaryDrawer";
import { ConnBadge } from "../components/ConnBadge";
import { Level } from "../components/Level";
import { navigate } from "../router";
import { errorText } from "../util";

export function ScenarioPlay({ id }: { id: string }) {
  const [v, setV] = useState<ScenarioView | null>(null);
  const [result, setResult] = useState<VerifyResult | null>(null);
  const [quiz, setQuiz] = useState<QuizResult | null>(null);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState("");
  const [gen, setGen] = useState(0);
  const [conn, setConn] = useState<ConnState>("connecting");
  const [drawer, setDrawer] = useState(false);
  const toggle = useCallback(() => setDrawer((o) => !o), []);
  useDictionaryHotkey(toggle);
  useEffect(() => { api.scenarioState(id).then(setV).catch((e) => setErr(errorText(e))); }, [id]);
  const run = async (label: string, fn: () => Promise<void>) => {
    setBusy(label); setErr("");
    try { await fn(); } catch (e) { setErr(errorText(e)); } finally { setBusy(""); }
  };
  if (!v) return <main className="page">{err ? <p className="msg error" role="alert">{err}</p> : <p className="app-loading" role="status">読み込み中…</p>}</main>;
  if (quiz) {
    return (
      <main className="page done">
        <h1>{quiz.correct ? "完全クリア！" : "復旧は成功、クイズは不正解"}</h1>
        <p className="sub">正解: {v.quiz?.choices[quiz.correct_index]}</p>
        <div className="panel" style={{ textAlign: "left", maxWidth: 640, margin: "0 auto var(--s5)" }}><Markdown text={quiz.explanation} /></div>
        <button type="button" className="primary lg" onClick={() => navigate("/scenarios")}>シナリオ一覧へ</button>
      </main>
    );
  }
  return (
    <main className="workspace">
      <section className="left" aria-label="シナリオ">
        <div className="progress-head"><span>シナリオ ・ {v.category}</span>{v.verified && <span className="ok-text">復旧済み</span>}</div>
        <h1>{v.title}</h1>
        <ul className="chips"><li className="chip"><Level value={v.difficulty} /></li></ul>
        <Markdown text={v.description} />
        <h2 className="h-sub">達成条件</h2>
        <ul className="objectives">{v.objectives.map((o) => <li key={o}><Markdown text={o} /></li>)}</ul>
        <div className="hints">
          {v.hints.map((h) => <details key={h.level} open><summary>ヒント Lv{h.level}</summary><Markdown text={h.text} /></details>)}
          {v.max_hint_level < 3 && <button type="button" className="small" disabled={!!busy} onClick={() => run("ヒント", async () => setV(await api.scenarioHint(id, v.max_hint_level + 1)))}>ヒント Lv{v.max_hint_level + 1} を開く</button>}
        </div>
        {result && <div className={result.passed ? "result ok" : "result ng"} role="status"><strong>{result.passed ? "合格" : "不合格"}</strong>{result.output && <pre>{result.output}</pre>}</div>}
        {v.quiz && (
          <div className="quiz">
            <h2 className="h-sub">振り返りクイズ</h2>
            <p>{v.quiz.question}</p>
            <div className="choices">
              {v.quiz.choices.map((c, i) => <button type="button" key={i} disabled={!!busy} onClick={() => run("回答中…", async () => setQuiz(await api.scenarioQuiz(id, i)))}>{c}</button>)}
            </div>
          </div>
        )}
        {err && <p className="msg error" role="alert">{err}</p>}
      </section>
      <section className="right" aria-label="ターミナル">
        <div className="toolbar">
          <button type="button" className="primary" disabled={!!busy || v.verified} onClick={() => run("採点中…", async () => { const r = await api.scenarioVerify(id); setResult(r.result); setV(r.state); })}>採点する</button>
          <button type="button" disabled={!!busy} onClick={() => run("リセット中…", async () => { setResult(null); setV(await api.scenarioReset(id)); setGen((g) => g + 1); })}>環境リセット</button>
          <span className="sep hide-sm" />
          <button type="button" className="ghost" onClick={toggle} aria-keyshortcuts="Control+K">辞書 <kbd className="hide-sm">Ctrl K</kbd></button>
          <button type="button" className="ghost" disabled={!!busy} onClick={() => run("終了中…", async () => { await api.endSession(id); navigate("/scenarios"); })}>終了</button>
          {busy && <span className="busy" role="status">{busy}</span>}
          <ConnBadge state={conn} />
        </div>
        <TerminalPane sessionId={id} generation={gen} onState={setConn} />
      </section>
      <DictionaryDrawer open={drawer} onClose={() => setDrawer(false)} />
    </main>
  );
}
