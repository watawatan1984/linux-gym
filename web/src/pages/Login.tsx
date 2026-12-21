import { useState, type FormEvent } from "react";
import { api, ApiError, setCsrf, type User } from "../api";
import { Logo } from "../icons";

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
    <div className="login">
      <section className="login-brand">
        <span className="brand"><Logo size={30} />Linux Gym</span>
        <div>
          <h1>手を動かして、<br />Linux を覚える。</h1>
          <p className="lead">本番と同じ Linux の上で、千本ノック・障害対応・NAS 構築を練習します。</p>
        </div>
        <ul>
          <li>1 問ごとに使い捨ての環境。壊しても元に戻せます</li>
          <li>採点は実際のファイルとプロセスを見て判定</li>
          <li>忘れたころに復習が回ってきます</li>
        </ul>
        <pre className="prompt-demo" aria-hidden="true"><b>learner@gym</b>:~$ systemctl status nginx <span className="caret" /></pre>
      </section>
      <main className="login-main">
        <form className="login-card form" onSubmit={submit}>
          <div>
            <h2>ログイン</h2>
            <p className="muted">管理者から受け取ったユーザー名とパスワードを入力してください。</p>
          </div>
          <label className="field">ユーザー名<input autoComplete="username" autoCapitalize="none" spellCheck={false} value={username} onChange={(e) => setUsername(e.target.value)} required /></label>
          <label className="field">パスワード<input type="password" autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} required /></label>
          {err && <p className="msg error" role="alert">{err}</p>}
          <button type="submit" className="primary lg block" disabled={busy}>{busy ? "確認中…" : "ログイン"}</button>
        </form>
      </main>
    </div>
  );
}
