import { useEffect, useState } from "react";
import { api, ApiError, setCsrf, shownName, type User } from "./api";
import { match, navigate, usePath } from "./router";
import { Login } from "./pages/Login";
import { Dashboard } from "./pages/Dashboard";
import { DrillPlay } from "./pages/DrillPlay";
import { Scenarios } from "./pages/Scenarios";
import { ScenarioPlay } from "./pages/ScenarioPlay";
import { Dictionary, Sandbox } from "./pages/Dictionary";
import { TerminalPane } from "./components/TerminalPane";
import { Account, ForcePasswordChange } from "./pages/Account";

export function App() {
  const [user, setUser] = useState<User | null | undefined>(undefined);
  const path = usePath();
  useEffect(() => {
    api.me().then((r) => { setCsrf(r.csrf_token); setUser(r.user); })
      .catch((e) => { if (e instanceof ApiError && e.status === 401) setUser(null); else setUser(null); });
  }, []);
  if (user === undefined) return <p className="page">読み込み中…</p>;
  if (user === null) return <Login onLogin={setUser} />;
  const logout = async () => { await api.logout().catch(() => undefined); setUser(null); navigate("/"); };
  if (user.must_change_password) return <ForcePasswordChange user={user} onChanged={setUser} onLogout={logout} />;
  let page: React.JSX.Element;
  let m: Record<string, string> | null;
  if ((m = match("/drills/:id", path))) page = <DrillPlay key={m.id} id={m.id!} />;
  else if ((m = match("/scenarios/play/:id", path))) page = <ScenarioPlay key={m.id} id={m.id!} />;
  else if (match("/scenarios", path)) page = <Scenarios />;
  else if (match("/dictionary", path)) page = <Dictionary />;
  else if (match("/me", path)) page = <Account user={user} onChanged={setUser} />;
  else if ((m = match("/sandbox/:id", path))) page = <Sandbox id={m.id!} Terminal={(p) => <TerminalPane {...p} />} />;
  else page = <Dashboard />;
  const link = (to: string, label: string) => (
    <a href={to} className={path === to ? "active" : ""} onClick={(e) => { e.preventDefault(); navigate(to); }}>{label}</a>
  );
  return (
    <>
      <header className="nav">
        <strong>Linux Gym</strong>
        {link("/", "ダッシュボード")}
        {link("/scenarios", "シナリオ")}
        {link("/dictionary", "辞書")}
        <span className="spacer" />
        {link("/me", "マイページ")}
        <span className="muted" title={user.username}>{shownName(user)}{user.role === "admin" ? "（管理者）" : ""}</span>
        <button type="button" className="small" onClick={logout}>ログアウト</button>
      </header>
      {page}
    </>
  );
}
