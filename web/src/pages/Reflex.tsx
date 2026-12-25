import { useCallback, useEffect, useRef, useState, type FormEvent } from "react";
import { api, classLabel, classLevels, type ClassLevel, type ReflexOverview, type ReflexResult, type ReflexRound } from "../api";
import { ClassPicker } from "../components/ClassPicker";
import { advance, hasJapanese, newRound, promptOf, seconds, verdictText, type Round, type Turn } from "../reflex/round";
import "../reflex/reflex.css";
import { navigate } from "../router";
import { errorText } from "../util";

const goalText = (goal: number) => `目安の時間内に、見ずに ${goal} 回続けて打てたら「反射」です。`;

/** Streak as filled dots, read out as "連続 2 / 3". */
function Streak({ value, goal }: { value: number; goal: number }) {
  const v = Math.min(value, goal);
  return <span className="streak" role="img" aria-label={`連続 ${v} / ${goal}`}>{"●".repeat(v)}<span className="off">{"○".repeat(goal - v)}</span></span>;
}

export function Reflex({ asked }: { asked?: string }) {
  const [view, setView] = useState<ReflexOverview | null>(null);
  const [level, setLevel] = useState<ClassLevel | null>(classLevels.find((l) => l === asked) ?? null);
  const [round, setRound] = useState<ReflexRound | null>(null);
  const [turns, setTurns] = useState<Turn[] | null>(null); // the finished round
  const [today, setToday] = useState(0);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  const load = useCallback(() => {
    api.reflex().then((r) => { setView(r); setToday(r.today_solved); setLevel((l) => l ?? r.level); }).catch((e) => setErr(errorText(e)));
  }, []);
  useEffect(load, [load]);

  const start = async (l: ClassLevel) => {
    setBusy(true);
    setErr("");
    try {
      setRound(await api.reflexRound(l));
      setTurns(null);
    } catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };

  if (!view || !level) return <main className="page">{err ? <p className="msg error" role="alert">{err}</p> : <p className="app-loading" role="status">読み込み中…</p>}</main>;
  if (round && !turns) {
    return <RoundPlay round={round} onToday={setToday} onQuit={() => { setRound(null); load(); }} onDone={(t) => { setTurns(t); load(); }} />;
  }
  if (round && turns) {
    return (
      <Summary turns={turns} goal={round.streak_goal} today={today} dailyGoal={view.daily_goal} busy={busy} err={err}
        onAgain={() => void start(round.level)} onBack={() => { setRound(null); setTurns(null); }} />
    );
  }
  const n = view.levels[level] ?? { total: 0, mastered: 0, learning: 0, due: 0 };
  const commands = view.commands.filter((c) => c.level === level);
  return (
    <main className="page reflex">
      <div className="page-head">
        <div>
          <h1>反射トレーニング</h1>
          <p>状況を読んで、コマンドを1行打ちます。{goalText(view.streak_goal)}</p>
        </div>
      </div>
      <section className="panel reflex-start" aria-label="クラスと進み具合">
        <ClassPicker value={level} onChange={setLevel} disabled={busy}
          detail={(l) => { const c = view.levels[l]; return c && <><span>全 {c.total} 枚</span><span>反射 {c.mastered}</span><span>復習 {c.due}</span></>; }} />
        <dl className="reflex-counts">
          <div><dt>反射で打てる</dt><dd className="num">{n.mastered}<small>枚</small></dd></div>
          <div><dt>練習中</dt><dd className="num">{n.learning}<small>枚</small></dd></div>
          <div><dt>未着手</dt><dd className="num">{n.total - n.mastered - n.learning}<small>枚</small></dd></div>
        </dl>
        {err && <p className="msg error" role="alert">{err}</p>}
        <div className="actions">
          <button type="button" className="primary lg" disabled={busy || n.total === 0} onClick={() => void start(level)}>{classLabel[level]}を始める</button>
          <button type="button" className="lg" onClick={() => navigate("/")}>ダッシュボードへ</button>
        </div>
      </section>
      <section aria-labelledby="reflex-commands">
        <h2 id="reflex-commands">コマンドごとの進み具合（{classLabel[level]}）</h2>
        <div className="table-wrap" tabIndex={0} role="region" aria-labelledby="reflex-commands">
          <table className="table">
            <thead><tr><th scope="col">コマンド</th><th scope="col">反射</th><th scope="col">最短</th><th scope="col">正解</th></tr></thead>
            <tbody>
              {commands.map((c) => (
                <tr key={c.command}>
                  <th scope="row"><code>{c.command}</code></th>
                  <td className="num">{c.mastered} / {c.total}{c.mastered === c.total && <span className="badge ok">反射</span>}</td>
                  <td className="num">{c.best_ms ? seconds(c.best_ms) : "—"}</td>
                  <td className="num">{c.passed} 回</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>
    </main>
  );
}

const symbols = ["-", "/", "|", ".", "~", "*", ":", "$", "'", '"', ">", "&", "_"];

function RoundPlay({ round, onDone, onQuit, onToday }: {
  round: ReflexRound; onDone: (t: Turn[]) => void; onQuit: () => void; onToday: (n: number) => void;
}) {
  const [state, setState] = useState<Round>(() => newRound(round.cards));
  const [input, setInput] = useState("");
  const [shown, setShown] = useState<{ res: ReflexResult; typed: string } | null>(null); // the answer is on screen
  const [last, setLast] = useState<{ res: ReflexResult; ms: number } | null>(null);
  const [note, setNote] = useState("");
  const [busy, setBusy] = useState(false);
  const field = useRef<HTMLInputElement>(null);
  const since = useRef(performance.now());
  const turn = state.queue[0];
  const shows = turn?.shows ?? 0;
  const asks = turn ? `${turn.card.id}:${shows}` : "";

  // The clock starts when a new question is on screen.
  useEffect(() => { since.current = performance.now(); field.current?.focus(); }, [asks]);

  if (!turn) return null;
  const q = promptOf(turn);
  const total = round.cards.length;

  const act = async (fn: () => Promise<void>) => {
    setBusy(true);
    setNote("");
    try { await fn(); } catch (e) { setNote(errorText(e)); } finally { setBusy(false); field.current?.focus(); }
  };

  const submit = (e: FormEvent) => {
    e.preventDefault();
    const text = input.trim();
    if (busy || !text) return;
    if (hasJapanese(text)) { setNote("日本語が入っています。日本語入力をオフにして打ってください。"); return; }
    const ms = Math.round(performance.now() - since.current);
    void act(async () => {
      const res = await api.reflexAnswer(turn.card.id, { variant: q.variant, input: text, elapsed_ms: ms });
      onToday(res.today_solved);
      setInput("");
      if (!res.correct) { setShown({ res, typed: text }); setLast(null); return; }
      const next = advance(state, res, ms, shown !== null);
      setShown(null);
      setLast({ res, ms });
      setState(next);
      if (next.queue.length === 0) onDone(next.done);
    });
  };
  const reveal = () => void act(async () => {
    setShown({ res: await api.reflexReveal(turn.card.id, q.variant), typed: "" });
    setLast(null);
    setInput("");
  });
  const insert = (s: string) => {
    const el = field.current;
    const at = el?.selectionStart ?? input.length;
    const end = el?.selectionEnd ?? at;
    setInput(input.slice(0, at) + s + input.slice(end));
    requestAnimationFrame(() => el?.setSelectionRange(at + s.length, at + s.length));
  };

  return (
    <main className="page reflex reflex-round">
      <div className="progress-head">
        <span>{classLabel[round.level]}・終わったカード {state.done.length} / {total}</span>
        <button type="button" className="small" onClick={onQuit}>やめる</button>
      </div>
      <div className="steps" aria-hidden="true">{round.cards.map((c, i) => <span key={c.id} className={`step ${i < state.done.length ? "passed" : i === state.done.length ? "current" : ""}`} />)}</div>
      <form className="reflex-card" onSubmit={submit}>
        <div className="reflex-meta">
          <Streak value={turn.streak} goal={round.streak_goal} />
          <span className="num">目安 {seconds(q.target_ms)}</span>
        </div>
        <h1 id="reflex-q">{q.prompt}</h1>
        {/* Above the field: a phone keyboard would cover it below. */}
        <div id="reflex-status" className="reflex-status" role="status">
          {note && <p className="msg error">{note}</p>}
          {shown && (
            <div className={shown.res.verdict === "revealed" ? "result" : "result ng"}>
              <strong>{shown.res.verdict === "revealed" ? "答え" : "不正解"}</strong>
              {shown.typed && <p>打った行: <code>{shown.typed}</code></p>}
              <p>{verdictText[shown.res.verdict as keyof typeof verdictText]}</p>
              <p>{shown.res.explain}</p>
              <p className="muted">同じ行を打つと次に進みます。打ち直しは本数に入りません。</p>
              <pre>{shown.res.answer}</pre>
            </div>
          )}
          {!shown && last && (
            <p className={last.res.fast ? "reflex-last ok-text" : "reflex-last"}>
              {!last.res.counted ? "打ち直しました。またあとで出ます。"
                : last.res.mastered && last.res.fast ? `正解 ${seconds(last.ms)}。反射になりました。`
                  : last.res.fast ? `正解 ${seconds(last.ms)}。連続 ${last.res.streak} 回。`
                    : `正解 ${seconds(last.ms)}。目安より遅いので、もう一度出ます。`}
            </p>
          )}
        </div>
        <div className="reflex-line">
          <span aria-hidden="true">$</span>
          <input ref={field} value={input} onChange={(e) => setInput(e.target.value)} aria-labelledby="reflex-q" aria-describedby="reflex-status"
            type="text" autoCapitalize="none" autoCorrect="off" autoComplete="off" spellCheck={false} enterKeyHint="send" maxLength={500} />
        </div>
        {/* The bar runs only while the answer still counts. */}
        <div className="reflex-timer" aria-hidden="true">{!shown && <span key={asks} style={{ animationDuration: `${q.target_ms}ms` }} />}</div>
        <div className="reflex-symbols" aria-label="記号を入れる" role="group">
          {symbols.map((s) => <button key={s} type="button" className="small" tabIndex={-1} onPointerDown={(e) => e.preventDefault()} onClick={() => insert(s)}>{s}</button>)}
        </div>
        <div className="actions">
          <button type="submit" className="primary" disabled={busy}>{shown ? "打ち直して次へ" : "答え合わせ"}</button>
          {!shown && <button type="button" disabled={busy} onClick={reveal}>答えを見る</button>}
        </div>
      </form>
    </main>
  );
}

function Summary({ turns, goal, today, dailyGoal, busy, err, onAgain, onBack }: {
  turns: Turn[]; goal: number; today: number; dailyGoal: number; busy: boolean; err: string; onAgain: () => void; onBack: () => void;
}) {
  const head = useRef<HTMLHeadingElement>(null);
  useEffect(() => { head.current?.focus(); }, []);
  const mastered = turns.filter((t) => t.mastered).length;
  return (
    <main className="page reflex">
      <div className="done reflex-done">
        <h1 ref={head} tabIndex={-1}>ラウンド完了</h1>
        <p className="display num"><span className="n">{mastered}</span><span className="of">/ {turns.length} 枚 反射</span></p>
        <p className="sub">今日の合計 {today} / {dailyGoal} 問</p>
        {err && <p className="msg error" role="alert">{err}</p>}
        <div className="done-actions">
          <button type="button" className="primary lg" disabled={busy} onClick={onAgain}>もう1ラウンド</button>
          <button type="button" className="lg" onClick={onBack}>進み具合を見る</button>
        </div>
      </div>
      <div className="table-wrap" tabIndex={0} role="region" aria-label="このラウンドのカード">
        <table className="table">
          <thead><tr><th scope="col">カード</th><th scope="col">連続</th><th scope="col">最短</th><th scope="col">間違い</th></tr></thead>
          <tbody>
            {turns.map((t) => (
              <tr key={t.card.id}>
                <th scope="row" className="wrap">{t.card.prompts[0]!.prompt}</th>
                <td>{t.mastered ? <span className="badge ok">反射</span> : <Streak value={t.streak} goal={goal} />}</td>
                <td className="num">{t.bestMs ? seconds(t.bestMs) : "—"}</td>
                <td className="num">{t.misses} 回</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </main>
  );
}
