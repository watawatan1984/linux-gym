import { useEffect, useState } from "react";
import { api } from "../api";
import { TerminalPane, type ConnState } from "../components/TerminalPane";
import { practiceLessons, type PracticeLesson } from "../practice/lessons";
import { combinedLessons } from "../practice/combinedLessons";
import "../practice/practice.css";
import { navigate } from "../router";
import { errorText } from "../util";

const connectionLabel: Record<ConnState, string> = {
  connecting: "端末に接続中…",
  connected: "端末に接続しました",
  reconnecting: "端末に再接続中…",
  closed: "端末との接続が切れました",
};

const positionKey = "linuxgym.practice.position";

const practiceGroups = [
  { id: "practice-basic-heading", title: "基本コマンド", lessons: practiceLessons },
  { id: "practice-combined-heading", title: "複合練習", lessons: combinedLessons },
];

function restorePosition(sessionId: string, stepCount: number) {
  try {
    const [id, saved] = (sessionStorage.getItem(positionKey) ?? "").split(":");
    const value = Number(saved);
    if (id === sessionId && Number.isInteger(value) && value >= 0 && value < stepCount) return value;
  } catch { /* storage can be disabled */ }
  return 0;
}

function openLesson(lessonId: string, sessionId: string) {
  navigate(`/practice/${encodeURIComponent(lessonId)}/${encodeURIComponent(sessionId)}`);
}

export function Practice() {
  const [busy, setBusy] = useState("");
  const [error, setError] = useState("");

  async function start(lesson: PracticeLesson) {
    setBusy(lesson.id);
    setError("");
    try {
      const { session } = await api.activeSession();
      if (session?.mode === "sandbox" && session.practice_lesson === lesson.id) {
        openLesson(lesson.id, session.id);
        return;
      }
      if (session) {
        const current = session.mode === "drill" ? "千本ノック" : "練習環境";
        if (!window.confirm(`進行中の${current}が終了し、端末の変更は消えます。「${lesson.title}」を始めますか？`)) return;
      }
      const { session_id } = await api.startPractice(lesson.id, session?.id);
      openLesson(lesson.id, session_id);
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy("");
    }
  }

  return (
    <main className="page practice-list">
      <h2>基礎コマンド練習</h2>
      <p>好きなレッスンを選び、端末で見本のコマンドを試します。</p>
      {error && <p className="error" role="alert">{error}</p>}
      {practiceGroups.map((group) => (
        <section aria-labelledby={group.id} key={group.id}>
          <h3 id={group.id}>{group.title}</h3>
          <ul className="cards practice-cards">
            {group.lessons.map((lesson) => (
              <li className="card" key={lesson.id}>
                <h4>{lesson.title}</h4>
                {lesson.goal && <p>{lesson.goal}</p>}
                <p className="practice-command-list">
                  {lesson.commands.map((command) => <code key={command}>{command}</code>)}
                </p>
                <button type="button" className="primary" disabled={!!busy} onClick={() => void start(lesson)}>
                  {busy === lesson.id ? "起動中…" : "練習を始める"}
                </button>
              </li>
            ))}
          </ul>
        </section>
      ))}
    </main>
  );
}

function PracticeUnavailable({ error }: { error: string }) {
  return (
    <main className="page">
      <h2>基礎コマンド練習</h2>
      <p className="error" role="alert">{error}</p>
      <button type="button" onClick={() => navigate("/practice")}>レッスン一覧へ</button>
    </main>
  );
}

export function PracticePlay({ lessonId, sessionId }: { lessonId: string; sessionId: string }) {
  const lesson = practiceGroups.flatMap((group) => group.lessons).find((item) => item.id === lessonId);
  if (!lesson) return <PracticeUnavailable error="このレッスンは見つかりません。" />;
  return <PracticeWorkspace key={`${lessonId}:${sessionId}`} lesson={lesson} sessionId={sessionId} />;
}

function PracticeWorkspace({ lesson, sessionId }: { lesson: PracticeLesson; sessionId: string }) {
  const [validated, setValidated] = useState(false);
  const [position, setPosition] = useState(() => restorePosition(sessionId, lesson.steps.length));
  const [conn, setConn] = useState<ConnState>("connecting");
  const [busy, setBusy] = useState("");
  const [error, setError] = useState("");

  useEffect(() => {
    let current = true;
    api.activeSession().then(({ session }) => {
      if (!current) return;
      if (session?.id === sessionId && session.mode === "sandbox" && session.practice_lesson === lesson.id) {
        setValidated(true);
      } else {
        setError("この練習は開けません。レッスン一覧から開き直してください。");
      }
    }).catch((e) => { if (current) setError(errorText(e)); });
    return () => { current = false; };
  }, [lesson.id, sessionId]);

  function moveTo(next: number) {
    setPosition(next);
    try { sessionStorage.setItem(positionKey, `${sessionId}:${next}`); } catch { /* storage can be disabled */ }
  }

  async function run(label: string, action: () => Promise<void>) {
    setBusy(label);
    setError("");
    try { await action(); }
    catch (e) { setError(errorText(e)); }
    finally { setBusy(""); }
  }

  function restart() {
    if (!window.confirm("この練習で作ったファイルは消えます。最初からやり直しますか？")) return;
    void run("起動中…", async () => {
      const { session_id } = await api.startPractice(lesson.id, sessionId);
      openLesson(lesson.id, session_id);
    });
  }

  function end() {
    if (!window.confirm("この練習で作ったファイルは消えます。練習を終了しますか？")) return;
    void run("終了中…", async () => {
      await api.endSession(sessionId);
      navigate("/practice");
    });
  }

  if (!validated) {
    if (error) return <PracticeUnavailable error={error} />;
    return <main className="page"><p role="status">練習環境を確認しています…</p></main>;
  }

  const step = lesson.steps[position]!;
  return (
    <main className="workspace practice-workspace">
      <section className="left practice-guide" aria-labelledby="practice-lesson-title">
        <h2 id="practice-lesson-title">{lesson.title}</h2>
        {lesson.goal && <p>{lesson.goal}</p>}
        <div aria-live="polite">
          <p className="muted">手順 {position + 1} / {lesson.steps.length}</p>
          <h3>{step.title}</h3>
        </div>
        <p>{step.instruction}</p>
        <pre><code>{step.command}</code></pre>
        <h4>実行すると</h4>
        <p>{step.result}</p>
        {step.output && <pre><code>{step.output}</code></pre>}
        <div className="practice-buttons">
          <button type="button" disabled={position === 0} onClick={() => moveTo(position - 1)}>前の手順</button>
          <button type="button" className="primary" disabled={position + 1 === lesson.steps.length} onClick={() => moveTo(position + 1)}>次の手順</button>
        </div>
        {error && <p className="error" role="alert">{error}</p>}
      </section>
      <section className="right practice-terminal" aria-label="端末">
        <div className="toolbar">
          <button type="button" onClick={() => navigate("/practice")} disabled={!!busy}>レッスン一覧へ</button>
          <button type="button" onClick={restart} disabled={!!busy}>最初からやり直す</button>
          <button type="button" onClick={end} disabled={!!busy}>練習を終了</button>
          {busy && <span className="muted" role="status">{busy}</span>}
          <span className={`conn ${conn}`} role="status">{connectionLabel[conn]}</span>
        </div>
        <p className="practice-terminal-help">空の入力行に見本を打つか「端末に入力」を押し、Enterで実行します。入力し直すときは Ctrl+C で行を消せます。</p>
        <TerminalPane sessionId={sessionId} generation={0} onState={setConn} practiceCommand={step.command} />
      </section>
    </main>
  );
}
