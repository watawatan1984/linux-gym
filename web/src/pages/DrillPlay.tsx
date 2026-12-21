import { useCallback, useEffect, useState } from "react";
import { api, type DrillView, type VerifyResult } from "../api";
import { Markdown } from "../markdown";
import { TerminalPane, type ConnState } from "../components/TerminalPane";
import { DictionaryDrawer, useDictionaryHotkey } from "../components/DictionaryDrawer";
import { navigate } from "../router";
import { errorText } from "../util";

export function DrillPlay({ id }: { id: string }) {
  const [v, setV] = useState<DrillView | null>(null);
  const [result, setResult] = useState<VerifyResult | null>(null);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState("");
  const [gen, setGen] = useState(0);
  const [conn, setConn] = useState<ConnState>("connecting");
  const [drawer, setDrawer] = useState(false);
  const toggle = useCallback(() => setDrawer((o) => !o), []);
  useDictionaryHotkey(toggle);

  useEffect(() => { api.drillState(id).then(setV).catch((e) => setErr(errorText(e))); }, [id]);

  const run = async (label: string, fn: () => Promise<void>) => {
    setBusy(label);
    setErr("");
    try { await fn(); } catch (e) { setErr(errorText(e)); } finally { setBusy(""); }
  };
  const verify = () => run("採点中…", async () => {
    const r = await api.drillVerify(id);
    setResult(r);
    if (r.passed) { setV(r.state); setGen((g) => g + 1); }
    else setV(r.state);
  });
  const hint = () => run("ヒント", async () => setV(await api.drillHint(id)));
  const skip = () => run("スキップ中…", async () => { setResult(null); setV(await api.drillSkip(id)); setGen((g) => g + 1); });
  const reset = () => run("リセット中…", async () => { setResult(null); setV(await api.drillReset(id)); setGen((g) => g + 1); });
  const quit = () => run("終了中…", async () => { await api.endSession(id); navigate("/"); });

  if (!v) return <main className="page">{err ? <p className="error">{err}</p> : <p>読み込み中…</p>}</main>;
  if (v.completed || v.status === "terminated") {
    const passed = v.results.filter((r) => r === "passed").length;
    return (
      <main className="page">
        <h2>セット完了</h2>
        <p className="big">{passed} / {v.total} 問 正解</p>
        <p className="muted">今日の合計 {v.today_solved} / {v.daily_goal}</p>
        <button type="button" className="primary" onClick={() => navigate("/")}>ダッシュボードへ</button>
      </main>
    );
  }
  const it = v.item!;
  return (
    <main className="workspace">
      <section className="left">
        <div className="steps">{v.results.map((r, i) => <span key={i} className={`step ${r || (i === v.position ? "current" : "")}`} />)}</div>
        <h2>{v.position + 1}. {it.title}</h2>
        <p className="muted">難易度 {"★".repeat(it.difficulty)} ・ 目安 {it.estimated_seconds} 秒 ・ 試行 {it.attempts} 回</p>
        <Markdown text={it.prompt} />
        <div className="hints">
          {it.hints.map((h, i) => <details key={i} open><summary>ヒント {i + 1}</summary><Markdown text={h} /></details>)}
          {it.hints.length < it.hints_available && <button type="button" onClick={hint} disabled={!!busy}>ヒントを見る（{it.hints.length + 1}/{it.hints_available}）</button>}
        </div>
        {v.status === "running" && it.answer_available && (
          <DrillAnswer key={`${id}:${v.position}:${it.id}`} sessionID={id} contentID={it.id} busy={!!busy} run={run} />
        )}
        {result && (
          <div className={result.passed ? "result ok" : "result ng"} role="status">
            <strong>{result.passed ? "合格" : result.timed_out ? "タイムアウト" : "不合格"}</strong>
            <pre>{result.output}</pre>
          </div>
        )}
        {err && <p className="error" role="alert">{err}</p>}
      </section>
      <section className="right">
        <div className="toolbar">
          <button type="button" className="primary" onClick={verify} disabled={!!busy}>{busy === "採点中…" ? busy : "採点する"}</button>
          <button type="button" onClick={reset} disabled={!!busy}>環境リセット</button>
          <button type="button" onClick={skip} disabled={!!busy}>スキップ</button>
          <button type="button" onClick={toggle}>辞書 (Ctrl+K)</button>
          <button type="button" onClick={quit} disabled={!!busy}>終了</button>
          <span className={`conn ${conn}`}>{conn === "connected" ? "● 接続中" : conn === "closed" ? "● 切断" : "● 接続待ち"}</span>
          {busy && busy !== "採点中…" && <span className="muted">{busy}</span>}
        </div>
        <TerminalPane sessionId={id} generation={gen} onState={setConn} />
      </section>
      <DictionaryDrawer open={drawer} onClose={() => setDrawer(false)} initial={it.related_docs[0]?.split("-").slice(-1)[0] ?? ""} />
    </main>
  );
}

function DrillAnswer({ sessionID, contentID, busy, run }: {
  sessionID: string;
  contentID: string;
  busy: boolean;
  run: (label: string, action: () => Promise<void>) => Promise<void>;
}) {
  const [answer, setAnswer] = useState<string | null>(null);
  const [open, setOpen] = useState(false);

  const toggle = () => {
    if (answer !== null) {
      setOpen((show) => !show);
      return;
    }
    void run("模範解答を取得中…", async () => {
      const response = await api.drillAnswer(sessionID, contentID);
      if (response.content_id === contentID) {
        setAnswer(response.answer);
        setOpen(true);
      }
    });
  };

  return (
    <div className="drill-answer">
      <button type="button" aria-expanded={open} aria-controls="drill-answer" onClick={toggle} disabled={busy}>
        {open ? "模範解答を閉じる" : "模範解答を見る"}
      </button>
      <div id="drill-answer" hidden={!open}>
        {open && answer !== null && <Markdown text={answer} />}
      </div>
    </div>
  );
}
