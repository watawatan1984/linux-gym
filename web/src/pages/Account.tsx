import { useEffect, useState, type FormEvent } from "react";
import { api, ApiError, setCsrf, shownName, type AdminUser, type Role, type User } from "../api";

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
      <label>{forced ? "いまのパスワード（受け取った仮パスワード）" : "現在のパスワード"}
        <input type="password" autoComplete="current-password" value={current} onChange={(e) => setCurrent(e.target.value)} required /></label>
      <label>新しいパスワード（{MIN_PASSWORD} 文字以上）
        <input type="password" autoComplete="new-password" value={next} onChange={(e) => setNext(e.target.value)} required minLength={MIN_PASSWORD} /></label>
      <label>新しいパスワード（確認）
        <input type="password" autoComplete="new-password" value={again} onChange={(e) => setAgain(e.target.value)} required minLength={MIN_PASSWORD} /></label>
      {err && <p className="error" role="alert">{err}</p>}
      {done && <p className="ok" role="status">パスワードを変更しました。ほかの端末のログインは解除されました。</p>}
      <button type="submit" disabled={busy}>{busy ? "変更中…" : "パスワードを変更"}</button>
    </form>
  );
}

/** Shown instead of the app while a forced password change is pending. */
export function ForcePasswordChange({ user, onChanged, onLogout }: { user: User; onChanged: (u: User) => void; onLogout: () => void }) {
  return (
    <main className="login">
      <div className="panel">
        <h1>パスワードの変更</h1>
        <p>{shownName(user)} さん、最初のログインです。使い始める前に、新しいパスワードを決めてください。</p>
        <PasswordForm onChanged={onChanged} forced />
        <button type="button" className="small" onClick={onLogout}>ログアウト</button>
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
      <label>表示名（32 文字まで。空にするとユーザー名を表示）
        <input value={name} maxLength={32} onChange={(e) => setName(e.target.value)} /></label>
      <p className="muted">ユーザー名（ログインに使う名前）: {user.username}</p>
      {err && <p className="error" role="alert">{err}</p>}
      {done && <p className="ok" role="status">表示名を保存しました。</p>}
      <button type="submit">表示名を保存</button>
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
    <section className="card">
      <h2>ユーザー管理（管理者）</h2>
      <form className="form" onSubmit={submit} aria-label="ユーザー追加">
        <label>ユーザー名（3〜32 文字の英数字と . _ -）
          <input value={form.username} required minLength={3} maxLength={32} pattern="[A-Za-z0-9._\-]+" autoComplete="off"
            onChange={(e) => setForm({ ...form, username: e.target.value })} /></label>
        <label>表示名（任意）
          <input value={form.display_name} maxLength={32} onChange={(e) => setForm({ ...form, display_name: e.target.value })} /></label>
        <label>仮パスワード（{MIN_PASSWORD} 文字以上）
          <input type="password" value={form.password} required minLength={MIN_PASSWORD} autoComplete="new-password"
            onChange={(e) => setForm({ ...form, password: e.target.value })} /></label>
        <label>権限
          <select value={form.role} onChange={(e) => setForm({ ...form, role: e.target.value as Role })}>
            <option value="user">一般ユーザー</option>
            <option value="admin">管理者</option>
          </select></label>
        {err && <p className="error" role="alert">{err}</p>}
        {done && <p className="ok" role="status">{done}</p>}
        <button type="submit">ユーザーを追加</button>
      </form>
      <table className="table" aria-label="ユーザー一覧">
        <thead><tr><th>ユーザー名</th><th>表示名</th><th>権限</th><th>状態</th></tr></thead>
        <tbody>
          {(users ?? []).map((u) => (
            <tr key={u.id}>
              <td>{u.username}</td><td>{u.display_name}</td><td>{u.role === "admin" ? "管理者" : "一般"}</td>
              <td>{u.disabled ? "無効" : u.must_change_password ? "初回パスワード変更待ち" : "有効"}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  );
}

export function Account({ user, onChanged }: { user: User; onChanged: (u: User) => void }) {
  return (
    <main className="page account">
      <h1>マイページ</h1>
      <section className="card"><h2>プロフィール</h2><ProfileForm user={user} onChanged={onChanged} /></section>
      <section className="card"><h2>パスワード変更</h2><PasswordForm onChanged={onChanged} /></section>
      {user.role === "admin" && <UserAdmin />}
    </main>
  );
}
