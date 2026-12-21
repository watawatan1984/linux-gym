import { useEffect, useState, type FormEvent } from "react";
import { api, ApiError, setCsrf, shownName, type AdminUser, type Role, type User } from "../api";
import { Logo } from "../icons";

export const MIN_PASSWORD = 12;

function message(x: unknown, fallback: string): string {
  if (x instanceof ApiError && x.status === 429) return "試行回数が多すぎます。しばらく待ってから再試行してください。";
  return x instanceof Error && x.message ? x.message : fallback;
}

/** Change the caller's own password. The server issues a new session. */
export function PasswordForm({ onChanged, forced = false }: { onChanged: (u: User) => void; forced?: boolean }) {
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [again, setAgain] = useState("");
  const [err, setErr] = useState("");
  const [done, setDone] = useState(false);
  const [busy, setBusy] = useState(false);
  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setErr("");
    setDone(false);
    if (next !== again) { setErr("新しいパスワードが一致しません"); return; }
    if (next.length < MIN_PASSWORD) { setErr(`新しいパスワードは ${MIN_PASSWORD} 文字以上にしてください`); return; }
    setBusy(true);
    try {
      const r = await api.changePassword(current, next);
      setCsrf(r.csrf_token);
      setCurrent(""); setNext(""); setAgain("");
      setDone(true);
      onChanged(r.user);
    } catch (x) {
      setErr(message(x, "パスワードを変更できませんでした"));
    } finally {
      setBusy(false);
    }
  };
  return (
    <form className="form" onSubmit={submit} aria-label="パスワード変更">
      <label className="field">{forced ? "いまのパスワード（受け取った仮パスワード）" : "現在のパスワード"}
        <input type="password" autoComplete="current-password" value={current} onChange={(e) => setCurrent(e.target.value)} required /></label>
      <label className="field">新しいパスワード（{MIN_PASSWORD} 文字以上）
        <input type="password" autoComplete="new-password" value={next} onChange={(e) => setNext(e.target.value)} required minLength={MIN_PASSWORD} /></label>
      <label className="field">新しいパスワード（確認）
        <input type="password" autoComplete="new-password" value={again} onChange={(e) => setAgain(e.target.value)} required minLength={MIN_PASSWORD} /></label>
      {err && <p className="msg error" role="alert">{err}</p>}
      {done && <p className="msg success" role="status">パスワードを変更しました。ほかの端末のログインは解除されました。</p>}
      <div><button type="submit" className="primary" disabled={busy}>{busy ? "変更中…" : "パスワードを変更"}</button></div>
    </form>
  );
}

/** Shown instead of the app while a forced password change is pending. */
export function ForcePasswordChange({ user, onChanged, onLogout }: { user: User; onChanged: (u: User) => void; onLogout: () => void }) {
  return (
    <main className="center-card">
      <div className="panel">
        <span className="brand" style={{ marginBottom: "var(--s5)" }}><Logo />Linux Gym</span>
        <h1>パスワードの変更</h1>
        <p className="muted">{shownName(user)} さん、最初のログインです。使い始める前に、新しいパスワードを決めてください。</p>
        <PasswordForm onChanged={onChanged} forced />
        <button type="button" className="ghost small" style={{ marginTop: "var(--s4)" }} onClick={onLogout}>ログアウト</button>
      </div>
    </main>
  );
}

function ProfileForm({ user, onChanged }: { user: User; onChanged: (u: User) => void }) {
  const [name, setName] = useState(user.display_name);
  const [err, setErr] = useState("");
  const [done, setDone] = useState(false);
  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setErr(""); setDone(false);
    try {
      const r = await api.updateProfile(name);
      onChanged(r.user);
      setDone(true);
    } catch (x) {
      setErr(message(x, "表示名を変更できませんでした"));
    }
  };
  return (
    <form className="form" onSubmit={submit} aria-label="表示名">
      <label className="field">表示名（32 文字まで。空にするとユーザー名を表示）
        <input value={name} maxLength={32} onChange={(e) => setName(e.target.value)} /></label>
      <p className="note">ユーザー名（ログインに使う名前）: <code>{user.username}</code></p>
      {err && <p className="msg error" role="alert">{err}</p>}
      {done && <p className="msg success" role="status">表示名を保存しました。</p>}
      <div><button type="submit" className="primary">表示名を保存</button></div>
    </form>
  );
}

function UserAdmin() {
  const [users, setUsers] = useState<AdminUser[] | null>(null);
  const [form, setForm] = useState({ username: "", display_name: "", password: "", role: "user" as Role });
  const [err, setErr] = useState("");
  const [done, setDone] = useState("");
  const load = () => api.adminUsers().then((r) => setUsers(r.users)).catch((x) => setErr(message(x, "一覧を読み込めませんでした")));
  useEffect(() => { void load(); }, []);
  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setErr(""); setDone("");
    if (form.password.length < MIN_PASSWORD) { setErr(`仮パスワードは ${MIN_PASSWORD} 文字以上にしてください`); return; }
    try {
      const r = await api.adminCreateUser(form);
      setDone(`${r.user.username} を追加しました。仮パスワードを本人に伝えてください。最初のログインで変更が必要です。`);
      setForm({ username: "", display_name: "", password: "", role: "user" });
      void load();
    } catch (x) {
      setErr(message(x, "ユーザーを追加できませんでした"));
    }
  };
  return (
    <section className="panel" aria-labelledby="admin-h">
      <h2 id="admin-h">ユーザー管理（管理者）</h2>
      <p className="sub">追加した人は、最初のログインで自分のパスワードに変えます。</p>
      <form className="admin-form" onSubmit={submit} aria-label="ユーザー追加">
        <label className="field">ユーザー名（3〜32 文字の英数字と . _ -）
          <input value={form.username} required minLength={3} maxLength={32} pattern="[A-Za-z0-9._\-]+" autoComplete="off"
            onChange={(e) => setForm({ ...form, username: e.target.value })} /></label>
        <label className="field">表示名（任意）
          <input value={form.display_name} maxLength={32} onChange={(e) => setForm({ ...form, display_name: e.target.value })} /></label>
        <label className="field">仮パスワード（{MIN_PASSWORD} 文字以上）
          <input type="password" value={form.password} required minLength={MIN_PASSWORD} autoComplete="new-password"
            onChange={(e) => setForm({ ...form, password: e.target.value })} /></label>
        <label className="field">権限
          <select value={form.role} onChange={(e) => setForm({ ...form, role: e.target.value as Role })}>
            <option value="user">一般ユーザー</option>
            <option value="admin">管理者</option>
          </select></label>
        {err && <p className="msg error" role="alert">{err}</p>}
        {done && <p className="msg success wide" role="status">{done}</p>}
        <div className="wide"><button type="submit" className="primary">ユーザーを追加</button></div>
      </form>
      <div className="table-wrap"><table className="table" aria-label="ユーザー一覧">
        <thead><tr><th>ユーザー名</th><th>表示名</th><th>権限</th><th>状態</th></tr></thead>
        <tbody>
          {(users ?? []).map((u) => (
            <tr key={u.id}>
              <td><code>{u.username}</code></td><td>{u.display_name}</td>
              <td>{u.role === "admin" ? <span className="badge accent">管理者</span> : <span className="badge">一般</span>}</td>
              <td>{u.disabled ? <span className="badge">無効</span> : u.must_change_password ? <span className="badge warn">初回パスワード変更待ち</span> : <span className="badge ok">有効</span>}</td>
            </tr>
          ))}
        </tbody>
      </table></div>
    </section>
  );
}

export function Account({ user, onChanged }: { user: User; onChanged: (u: User) => void }) {
  return (
    <main className="page account">
      <div className="page-head">
        <div>
          <h1>マイページ</h1>
          <p>{shownName(user)}{user.role === "admin" ? " ・ 管理者" : ""}</p>
        </div>
      </div>
      <div className="grid-2">
        <section className="panel" aria-labelledby="profile-h"><h2 id="profile-h">プロフィール</h2><ProfileForm user={user} onChanged={onChanged} /></section>
        <section className="panel" aria-labelledby="password-h"><h2 id="password-h">パスワード変更</h2><PasswordForm onChanged={onChanged} /></section>
      </div>
      {user.role === "admin" && <UserAdmin />}
    </main>
  );
}
