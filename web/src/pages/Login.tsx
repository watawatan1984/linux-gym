import { useState, type FormEvent } from "react";
import { api, ApiError, setCsrf, type User } from "../api";

export function Login({ onLogin }: { onLogin: (u: User) => void }) {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setErr("");
    try {
      const r = await api.login(username, password);
      setCsrf(r.csrf_token);
      onLogin(r.user);
    } catch (x) {
      setErr(x instanceof ApiError && x.status === 429 ? "試行回数が多すぎます。しばらく待ってから再試行してください。" : x instanceof Error ? x.message : "ログインに失敗しました");
    } finally {
      setBusy(false);
    }
  };
  return (
    <main className="login">
      <form onSubmit={submit}>
        <h1>Linux Gym</h1>
        <label>ユーザー名<input autoComplete="username" value={username} onChange={(e) => setUsername(e.target.value)} required /></label>
        <label>パスワード<input type="password" autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} required /></label>
        {err && <p className="error" role="alert">{err}</p>}
        <button type="submit" disabled={busy}>{busy ? "確認中…" : "ログイン"}</button>
      </form>
    </main>
  );
}
