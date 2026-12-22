import { useCallback, useEffect, useRef, useState } from "react";
import { api, type QuizResult, type ScenarioGuideCommandFeedback, type ScenarioGuideResult, type ScenarioGuideView, type ScenarioView, type VerifyResult } from "../api";
import { Markdown } from "../markdown";
import { TerminalPane, type ConnState } from "../components/TerminalPane";
import { DictionaryDrawer, useDictionaryHotkey } from "../components/DictionaryDrawer";
import { ConnBadge } from "../components/ConnBadge";
import { Level } from "../components/Level";
import { navigate } from "../router";
import { errorText } from "../util";

type GuideFeedback = Pick<ScenarioGuideResult, "command_feedback" | "message">;

const guideStatus: Record<ScenarioGuideCommandFeedback["status"], string> = {
  running: "実行中",
  passed: "確認できました",
  failed: "結果を確認",
  other: "別の操作",
};

function ScenarioGuide({ guide, feedback, verified }: { guide: ScenarioGuideView; feedback?: GuideFeedback; verified: boolean }) {
  const attempt = feedback?.command_feedback;
  const outcome = !attempt || attempt.status === "passed" ? guide.completed : undefined;

  return (
    <section className="scenario-guide" aria-labelledby="scenario-guide-title">
      {guide.current ? (
        <>
          <p className="guide-position">手順 {guide.step + 1} / {guide.total}</p>
          <h2 id="scenario-guide-title">{guide.current.title}</h2>
          <pre aria-label="次のコマンド"><code className="guide-next-command">{guide.current.command}</code></pre>
          <Markdown text={guide.current.instruction} />
          {guide.current.meaning && <p className="guide-meaning">{guide.current.meaning}</p>}
        </>
      ) : (
        <>
          <h2 id="scenario-guide-title">ナビの手順が完了しました</h2>
          {!verified && <p>「採点する」で復旧を確認します。</p>}
        </>
      )}
      <div aria-live="polite" aria-atomic="true">
        {attempt && (
          <div className="guide-feedback" data-status={attempt.status}>
            <p className="guide-feedback-head">
              <strong>{guideStatus[attempt.status]}</strong>
              {attempt.exit_code !== undefined && <span>終了コード {attempt.exit_code}</span>}
            </p>
            <code className="guide-observed-command">{attempt.command}</code>
            <p>{attempt.explanation}</p>
            {feedback?.message && <p className="guide-advice">{feedback.message}</p>}
            {outcome && <Markdown text={outcome} />}
          </div>
        )}
        {!attempt && feedback?.message && <p className="msg error" role="alert">{feedback.message}</p>}
        {!attempt && outcome && (
          <div className="guide-feedback" data-status="passed">
            <p className="guide-feedback-head"><strong>手順 {guide.step} で分かったこと</strong></p>
            <Markdown text={outcome} />
          </div>
        )}
      </div>
    </section>
  );
}

export function ScenarioPlay({ id }: { id: string }) {
  const [{ view: v, feedback }, setScenario] = useState<{ view: ScenarioView | null; feedback?: GuideFeedback }>({ view: null });
  const [result, setResult] = useState<VerifyResult | null>(null);
  const [quiz, setQuiz] = useState<QuizResult | null>(null);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState("");
  const running = useRef(false);
  const [gen, setGen] = useState(0);
  const [conn, setConn] = useState<ConnState>("connecting");
  const [drawer, setDrawer] = useState(false);
  const toggle = useCallback(() => setDrawer((o) => !o), []);
  const setV = useCallback((view: ScenarioView) => setScenario({ view }), []);
  useDictionaryHotkey(toggle);
  useEffect(() => { api.scenarioState(id).then(setV).catch((e) => setErr(errorText(e))); }, [id, setV]);
  const run = async (label: string, fn: () => Promise<void>) => {
    if (running.current) return;
    running.current = true;
    setBusy(label); setErr("");
    try { await fn(); } catch (e) { setErr(errorText(e)); } finally { running.current = false; setBusy(""); }
  };

  const guided = v?.mode === "guide";
  const guide = guided ? v?.guide : undefined;
  const guideIncomplete = guided && (!guide || guide.step < guide.total);
  const applyGuideState = useCallback((state: ScenarioView, feedback?: GuideFeedback) => {
    setScenario((previous) => {
      const { view } = previous;
      const current = view?.guide;
      const next = state.guide;
      if (!current || !next || view.verified || view.session_id !== state.session_id ||
        current.generation !== next.generation || next.step < current.step) return previous;
      if (next.step === current.step && !feedback) return previous;
      return { view: state, feedback };
    });
  }, []);
  const onGuide = useCallback(({ state, message, command_feedback }: ScenarioGuideResult) => {
    applyGuideState(state, message || command_feedback ? { message, command_feedback } : undefined);
  }, [applyGuideState]);
  const onReconnect = useCallback(() => {
    setScenario((previous) => previous.feedback?.command_feedback?.status === "running" ? { view: previous.view } : previous);
    void api.scenarioState(id).then(applyGuideState).catch(() => { /* keep the last known guide state */ });
  }, [id, applyGuideState]);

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
  const overview = (
    <>
      <Markdown text={v.description} />
      <h2 className="h-sub">達成条件</h2>
      <ul className="objectives">{v.objectives.map((o) => <li key={o}><Markdown text={o} /></li>)}</ul>
    </>
  );
  return (
    <main className={guided ? "workspace scenario-guided" : "workspace"}>
      <section className="left" aria-label="シナリオ">
        {(!guided || v.verified) && <div className="progress-head">{!guided && <span>シナリオ ・ {v.category}</span>}{v.verified && <span className="ok-text">復旧済み</span>}</div>}
        <div className="scenario-heading">
          <h1>{v.title}</h1>
          <ul className="chips">
            <li className="chip"><Level value={v.difficulty} /></li>
            <li className={`chip${guided ? " guide-mode" : ""}`}>{guided ? "ナビモード" : "通常モード"}</li>
          </ul>
        </div>
        {guide && <ScenarioGuide guide={guide} feedback={feedback} verified={v.verified} />}
        {guided ? <details className="scenario-overview"><summary>シナリオの概要</summary>{overview}</details> : overview}
        {!guided && (
          <div className="hints">
            {v.hints.map((h) => <details key={h.level} open><summary>ヒント Lv{h.level}</summary><Markdown text={h.text} /></details>)}
            {v.max_hint_level < 3 && <button type="button" className="small" disabled={!!busy} onClick={() => run("ヒント", async () => setV(await api.scenarioHint(id, v.max_hint_level + 1)))}>ヒント Lv{v.max_hint_level + 1} を開く</button>}
          </div>
        )}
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
          <button type="button" className="primary" disabled={!!busy || v.verified || guideIncomplete} onClick={() => run("採点中…", async () => { const r = await api.scenarioVerify(id); setResult(r.result); setV(r.state); })}>採点する</button>
          <button type="button" disabled={!!busy} onClick={() => run("リセット中…", async () => {
            setV(await api.scenarioReset(id));
            setResult(null);
            setGen((g) => g + 1);
          })}>環境リセット</button>
          <span className="sep hide-sm" />
          <button type="button" className="ghost" onClick={toggle} aria-keyshortcuts="Control+K">辞書 <kbd className="hide-sm">Ctrl K</kbd></button>
          <button type="button" className="ghost" disabled={!!busy} onClick={() => run("終了中…", async () => { await api.endSession(id); navigate("/scenarios"); })}>終了</button>
          {busy && <span className="busy" role="status">{busy}</span>}
          <ConnBadge state={conn} />
        </div>
        <TerminalPane sessionId={id} generation={gen} onState={setConn}
          onGuide={guided ? onGuide : undefined} onReconnect={guided ? onReconnect : undefined} />
      </section>
      <DictionaryDrawer open={drawer} onClose={() => setDrawer(false)} />
    </main>
  );
}
