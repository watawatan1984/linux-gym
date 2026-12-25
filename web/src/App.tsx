import { lazy, Suspense, useEffect, useState, type ReactNode } from "react";
import { api, ApiError, setCsrf, shownName, type User } from "./api";
import { match, navigate, usePath } from "./router";
import { Login } from "./pages/Login";
import { Dashboard } from "./pages/Dashboard";
import { Scenarios } from "./pages/Scenarios";
import { Dictionary } from "./pages/Dictionary";
import { Account, ForcePasswordChange } from "./pages/Account";
import { IconBook, IconCase, IconHome, IconTerminal, IconTheme, IconUser, Logo } from "./icons";
import { applyTheme, nextTheme, readTheme, themeLabel, type Theme } from "./theme";

// Load workspace code on demand so sign-in and the dashboard stay light.
const DrillPlay = lazy(() => import("./pages/DrillPlay").then((m) => ({ default: m.DrillPlay })));
const ScenarioPlay = lazy(() => import("./pages/ScenarioPlay").then((m) => ({ default: m.ScenarioPlay })));
const Sandbox = lazy(() => import("./pages/Sandbox").then((m) => ({ default: m.Sandbox })));
const Practice = lazy(() => import("./pages/Practice").then((m) => ({ default: m.Practice })));
const Reflex = lazy(() => import("./pages/Reflex").then((m) => ({ default: m.Reflex })));
const PracticePlay = lazy(() => import("./pages/Practice").then((m) => ({ default: m.PracticePlay })));

const tabs: [string, string, () => ReactNode][] = [
  ["/", "ダッシュボード", IconHome],
  ["/practice", "基礎練習", IconTerminal],
  ["/scenarios", "シナリオ", IconCase],
  ["/dictionary", "辞書", IconBook],
  ["/me", "マイページ", IconUser],
];

function ThemeButton() {
  const [theme, setTheme] = useState<Theme>(readTheme);
  const label = `表示テーマ: ${themeLabel[theme]}`;
  return (
    <button type="button" className="ghost icon-btn" aria-label={label} title={`${label}（押すと切り替え）`}
      onClick={() => { const t = nextTheme(theme); applyTheme(t); setTheme(t); }}>
      <IconTheme />
    </button>
  );
}

export function App() {
  const [user, setUser] = useState<User | null | undefined>(undefined);
  const path = usePath();
  useEffect(() => {
    api.me().then((r) => { setCsrf(r.csrf_token); setUser(r.user); })
      .catch((e) => { if (!(e instanceof ApiError) || e.status !== 401) console.warn(e); setUser(null); });
  }, []);
  if (user === undefined) return <p className="app-loading" role="status">読み込み中…</p>;
  if (user === null) return <Login onLogin={setUser} />;
  const logout = async () => { await api.logout().catch(() => undefined); setUser(null); navigate("/"); };
  if (user.must_change_password) return <ForcePasswordChange user={user} onChanged={setUser} onLogout={logout} />;
  let page: React.JSX.Element;
  let focus = true; // a terminal screen
  let m: Record<string, string> | null;
  if ((m = match("/drills/:id", path))) page = <DrillPlay key={m.id} id={m.id!} />;
  else if ((m = match("/practice/:lessonId/:sessionId", path))) page = <PracticePlay key={path} lessonId={m.lessonId!} sessionId={m.sessionId!} />;
  else if ((m = match("/scenarios/play/:id", path))) page = <ScenarioPlay key={m.id} id={m.id!} />;
  else if ((m = match("/sandbox/:id", path))) page = <Sandbox id={m.id!} />;
  else {
    focus = false;
    if ((m = match("/reflex", path) ?? match("/reflex/:level", path))) page = <Reflex asked={m.level} />;
    else if (match("/practice", path)) page = <Practice />;
    else if (match("/scenarios", path)) page = <Scenarios />;
    else if (match("/dictionary", path)) page = <Dictionary />;
    else if (match("/me", path)) page = <Account user={user} onChanged={setUser} />;
    else page = <Dashboard />;
  }
  const name = shownName(user);
  return (
    <div className={focus ? "shell focus" : "shell"}>
      <header className="nav">
        <a href="/" className="brand" onClick={(e) => { e.preventDefault(); navigate("/"); }}><Logo /><span className="brand-name">Linux Gym</span></a>
        <nav className="tabs" aria-label="メイン">
          {tabs.map(([to, label, Icon]) => (
            <a key={to} href={to} aria-current={path === to ? "page" : undefined}
              onClick={(e) => { e.preventDefault(); navigate(to); }}><Icon />{label}</a>
          ))}
        </nav>
        <span className="spacer" />
        <div className="who" title={user.username}>
          <span className="avatar" aria-hidden="true">{[...name][0]?.toUpperCase()}</span>
          <span className="name">{name}</span>
          {user.role === "admin" && <span className="role">（管理者）</span>}
        </div>
        <ThemeButton />
        <button type="button" className="small" onClick={logout}>ログアウト</button>
      </header>
      <Suspense fallback={<p className="app-loading" role="status">読み込み中…</p>}>{page}</Suspense>
    </div>
  );
}
