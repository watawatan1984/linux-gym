import { useState } from "react";
import { api } from "../api";
import { TerminalPane, type ConnState } from "../components/TerminalPane";
import { ConnBadge } from "../components/ConnBadge";
import { navigate } from "../router";

export function Sandbox({ id }: { id: string }) {
  const [conn, setConn] = useState<ConnState>("connecting");
  const end = async () => { try { await api.endSession(id); } finally { navigate("/dictionary"); } };
  return (
    <main className="workspace single">
      <section className="right" aria-label="サンドボックス">
        <div className="toolbar">
          <span className="title">サンドボックス</span>
          <span className="busy hide-sm">ネットワーク遮断・30 分操作がないと自動で破棄</span>
          <button type="button" className="ghost" onClick={end}>終了</button>
          <ConnBadge state={conn} />
        </div>
        <TerminalPane sessionId={id} generation={0} onState={setConn} />
      </section>
    </main>
  );
}
