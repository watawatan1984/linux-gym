import { useCallback, useEffect, useState } from "react";
import { api, type QuizResult, type ScenarioView, type VerifyResult } from "../api";
import { Markdown } from "../markdown";
import { TerminalPane, type ConnState } from "../components/TerminalPane";
import { DictionaryDrawer, useDictionaryHotkey } from "../components/DictionaryDrawer";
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
  if (!v) return <main className="page">{err ? <p className="error">{err}</p> : <p>読み込み中…</p>}</main>;
  if (quiz) {
    return (
      <main className="page">
        <h2>{quiz.correct ? "完全クリア！" : "復旧は成功、クイズは不正解"}</h2>
        <p>正解: {v.quiz?.choices[quiz.correct_index]}</p>
        <Markdown text={quiz.explanation} />
        <button type="button" className="primary" onClick={() => navigate("/scenarios")}>シナリオ一覧へ</button>
      </main>
    );
  }
  return (
    <main className="workspace">
      <section className="left">
        <h2>{v.title}</h2>
        <Markdown text={v.description} />
        <h3>達成条件</h3>
        <ul>{v.objectives.map((o) => <li key={o}><Markdown text={o} /></li>)}</ul>
        <div className="hints">
          {v.hints.map((h) => <details key={h.level} open><summary>ヒント Lv{h.level}</summary><Markdown text={h.text} /></details>)}
          {v.max_hint_level < 3 && <button type="button" disabled={!!busy} onClick={() => run("ヒント", async () => setV(await api.scenarioHint(id, v.max_hint_level + 1)))}>ヒント Lv{v.max_hint_level + 1} を開く</button>}
        </div>
        {result && <div className={result.passed ? "result ok" : "result ng"} role="status"><strong>{result.passed ? "合格" : "不合格"}</strong><pre>{result.output}</pre></div>}
        {v.quiz && (
          <div className="quiz">
            <h3>振り返りクイズ</h3>
            <p>{v.quiz.question}</p>
            {v.quiz.choices.map((c, i) => <button type="button" key={i} disabled={!!busy} onClick={() => run("回答中…", async () => setQuiz(await api.scenarioQuiz(id, i)))}>{c}</button>)}
          </div>
        )}
        {err && <p className="error" role="alert">{err}</p>}
      </section>
      <section className="right">
        <div className="toolbar">
          <button type="button" className="primary" disabled={!!busy || v.verified} onClick={() => run("採点中…", async () => { const r = await api.scenarioVerify(id); setResult(r.result); setV(r.state); })}>採点する</button>
          <button type="button" disabled={!!busy} onClick={() => run("リセット中…", async () => { setResult(null); setV(await api.scenarioReset(id)); setGen((g) => g + 1); })}>環境リセット</button>
          <button type="button" onClick={toggle}>辞書 (Ctrl+K)</button>
          <button type="button" disabled={!!busy} onClick={() => run("終了中…", async () => { await api.endSession(id); navigate("/scenarios"); })}>終了</button>
          <span className={`conn ${conn}`}>{conn === "connected" ? "● 接続中" : "● 接続待ち"}</span>
          {busy && <span className="muted">{busy}</span>}
        </div>
        <TerminalPane sessionId={id} generation={gen} onState={setConn} />
      </section>
      <DictionaryDrawer open={drawer} onClose={() => setDrawer(false)} />
    </main>
  );
}
